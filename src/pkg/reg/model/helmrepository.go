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

package model

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/goharbor/harbor/src/lib/errors"
)

// RegistryTypeHelmRepository is a list of classic Helm chart repositories, read-only and served as OCI artifacts.
const RegistryTypeHelmRepository = "helm-repository"

const (
	maxChartRepositories   = 20
	maxChartRepositoryURL  = 256
	anyRepositoryFieldName = "any_public_repository"
)

// ChartRepositories returns the URLs of a helm-repository endpoint in search order.
func (r *Registry) ChartRepositories() []string {
	return append([]string{r.URL}, r.AdditionalURLs...)
}

// ChartRepositoryName returns the host and path that name a chart repository
// before a chart. An OCI name cannot hold a port or a capital letter.
func ChartRepositoryName(u *url.URL) string {
	return strings.ToLower(u.Hostname() + strings.TrimSuffix(u.Path, "/"))
}

// nameComponent is a path component of the OCI name grammar.
var nameComponent = regexp.MustCompile(`^[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*$`)

// validNamePath tells whether the path, case folded and without one "/" at the end, is made of OCI name components. No path is fine.
func validNamePath(path string) bool {
	path = strings.TrimPrefix(strings.TrimSuffix(strings.ToLower(path), "/"), "/")
	if path == "" {
		return true
	}
	return !slices.ContainsFunc(strings.Split(path, "/"), func(c string) bool { return !nameComponent.MatchString(c) })
}

// ValidateChartRepositories checks the fields that only a helm-repository endpoint has, and drops a "/" at the end of the further URLs.
func (r *Registry) ValidateChartRepositories() error {
	bad := func(format string, args ...any) error {
		return errors.New(nil).WithCode(errors.BadRequestCode).WithMessagef(format, args...)
	}
	if r.Type != RegistryTypeHelmRepository {
		if len(r.AdditionalURLs) > 0 || r.AnyPublicRepository {
			return bad("additional_urls and %s are only for the type %s", anyRepositoryFieldName, RegistryTypeHelmRepository)
		}
		return nil
	}
	more := make([]string, 0, len(r.AdditionalURLs))
	for _, u := range r.AdditionalURLs {
		more = append(more, strings.TrimRight(strings.TrimSpace(u), "/"))
	}
	r.AdditionalURLs = more
	urls := r.ChartRepositories()
	if len(urls) > maxChartRepositories {
		return bad("at most %d chart repositories are allowed", maxChartRepositories)
	}
	names := map[string]string{}
	for _, raw := range urls {
		u, err := url.Parse(raw)
		reason := ""
		switch {
		case err != nil:
			reason = "it cannot be parsed"
		case u.Scheme != "http" && u.Scheme != "https":
			reason = "it must start with http:// or https://"
		case u.Hostname() == "":
			reason = "it has no host"
		case u.User != nil:
			reason = "it must not hold a login"
		case u.RawQuery != "" || u.ForceQuery || u.Fragment != "":
			reason = "it must not have a query or a fragment"
		case len(raw) > maxChartRepositoryURL:
			reason = "it is too long"
		case !validNamePath(u.Path):
			reason = "its path becomes part of a chart name, so each part between / must be letters and digits, joined by single . or _ or __ or -"
		}
		if reason != "" {
			if u != nil {
				// a query or the user part may hold a token
				u.RawQuery, u.ForceQuery, u.Fragment, u.User = "", false, "", nil
				raw = u.Redacted()
			} else {
				raw = "..."
			}
			return bad("invalid chart repository URL %q: %s", raw, reason)
		}
		name := ChartRepositoryName(u)
		if other, ok := names[name]; ok {
			return bad("chart repositories %q and %q have the same host and path", other, raw)
		}
		names[name] = raw
	}
	// the registry manager keeps a credential only with an access ID, so a secret alone would be lost on save
	if r.Credential != nil && r.Credential.AccessKey == "" && r.Credential.AccessSecret != "" {
		return bad("a secret needs an access ID (a server that takes only a token accepts any name there)")
	}
	// with a list, a changed order could send the login to another host
	if r.Credential != nil && (r.Credential.AccessKey != "" || r.Credential.AccessSecret != "") && (len(urls) > 1 || r.AnyPublicRepository) {
		return bad("a login is only possible with exactly one chart repository and %s off", anyRepositoryFieldName)
	}
	if r.Insecure && r.AnyPublicRepository {
		return bad("insecure cannot be combined with %s", anyRepositoryFieldName)
	}
	return nil
}
