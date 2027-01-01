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

package dao

import (
	"testing"

	"github.com/goharbor/harbor/src/lib/q"
)

func TestWithColumnsFiltersByAPINames(t *testing.T) {
	query := q.New(q.KeyWords{
		"operation_result":                 false,
		"operation_description":            &q.FuzzyMatchValue{Value: "x"},
		"operation_result__exact":          true,
		"operation_description__icontains": "tf",
		"username":                         "bob",
	})
	got := withColumns(query).Keywords
	if got["op_result"] != false || got["op_desc"] == nil || got["username"] != "bob" || len(got) != 5 {
		t.Fatalf("withColumns() keywords = %v, want op_result, op_desc, operators and username", got)
	}
	if got["op_result__exact"] != true || got["op_desc__icontains"] != "tf" {
		t.Fatalf("withColumns() dropped query operators: %v", got)
	}
	if _, kept := query.Keywords["op_result"]; kept {
		t.Fatal("withColumns() changed the caller's query")
	}
}
