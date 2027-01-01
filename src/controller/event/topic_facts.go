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

package event

import (
	"github.com/goharbor/harbor/src/pkg/auditext/fact"
	"github.com/goharbor/harbor/src/pkg/auditext/pulllink"
	"github.com/goharbor/harbor/src/pkg/auditext/summary"
	v1 "github.com/goharbor/harbor/src/pkg/scan/rest/v1"
)

// op is the resolver's constant operation word, never a value from the event.
func projectText(op, project string) fact.Text {
	return fact.Text{}.Lit(op+" project: ").Fact("project.name", project)
}

func repositoryText(repository string) fact.Text {
	return fact.Text{}.Lit("delete repository: ").Fact("artifact.repository", repository)
}

func tagText(op, repository, tag string) fact.Text {
	return fact.Text{}.Lit(op+" tag: ").Fact("artifact.repository", repository).Lit(":").Fact("artifact.tag", tag)
}

func robotText(op, robot string) fact.Text {
	return fact.Text{}.Lit(op+" robot: ").Fact("robot.name", robot)
}

// scanText shows the scanner; the repository and digest are in the resource.
func scanText(scanType, scanner, repository, digest string) fact.Text {
	t := fact.Text{}
	if scanType == v1.ScanTypeSbom {
		t = t.Carry(summary.ScanTypeKey, scanType).Lit("generate SBOM: ")
	}
	return t.Fact("scanner.name", scanner).Carry("artifact.repository", repository).Carry("artifact.digest", digest)
}

// pullText says whether the manifest came through an index on the same token or directly.
func pullText(repository, digest string, tags []string, link *pulllink.Link) fact.Text {
	t := fact.Text{}.Lit("pull artifact: ").Fact("artifact.repository", repository).Lit("@").Fact("artifact.digest", digest)
	if len(tags) > 0 {
		t = t.Carry("artifact.tag", tags[0])
	}
	if link == nil {
		return t.Lit(" (direct)").Carry("pull.via", "direct")
	}
	t = t.Lit(" (via index ").Fact("artifact.index.digest", link.IndexDigest)
	if link.Tag != "" {
		t = t.Lit(" tag ").Fact("artifact.index.tag", link.Tag)
	}
	if link.Platform != "" {
		t = t.Lit(", ").Fact("artifact.platform", link.Platform)
	}
	return t.Lit(", same token)").Carry("pull.via", "index")
}
