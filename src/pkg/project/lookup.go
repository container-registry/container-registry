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

	"github.com/goharbor/harbor/src/pkg/project/models"
)

// LookupEntry is one project a read from a root project searches, with the
// project names leading from the root to it, root first.
type LookupEntry struct {
	Project *models.Project
	Path    []string
}

// LookupFunc returns the projects a read from root searches, in order.
type LookupFunc func(ctx context.Context, root *models.Project) ([]LookupEntry, error)

var lookup LookupFunc

// RegisterLookup sets the lookup used by Lookup and LookupPaths. Call it once, from init.
func RegisterLookup(fn LookupFunc) {
	if fn == nil {
		panic("nil project lookup")
	}
	if lookup != nil {
		panic("project lookup already registered")
	}
	lookup = fn
}

// LookupPaths returns the projects a read from root searches, in order, each
// with its path. Without a registered lookup that is root alone.
func LookupPaths(ctx context.Context, root *models.Project) ([]LookupEntry, error) {
	if lookup == nil {
		return []LookupEntry{{Project: root, Path: []string{root.Name}}}, nil
	}
	return lookup(ctx, root)
}

// Lookup returns the projects a read from root searches, in order.
func Lookup(ctx context.Context, root *models.Project) ([]*models.Project, error) {
	entries, err := LookupPaths(ctx, root)
	if err != nil {
		return nil, err
	}
	out := make([]*models.Project, len(entries))
	for i, e := range entries {
		out[i] = e.Project
	}
	return out, nil
}
