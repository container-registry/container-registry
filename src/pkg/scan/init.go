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

package scan

import (
	"context"
	"slices"

	"github.com/goharbor/harbor/src/common/utils"
	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/q"
	"github.com/goharbor/harbor/src/pkg/scan/dao/scanner"
	sc "github.com/goharbor/harbor/src/pkg/scan/scanner"
)

var (
	scannerManager = sc.New()
)

// EnsureScanners creates or updates the wanted scanner registrations. An existing
// registration is matched by name, then by URL, and adopted: all fields the caller
// sets are synced to it.
func EnsureScanners(ctx context.Context, wantedScanners []scanner.Registration) (err error) {
	if len(wantedScanners) == 0 {
		return
	}
	names := make([]string, len(wantedScanners))
	for i, ws := range wantedScanners {
		names[i] = ws.Name
	}

	list, err := scannerManager.List(ctx, q.New(q.KeyWords{"name__in": names}))
	if err != nil {
		return errors.Errorf("listing scanners: %v", err)
	}
	existingScanners := make(map[string]*scanner.Registration)
	for _, li := range list {
		existingScanners[li.Name] = li
	}

	wantedNames := make(map[string]bool, len(wantedScanners))
	for _, ws := range wantedScanners {
		wantedNames[ws.Name] = true
	}

	// Entries that exist by name go first: they may move off a URL another entry wants.
	ordered := slices.Clone(wantedScanners)
	slices.SortStableFunc(ordered, func(a, b scanner.Registration) int {
		_, aExists := existingScanners[a.Name]
		_, bExists := existingScanners[b.Name]
		switch {
		case aExists == bExists:
			return 0
		case aExists:
			return -1
		default:
			return 1
		}
	})

	for _, ws := range ordered {
		if ws.URL, err = lib.ValidateURL(ws.URL, "http", "https"); err != nil {
			return errors.Errorf("invalid URL of scanner registration %s: %v", ws.Name, err)
		}
		existing := existingScanners[ws.Name]
		if existing == nil {
			if existing, err = adoptableByURL(ctx, ws, wantedNames); err != nil {
				return err
			}
		}
		if existing == nil {
			_, createErr := scannerManager.Create(ctx, &ws)
			if createErr == nil {
				log.Infof("Successfully registered %s scanner at %s", ws.Name, ws.URL)
				continue
			}
			// Another core replica starting at the same time may have created it first, or
			// taken over the URL under another name.
			if existing, err = findByName(ctx, ws.Name); err != nil {
				if existing, err = adoptableByURL(ctx, ws, wantedNames); err != nil {
					return err
				}
				if existing == nil {
					return errors.Errorf("creating registration %s at %s failed: %v", ws.Name, ws.URL, createErr)
				}
			}
		}
		if existing.Name != ws.Name || !existing.Immutable && ws.Immutable {
			log.Infof("Taking over scanner registration %s at %s as %s", existing.Name, existing.URL, ws.Name)
		}
		if !syncRegistration(existing, &ws) {
			log.Infof("Scanner registration already exists: %s", ws.URL)
			continue
		}
		if err := scannerManager.Update(ctx, existing); err != nil {
			return errors.Errorf("updating registration %s to %s failed: %v", ws.Name, ws.URL, err)
		}
		log.Infof("Successfully updated %s scanner to %s", ws.Name, ws.URL)
	}

	return
}

// adoptableByURL returns the registration that already holds the wanted URL. The URL column is
// unique, so a registration made by hand for the same endpoint, or one renamed in the
// configuration, would make the create fail. It is taken over unless another wanted entry
// claims it by name.
func adoptableByURL(ctx context.Context, ws scanner.Registration, wantedNames map[string]bool) (*scanner.Registration, error) {
	byURL, err := scannerManager.List(ctx, q.New(q.KeyWords{"url": ws.URL}))
	if err != nil {
		return nil, errors.Errorf("listing scanners: %v", err)
	}
	if len(byURL) == 0 {
		return nil, nil //nolint:nilnil // no registration holds the URL
	}
	if holder := byURL[0]; holder.Name != ws.Name && wantedNames[holder.Name] {
		return nil, errors.Errorf("scanner %s: url %s is registered to scanner %s", ws.Name, ws.URL, holder.Name)
	}
	return byURL[0], nil
}

func findByName(ctx context.Context, name string) (*scanner.Registration, error) {
	list, err := scannerManager.List(ctx, q.New(q.KeyWords{"name": name}))
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.NotFoundError(nil).WithMessagef("scanner %s not found", name)
	}
	return list[0], nil
}

// syncRegistration copies the managed fields of wanted onto existing and reports
// whether anything changed.
func syncRegistration(existing, wanted *scanner.Registration) bool {
	changed := false
	set := func(dst *string, v string) {
		if *dst != v {
			*dst = v
			changed = true
		}
	}
	setBool := func(dst *bool, v bool) {
		if *dst != v {
			*dst = v
			changed = true
		}
	}
	set(&existing.Name, wanted.Name)
	if !utils.EqualURL(existing.URL, wanted.URL) {
		existing.URL = wanted.URL
		changed = true
	}
	set(&existing.Description, wanted.Description)
	set(&existing.Auth, wanted.Auth)
	set(&existing.AccessCredential, wanted.AccessCredential)
	setBool(&existing.SkipCertVerify, wanted.SkipCertVerify)
	setBool(&existing.UseInternalAddr, wanted.UseInternalAddr)
	setBool(&existing.Immutable, wanted.Immutable)
	setBool(&existing.Disabled, wanted.Disabled)
	return changed
}

// EnsureDefaultScanner sets the named scanner as the system default. Without
// override it leaves an already set default alone, so a choice made in the UI wins.
func EnsureDefaultScanner(ctx context.Context, scannerName string, override bool) (err error) {
	defaultScanner, err := scannerManager.GetDefault(ctx)
	if err != nil {
		err = errors.Errorf("getting default scanner: %v", err)
		return
	}
	if defaultScanner != nil && (!override || defaultScanner.Name == scannerName) {
		log.Infof("Skipped setting %s as the default scanner. The default scanner is already set to %s", scannerName, defaultScanner.URL)
		return
	}
	scanners, err := scannerManager.List(ctx, q.New(q.KeyWords{"name": scannerName}))
	if err != nil {
		err = errors.Errorf("listing scanners: %v", err)
		return
	}
	if len(scanners) != 1 {
		return errors.Errorf("expected only one scanner with name %v but got %d", scannerName, len(scanners))
	}
	err = scannerManager.SetAsDefault(ctx, scanners[0].UUID)
	if err != nil {
		err = errors.Errorf("setting %s as default scanner: %v", scannerName, err)
	}
	return
}

// RemoveImmutableScanners removes immutable scanner Registrations with the specified endpoint URLs.
func RemoveImmutableScanners(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}
	query := q.New(q.KeyWords{"immutable": true, "name__in": names})

	// TODO Instead of executing 1 to N SQL queries we might want to delete multiple rows with scannerManager.DeleteByImmutableAndURLIn(true, []string{})
	registrations, err := scannerManager.List(ctx, query)
	if err != nil {
		return errors.Errorf("listing scanners: %v", err)
	}

	for _, reg := range registrations {
		if err := scannerManager.Delete(ctx, reg.UUID); err != nil {
			return errors.Errorf("deleting scanner: %s: %v", reg.UUID, err)
		}
	}

	return nil
}

// ReleaseImmutableScanners makes the immutable registrations whose name is not in keep editable
// again, so administrators can delete them. Releasing instead of deleting keeps scan reports and
// project assignments when a core pod with an older configuration starts during a rollout, or
// when the configuration drops a scanner by mistake.
func ReleaseImmutableScanners(ctx context.Context, keep []string) error {
	registrations, err := scannerManager.List(ctx, q.New(q.KeyWords{"immutable": true}))
	if err != nil {
		return errors.Errorf("listing scanners: %v", err)
	}

	for _, reg := range registrations {
		if slices.Contains(keep, reg.Name) {
			continue
		}
		if err := scannerManager.Release(ctx, reg.UUID); err != nil {
			return errors.Errorf("releasing scanner %s: %v", reg.Name, err)
		}
		log.Infof("Scanner registration %s at %s is no longer configured and can be edited or deleted in the UI", reg.Name, reg.URL)
	}

	return nil
}
