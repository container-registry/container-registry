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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateChartRepositories(t *testing.T) {
	var many []string
	for i := range maxChartRepositories {
		many = append(many, fmt.Sprintf("https://%d.example.com", i))
	}
	helm := func(change func(r *Registry)) *Registry {
		r := &Registry{Type: RegistryTypeHelmRepository, URL: "https://charts.example.com/stable", Credential: &Credential{}}
		change(r)
		return r
	}
	more := func(urls ...string) *Registry { return helm(func(r *Registry) { r.AdditionalURLs = urls }) }
	for want, r := range map[string]*Registry{
		"":  more("https://charts.example.com", "http://10.0.0.1:8080/Charts/"),
		" ": helm(func(r *Registry) { r.Credential.AccessKey = "demo" }),
		"additional_urls and any_public_repository are only for the type helm-repository": {Type: RegistryTypeHarbor, AnyPublicRepository: true},
		"at most 20 chart repositories are allowed":                                       more(many...),
		`invalid chart repository URL "ftp://x": it must start with`:                      more("ftp://x"),
		`"https:///x": it has no host`:                                                    more("https:///x"),
		`"https://x": it must not hold a login`:                                           more("https://demo:secret@x"),
		`invalid chart repository URL "https://x/": it must not have a query`:             more("https://x/?token=y"),
		`it must not have a query`:                                                        more("https://x/#frag"),
		`its path becomes part of a chart name`:                                           more("https://x/my%20charts"),
		`it is too long`:                                                                  more("https://x/" + strings.Repeat("x", 250)),
		`"...": it cannot be parsed`:                                                      more("https://x\x7f"),
		`have the same host and path`:                                                     more("http://CHARTS.example.com:8080/stable/"),
		"a login is only possible with exactly one chart repository":                      helm(func(r *Registry) { r.AdditionalURLs, r.Credential.AccessKey = many[:1], "demo" }),
		"a secret needs an access ID":                                                     helm(func(r *Registry) { r.Credential.AccessSecret = "x" }),
		"one chart repository and any_public_repository off":                              helm(func(r *Registry) { r.AnyPublicRepository, r.Credential.AccessKey, r.Credential.AccessSecret = true, "u", "x" }),
		"insecure cannot be combined":                                                     helm(func(r *Registry) { r.AnyPublicRepository, r.Insecure = true, true }),
	} {
		err := r.ValidateChartRepositories()
		if strings.TrimSpace(want) == "" {
			assert.NoError(t, err)
			for _, u := range r.AdditionalURLs {
				assert.False(t, strings.HasSuffix(u, "/"), u)
			}
		} else {
			assert.ErrorContains(t, err, want)
		}
	}
}

func TestRefusedURLDoesNotRepeatItsQuery(t *testing.T) {
	for _, raw := range []string{"https://x/?token=secret", "https://x/a?token=secret#secret", "https://x/a b?token=secret", "https://x/?"} {
		for _, r := range []*Registry{
			{Type: RegistryTypeHelmRepository, URL: raw},
			{Type: RegistryTypeHelmRepository, URL: "https://x/stable", AdditionalURLs: []string{raw}},
		} {
			err := r.ValidateChartRepositories()
			if assert.Error(t, err, raw) {
				assert.NotContains(t, err.Error(), "secret", raw)
			}
		}
	}
}

func TestPathIsAnOCIName(t *testing.T) {
	for path, ok := range map[string]bool{
		"": true, "/": true, "/stable": true, "/stable/": true, "/Charts/V2": true, "/a.b/c_d/e-f/g__h/i--j": true, "/a/b/c": true,
		"/a//b": false, "/-a": false, "/a-": false, "/a../b": false, "/a_-b": false, "/a___b": false, "/.a": false, "/a/": true, "/a//": false,
		"/my charts": false, "/a+b": false, "/a~b": false, "/a:b": false,
	} {
		assert.Equal(t, ok, validNamePath(path), path)
	}
	for _, path := range []string{"/a//b", "/-a", "/a../b", "/a_-b"} {
		r := &Registry{Type: RegistryTypeHelmRepository, URL: "https://x" + path}
		assert.ErrorContains(t, r.ValidateChartRepositories(), "becomes part of a chart name", path)
	}
	assert.NoError(t, (&Registry{Type: RegistryTypeHelmRepository, URL: "https://x"}).ValidateChartRepositories())
	assert.NoError(t, (&Registry{Type: RegistryTypeHelmRepository, URL: "https://x/stable/"}).ValidateChartRepositories())
}

func TestRefusedLoginInURLIsLeftOut(t *testing.T) {
	for _, raw := range []string{"https://token@x/a", "https://u:p@x/a", "https://u:secret@x/a?q=secret"} {
		err := (&Registry{Type: RegistryTypeHelmRepository, URL: raw}).ValidateChartRepositories()
		if assert.Error(t, err, raw) {
			assert.NotContains(t, err.Error(), "token", raw)
			assert.NotContains(t, err.Error(), "u:", raw)
			assert.NotContains(t, err.Error(), "secret", raw)
			assert.NotContains(t, err.Error(), "@", raw)
		}
	}
}
