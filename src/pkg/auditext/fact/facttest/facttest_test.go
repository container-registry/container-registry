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

package facttest

import (
	"fmt"
	"testing"

	"github.com/goharbor/harbor/src/pkg/auditext/fact"
)

type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(string, ...any) { r.failed = true }

func TestAssertCarried(t *testing.T) {
	carried := func(name string, enabled bool) (string, fact.Text) {
		ft := fact.Text{}.Lit("update feature ").Fact("feature.name", name).Lit(", enabled: ").Fact("feature.enabled", enabled)
		return ft.String(), ft
	}
	pasted := func(name string, enabled bool) (string, fact.Text) {
		ft := fact.Text{}.Lit("update feature ").Fact("feature.name", name).Lit(fmt.Sprintf(", enabled: %t", enabled))
		return ft.String(), ft
	}
	notRendered := func(name string, enabled bool) (string, fact.Text) {
		_, ft := carried(name, enabled)
		return fmt.Sprintf("update feature %s, enabled: %t, by alice", name, enabled), ft
	}
	tests := []struct {
		name    string
		resolve func(string, bool) (string, fact.Text)
		b       string
		fail    bool
	}{
		{"every value is a fact", carried, "scan", false},
		{"value pasted into the text", pasted, "scan", true},
		{"text not rendered from facts", notRendered, "scan", true},
		{"inputs that do not vary", carried, "gc", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &recorder{TB: t}
			da, a := tt.resolve("gc", true)
			db, b := tt.resolve(tt.b, false)
			AssertCarried(r, da, a, db, b)
			if r.failed != tt.fail {
				t.Errorf("failed = %v, want %v", r.failed, tt.fail)
			}
		})
	}
}
