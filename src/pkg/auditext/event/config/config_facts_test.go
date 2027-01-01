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

package config

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/event/metadata/commonevent"
	"github.com/goharbor/harbor/src/controller/event/model"
	"github.com/goharbor/harbor/src/pkg/auditext/fact"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	"github.com/goharbor/harbor/src/pkg/notifier/event"
)

// describeChanges renders each change as the description shows it.
func describeChanges(payload string, before map[string]string) []string {
	var out []string
	for _, c := range changes(payload, before) {
		out = append(out, c.String())
	}
	return out
}

func resolveConfig(t *testing.T, payload string, before map[string]string) *model.CommonEvent {
	evt := &event.Event{}
	ce := &commonevent.Metadata{RequestMethod: http.MethodPut, RequestPayload: payload, Before: before, ResponseCode: http.StatusOK}
	require.NoError(t, (&resolver{}).Resolve(ce, evt))
	return evt.Data.(*model.CommonEvent)
}

func TestConfigDescriptionFactsCarried(t *testing.T) {
	a := resolveConfig(t, `{"auth_mode":"ldap_auth","ldap_url":"ldap://a","ldap_search_password":"x"}`,
		map[string]string{"auth_mode": "db_auth"})
	b := resolveConfig(t, `{"auth_mode":"oidc_auth","ldap_url":"ldap://b","ldap_search_password":"y"}`,
		map[string]string{"auth_mode": "ldap_auth"})
	assert.Equal(t, "update configuration: auth_mode db_auth -> ldap_auth, ldap_search_password changed, ldap_url -> ldap://a", a.OperationDescription)
	facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
	assert.Equal(t, []fact.Fact{
		{Key: "configuration.auth_mode.old", Value: "db_auth"},
		{Key: "configuration.auth_mode.new", Value: "ldap_auth"},
		{Key: "configuration.ldap_search_password.changed", Value: true},
		{Key: "configuration.ldap_url.new", Value: "ldap://a"},
	}, a.OperationFacts.Facts(), "a sensitive setting carries no value")
}

func TestConfigDescriptionFactsKeepFullValues(t *testing.T) {
	long := strings.Repeat("a", 500)
	e := resolveConfig(t, `{"ldap_base_dn":"`+long+`"}`, map[string]string{"ldap_base_dn": "dc=x"})
	assert.Equal(t, []fact.Fact{
		{Key: "configuration.ldap_base_dn.old", Value: "dc=x"},
		{Key: "configuration.ldap_base_dn.new", Value: long},
	}, e.OperationFacts.Facts())
	assert.Equal(t, "update configuration", resolveConfig(t, `{}`, nil).OperationDescription)
}
