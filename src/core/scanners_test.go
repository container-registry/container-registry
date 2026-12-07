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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/pkg/scan/dao/scanner"
)

func TestScannersFromEnv(t *testing.T) {
	t.Run("unset yields nothing", func(t *testing.T) {
		t.Setenv(scannerRegistrationsEnv, "")
		regs, err := scannersFromEnv(true)
		require.NoError(t, err)
		assert.Empty(t, regs)
	})

	t.Run("credential from another env var", func(t *testing.T) {
		t.Setenv("NV_CRED", "admin:secret")
		t.Setenv(scannerRegistrationsEnv, `[{"name":"NeuVector","url":"https://NV-Adapter.neuvector:9443/","auth":"Basic","access_credential_env":"NV_CRED","skip_cert_verify":true}]`)
		regs, err := scannersFromEnv(true)
		require.NoError(t, err)
		assert.Equal(t, []scanner.Registration{{
			Name:             "NeuVector",
			URL:              "https://nv-adapter.neuvector:9443",
			Auth:             "Basic",
			AccessCredential: "admin:secret",
			SkipCertVerify:   true,
			Immutable:        true,
		}}, regs)
	})

	errCases := map[string]struct {
		value     string
		withTrivy bool
		want      string
	}{
		"malformed JSON":          {value: `{"name":"x"}`, want: "SCANNER_REGISTRATIONS: json: cannot unmarshal"},
		"unknown field":           {value: `[{"name":"x","url":"http://x","skipCertVerify":true}]`, want: `unknown field "skipCertVerify"`},
		"missing name":            {value: `[{"url":"http://x"}]`, want: "SCANNER_REGISTRATIONS[0]: name is required"},
		"duplicate name":          {value: `[{"name":"a","url":"http://x"},{"name":"a","url":"http://y"}]`, want: "SCANNER_REGISTRATIONS[1]: duplicate name a"},
		"duplicate url":           {value: `[{"name":"a","url":"http://x"},{"name":"b","url":"http://X/"}]`, want: "SCANNER_REGISTRATIONS[1]: duplicate url http://x"},
		"name taken by Trivy":     {value: `[{"name":"Trivy","url":"http://x"}]`, withTrivy: true, want: "name Trivy is taken by the bundled Trivy adapter"},
		"bad scheme":              {value: `[{"name":"a","url":"ftp://x"}]`, want: "SCANNER_REGISTRATIONS[0]: scanner registration validate: invalid scheme: ftp"},
		"unsupported auth":        {value: `[{"name":"a","url":"http://x","auth":"Digest","access_credential":"c"}]`, want: "auth type Digest is not supported"},
		"auth without credential": {value: `[{"name":"a","url":"http://x","auth":"Basic"}]`, want: "access_credential is required for auth type Basic"},
		"both credential sources": {value: `[{"name":"a","url":"http://x","auth":"Basic","access_credential":"u:p","access_credential_env":"X"}]`, want: "not both"},
		"credential env unset":    {value: `[{"name":"a","url":"http://x","auth":"Basic","access_credential_env":"NV_UNSET_FOR_TEST"}]`, want: "environment variable NV_UNSET_FOR_TEST is empty or unset"},
	}
	for name, tc := range errCases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(scannerRegistrationsEnv, tc.value)
			_, err := scannersFromEnv(tc.withTrivy)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}

	t.Run("Trivy name is free when the bundled adapter is off", func(t *testing.T) {
		t.Setenv(scannerRegistrationsEnv, `[{"name":"Trivy","url":"http://external-trivy:8080"}]`)
		regs, err := scannersFromEnv(false)
		require.NoError(t, err)
		assert.Len(t, regs, 1)
	})
}

func TestDefaultScanner(t *testing.T) {
	t.Setenv(defaultScannerEnv, "")
	name, override := defaultScanner(true)
	assert.Equal(t, trivyScanner, name)
	assert.False(t, override)

	name, _ = defaultScanner(false)
	assert.Empty(t, name)

	t.Setenv(defaultScannerEnv, " NeuVector ")
	name, override = defaultScanner(true)
	assert.Equal(t, "NeuVector", name)
	assert.True(t, override)
}
