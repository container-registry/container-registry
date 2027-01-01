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

package reg

import (
	"context"

	"github.com/goharbor/harbor/src/pkg/reg/model"
)

// SigningIssueFunc says why content of an endpoint cannot be verified; empty when it can.
type SigningIssueFunc func(ctx context.Context, registry *model.Registry) string

const (
	// SigningIssueNoKeys means the endpoint has no signing keys.
	SigningIssueNoKeys = "no_signing_keys"
	// SigningIssueUnverified means the endpoint's keys did not verify the upstream content.
	SigningIssueUnverified = "signature_not_verified"
	// SigningIssueIndex means the upstream content is signed, but an index it lists cannot be used.
	SigningIssueIndex = "index_unusable"
)

var signingIssue SigningIssueFunc

// RegisterSigningIssue sets the check used by SigningIssue. Call it once, from init.
func RegisterSigningIssue(fn SigningIssueFunc) {
	if fn == nil {
		panic("nil signing issue check")
	}
	if signingIssue != nil {
		panic("signing issue check already registered")
	}
	signingIssue = fn
}

// SigningIssue says why content of the endpoint cannot be verified. Without a
// registered check there is no issue.
func SigningIssue(ctx context.Context, registry *model.Registry) string {
	if signingIssue == nil {
		return ""
	}
	return signingIssue(ctx, registry)
}
