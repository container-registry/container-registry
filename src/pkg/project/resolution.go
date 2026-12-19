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

import "context"

// Resolution records which lookup path served a read: the requested project
// and the project names from it to the project that held the content.
type Resolution struct {
	RequestedProjectID int64
	Path               []string
}

type resolutionKey struct{}

// WithResolution stores r in the context of the read it describes.
func WithResolution(ctx context.Context, r *Resolution) context.Context {
	return context.WithValue(ctx, resolutionKey{}, r)
}

// ResolutionFromContext returns the resolution of a read served by a project
// other than the requested one.
func ResolutionFromContext(ctx context.Context) (*Resolution, bool) {
	r, ok := ctx.Value(resolutionKey{}).(*Resolution)
	if !ok || r == nil || len(r.Path) < 2 {
		return nil, false
	}
	return r, true
}
