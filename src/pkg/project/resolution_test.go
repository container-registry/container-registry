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
)

func TestResolution(t *testing.T) {
	_, ok := ResolutionFromContext(context.Background())
	assert.False(t, ok)

	ctx := WithResolution(context.Background(), &Resolution{RequestedProjectID: 1, Path: []string{"a"}})
	_, ok = ResolutionFromContext(ctx)
	assert.False(t, ok)

	want := &Resolution{RequestedProjectID: 1, Path: []string{"a", "b"}}
	got, ok := ResolutionFromContext(WithResolution(context.Background(), want))
	assert.True(t, ok)
	assert.Equal(t, want, got)
}
