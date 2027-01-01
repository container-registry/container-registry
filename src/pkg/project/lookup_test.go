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

package project

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/pkg/project/models"
)

func TestLookup(t *testing.T) {
	root := &models.Project{ProjectID: 1, Name: "a"}
	got, err := Lookup(context.Background(), root)
	require.NoError(t, err)
	assert.Equal(t, []*models.Project{root}, got)
	paths, err := LookupPaths(context.Background(), root)
	require.NoError(t, err)
	assert.Equal(t, []LookupEntry{{Project: root, Path: []string{"a"}}}, paths)

	other := &models.Project{ProjectID: 2, Name: "c"}
	RegisterLookup(func(_ context.Context, p *models.Project) ([]LookupEntry, error) {
		return []LookupEntry{{Project: p, Path: []string{"a"}}, {Project: other, Path: []string{"a", "b", "c"}}}, nil
	})
	t.Cleanup(func() { lookup = nil })
	got, err = Lookup(context.Background(), root)
	require.NoError(t, err)
	assert.Equal(t, []*models.Project{root, other}, got)
	paths, err = LookupPaths(context.Background(), root)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, paths[1].Path)
	assert.Panics(t, func() {
		RegisterLookup(func(context.Context, *models.Project) ([]LookupEntry, error) { return nil, nil })
	})
}
