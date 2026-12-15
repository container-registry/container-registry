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
	"time"

	"github.com/opencontainers/go-digest"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/controller/event/operator"
	"github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/auditext/collapse"
	securitymiddleware "github.com/goharbor/harbor/src/server/middleware/security"
)

const (
	// pullWindowTTL bounds how long a tag HEAD names the digest GET that follows it.
	pullWindowTTL = time.Minute
	// pullWindowMaxEntries caps the memory the window may hold.
	pullWindowMaxEntries = 50000
)

// pulls hands the tag of a HEAD to the digest GET of the same pull.
var pulls = collapse.NewWindow(pullWindowTTL, pullWindowMaxEntries)

// auditPull decides whether a successful manifest request fires a pull event:
// every GET does. Docker and containerd resolve a tag with HEAD and then GET
// the digest, so the tag from that HEAD is handed back for the GET.
func auditPull(req *http.Request, art *artifact.Artifact, reference string) (tag string, audit bool) {
	if req.UserAgent() == common.UserAgent {
		return "", false
	}
	client := operator.FromContext(req.Context()) + "|" + securitymiddleware.GetClientIP(req) + "|" + art.RepositoryName
	_, byDigest := digest.Parse(reference)
	byTag := byDigest != nil

	if req.Method == http.MethodHead {
		if byTag {
			pulls.Put(client+"|tag|"+art.Digest, reference)
		}
		return "", false
	}
	if !byTag {
		// the hint belongs to the one GET that follows its HEAD
		tag, _ = pulls.Take(client + "|tag|" + art.Digest)
	} else {
		// a GET by tag carries its tag; drop the hint so a later digest pull
		// does not inherit it
		pulls.Take(client + "|tag|" + art.Digest)
	}
	return tag, true
}
