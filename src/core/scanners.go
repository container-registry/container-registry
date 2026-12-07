// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/goharbor/harbor/src/pkg/scan/dao/scanner"
)

const (
	scannerRegistrationsEnv = "SCANNER_REGISTRATIONS"
	defaultScannerEnv       = "DEFAULT_SCANNER"
)

// scannerConfig is one entry of SCANNER_REGISTRATIONS.
type scannerConfig struct {
	Name                string `json:"name"`
	Description         string `json:"description"`
	URL                 string `json:"url"`
	Auth                string `json:"auth"`
	AccessCredential    string `json:"access_credential"`
	AccessCredentialEnv string `json:"access_credential_env"`
	SkipCertVerify      bool   `json:"skip_cert_verify"`
	UseInternalAddr     bool   `json:"use_internal_addr"`
}

// scannersFromEnv reads the scanner registrations the deployment manages. They are
// registered as immutable, so they cannot drift from the configuration through the UI.
func scannersFromEnv() ([]scanner.Registration, error) {
	raw := strings.TrimSpace(os.Getenv(scannerRegistrationsEnv))
	if raw == "" {
		return nil, nil
	}

	// A value that is not one JSON list, such as null or trailing data, would otherwise read
	// as an empty list and release every configured scanner.
	if !strings.HasPrefix(raw, "[") {
		return nil, fmt.Errorf("%s: must be a JSON list", scannerRegistrationsEnv)
	}
	var configs []scannerConfig
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&configs); err != nil {
		return nil, fmt.Errorf("%s: %w", scannerRegistrationsEnv, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: unexpected data after the JSON list", scannerRegistrationsEnv)
	}

	regs := make([]scanner.Registration, 0, len(configs))
	names := map[string]bool{}
	urls := map[string]bool{}
	for i, c := range configs {
		where := fmt.Sprintf("%s[%d]", scannerRegistrationsEnv, i)
		if c.Name == "" {
			return nil, fmt.Errorf("%s: name is required", where)
		}
		// Reserved even with WITH_TRIVY=false: core deletes immutable registrations named Trivy when
		// the bundled adapter is off, so a configured scanner by that name would lose its reports.
		if c.Name == trivyScanner {
			return nil, fmt.Errorf("%s: name %s is reserved for the bundled Trivy adapter", where, c.Name)
		}
		if names[c.Name] {
			return nil, fmt.Errorf("%s: duplicate name %s", where, c.Name)
		}
		names[c.Name] = true

		cred, err := accessCredential(c)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}

		reg := scanner.Registration{
			Name:             c.Name,
			Description:      c.Description,
			URL:              c.URL,
			Auth:             c.Auth,
			AccessCredential: cred,
			SkipCertVerify:   c.SkipCertVerify,
			UseInternalAddr:  c.UseInternalAddr,
			Immutable:        true,
		}
		// Validate normalizes the URL; a stored registration's UUID check does not apply here.
		if err := reg.Validate(false); err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		if urls[reg.URL] {
			return nil, fmt.Errorf("%s: duplicate url %s", where, reg.URL)
		}
		urls[reg.URL] = true
		regs = append(regs, reg)
	}
	return regs, nil
}

func accessCredential(c scannerConfig) (string, error) {
	switch {
	case c.AccessCredential != "" && c.AccessCredentialEnv != "":
		return "", fmt.Errorf("set access_credential or access_credential_env, not both")
	case c.AccessCredentialEnv != "":
		v := os.Getenv(c.AccessCredentialEnv)
		if v == "" {
			return "", fmt.Errorf("access_credential_env: environment variable %s is empty or unset", c.AccessCredentialEnv)
		}
		return v, nil
	default:
		return c.AccessCredential, nil
	}
}

// defaultScanner returns the scanner to make the default and whether to override a
// default that is already set. An explicit DEFAULT_SCANNER is enforced on every start;
// the bundled Trivy only becomes default when nothing else is.
func defaultScanner(withTrivy bool) (string, bool) {
	if name := strings.TrimSpace(os.Getenv(defaultScannerEnv)); name != "" {
		return name, true
	}
	if withTrivy {
		return trivyScanner, false
	}
	return "", false
}
