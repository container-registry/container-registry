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
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func accessoryModelImports(t *testing.T, file string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	require.NoError(t, err)

	var models []string
	for _, imp := range f.Imports {
		if strings.Contains(imp.Path.Value, "/pkg/accessory/model/") {
			models = append(models, imp.Path.Value)
		}
	}
	return models
}

// Garbage collection cannot delete accessories whose model is not registered in jobservice.
func TestAccessoryModelsCoverCore(t *testing.T) {
	core := accessoryModelImports(t, "../core/main.go")
	require.NotEmpty(t, core)
	require.Subset(t, accessoryModelImports(t, "main.go"), core)
}
