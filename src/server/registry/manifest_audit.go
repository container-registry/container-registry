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

package registry

import (
	"net/http"

	"github.com/opencontainers/go-digest"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/controller/event/operator"
	"github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/auditext/pulllink"
	securitymiddleware "github.com/goharbor/harbor/src/server/middleware/security"
)

// auditPull decides whether a successful manifest request fires a pull event:
// every GET does. Docker and containerd resolve a tag with HEAD and then GET
// the digest, so the tag from that HEAD is handed back for the GET. An index
// GET links what it names to its token, so their rows can name the index.
func auditPull(req *http.Request, art *artifact.Artifact, reference string, body []byte) (tag string, link *pulllink.Link, audit bool) {
	if req.UserAgent() == common.UserAgent {
		return "", nil, false
	}
	ctx := req.Context()
	client := operator.FromContext(ctx) + "|" + securitymiddleware.GetClientIP(req) + "|" + art.RepositoryName
	_, byDigest := digest.Parse(reference)
	byTag := byDigest != nil

	if req.Method == http.MethodHead {
		if byTag {
			pulllink.NoteTag(ctx, client, art.Digest, reference)
		}
		return "", nil, false
	}
	// the hint names only the next GET, which may itself be by tag
	tag = pulllink.TakeTag(ctx, client, art.Digest)
	pulled := tag
	if byTag {
		tag, pulled = "", reference
	}
	token := tokenID(req)
	if l, ok := pulllink.Find(ctx, token, art.RepositoryName, art.Digest); ok {
		link = &l
	}
	if art.IsImageIndex() {
		pulllink.NoteIndex(ctx, token, art.RepositoryName, art.Digest, pulled, body)
	}
	return tag, link, true
}

// tokenID returns the jti of the bearer token behind req, empty for basic auth.
func tokenID(req *http.Request) string {
	sc, _ := security.FromContext(req.Context())
	if t, ok := sc.(interface{ TokenID() string }); ok {
		return t.TokenID()
	}
	return ""
}
