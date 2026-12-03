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

// LookupFunc returns the projects a read from root searches, in order.
type LookupFunc func(ctx context.Context, root *models.Project) ([]*models.Project, error)

var lookup LookupFunc

// RegisterLookup sets the lookup used by Lookup. Call it once, from init.
func RegisterLookup(fn LookupFunc) {
	if fn == nil {
		panic("nil project lookup")
	}
	if lookup != nil {
		panic("project lookup already registered")
	}
	lookup = fn
}

// Lookup returns the projects a read from root searches, in order. Without a
// registered lookup that is root alone.
func Lookup(ctx context.Context, root *models.Project) ([]*models.Project, error) {
	if lookup == nil {
		return []*models.Project{root}, nil
	}
	return lookup(ctx, root)
}
