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
	"strings"

	"github.com/goharbor/harbor/src/lib/errors"
)

// RegistryTypeHelmRepository is a list of classic Helm chart repositories, read-only and served as OCI artifacts.
const RegistryTypeHelmRepository = "helm-repository"

const (
	maxChartRepositories   = 20
	maxChartRepositoryURL  = 256
	anyRepositoryFieldName = "any_public_repository"
	nameCharacters         = "abcdefghijklmnopqrstuvwxyz0123456789._-/"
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
		case strings.ContainsFunc(strings.ToLower(u.Path), func(c rune) bool { return !strings.ContainsRune(nameCharacters, c) }):
			reason = "its path may only hold letters, digits and . _ - /, as it becomes part of a chart name"
		}
		if reason != "" {
			if u != nil {
				// a query may hold a token
				u.RawQuery, u.ForceQuery, u.Fragment = "", false, ""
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
	// with a list, a changed order could send the login to another host
	if r.Credential != nil && (r.Credential.AccessKey != "" || r.Credential.AccessSecret != "") && (len(urls) > 1 || r.AnyPublicRepository) {
		return bad("a login is only possible with exactly one chart repository and %s off", anyRepositoryFieldName)
	}
	if r.Insecure && r.AnyPublicRepository {
		return bad("insecure cannot be combined with %s", anyRepositoryFieldName)
	}
	return nil
}
