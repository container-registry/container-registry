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

// Package facttest checks that audit descriptions carry every value they show.
package facttest

import (
	"strings"
	"testing"

	"github.com/goharbor/harbor/src/pkg/auditext/fact"
)

// AssertCarried checks two descriptions of the same kind of event, resolved
// from inputs that differ in every value. Each description must render from
// its facts, every shown fact must differ between the two, and the text left
// after removing the facts must be the same, so no value is plain text.
func AssertCarried(t testing.TB, descA string, a fact.Text, descB string, b fact.Text) {
	t.Helper()
	if descA != a.String() || descB != b.String() {
		t.Fatalf("description is not rendered from its facts: %q vs %q, %q vs %q", descA, a.String(), descB, b.String())
	}
	if a.Skeleton() != b.Skeleton() {
		t.Fatalf("description shows a value that is not a fact: %q vs %q", a.Skeleton(), b.Skeleton())
	}
	fa, fb := a.Facts(), b.Facts()
	if len(fa) != len(fb) {
		t.Fatalf("fact count differs: %v vs %v", fa, fb)
	}
	for i := range fa {
		if fa[i].Key != fb[i].Key {
			t.Fatalf("fact %d key differs: %q vs %q", i, fa[i].Key, fb[i].Key)
		}
		if strings.Contains(a.Skeleton(), "{"+fa[i].Key+"}") && fa[i].Value == fb[i].Value {
			t.Fatalf("fact %q has the same value %v in both inputs; vary every input", fa[i].Key, fa[i].Value)
		}
	}
}
