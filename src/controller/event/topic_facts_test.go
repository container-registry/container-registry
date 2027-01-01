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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/auditext/fact"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	"github.com/goharbor/harbor/src/pkg/auditext/model"
	"github.com/goharbor/harbor/src/pkg/auditext/pulllink"
	robotModel "github.com/goharbor/harbor/src/pkg/robot/model"
	v1 "github.com/goharbor/harbor/src/pkg/scan/rest/v1"
)

// input holds every value a resolver may show; the two fixtures differ in all of them.
type input struct{ project, repo, tag, digest, robot, scanner string }

var (
	inputA = input{"library", "library/nginx", "1.25", "sha256:aaa", "robot$ci", "Trivy"}
	inputB = input{"team-b", "team-b/app", "v2", "sha256:bbb", "robot$deploy", "Clair"}
)

func TestTopicEvents_DescriptionFactsCarried(t *testing.T) {
	art := func(in input) *artifact.Artifact {
		return &artifact.Artifact{RepositoryName: in.repo, Digest: in.digest}
	}
	tests := map[string]func(in input) (*model.AuditLogExt, error){
		"create project": func(in input) (*model.AuditLogExt, error) {
			return (&CreateProjectEvent{Project: in.project}).ResolveToAuditLog()
		},
		"delete project": func(in input) (*model.AuditLogExt, error) {
			return (&DeleteProjectEvent{Project: in.project}).ResolveToAuditLog()
		},
		"delete repository": func(in input) (*model.AuditLogExt, error) {
			return (&DeleteRepositoryEvent{Repository: in.repo}).ResolveToAuditLog()
		},
		"create tag": func(in input) (*model.AuditLogExt, error) {
			return (&CreateTagEvent{Repository: in.repo, Tag: in.tag, AttachedArtifact: art(in)}).ResolveToAuditLog()
		},
		"delete tag": func(in input) (*model.AuditLogExt, error) {
			return (&DeleteTagEvent{Repository: in.repo, Tag: in.tag, AttachedArtifact: art(in)}).ResolveToAuditLog()
		},
		"scan": func(in input) (*model.AuditLogExt, error) {
			return (&ScanImageEvent{Scanner: in.scanner, Artifact: &v1.Artifact{Repository: in.repo, Digest: in.digest}}).ResolveToAuditLog()
		},
		"generate sbom": func(in input) (*model.AuditLogExt, error) {
			return (&ScanImageEvent{ScanType: v1.ScanTypeSbom, Scanner: in.scanner, Artifact: &v1.Artifact{Repository: in.repo, Digest: in.digest}}).ResolveToAuditLog()
		},
		"pull direct": func(in input) (*model.AuditLogExt, error) {
			return (&PullArtifactEvent{ArtifactEvent: &ArtifactEvent{Artifact: art(in), Tags: []string{in.tag}}}).ResolveToAuditLog()
		},
		"pull via index": func(in input) (*model.AuditLogExt, error) {
			link := &pulllink.Link{IndexDigest: in.digest + "0", Tag: in.tag, Platform: in.project}
			return (&PullArtifactEvent{ArtifactEvent: &ArtifactEvent{Artifact: art(in)}, Link: link}).ResolveToAuditLog()
		},
		"create robot": func(in input) (*model.AuditLogExt, error) {
			return (&CreateRobotEvent{Robot: &robotModel.Robot{Name: in.robot}}).ResolveToAuditLog()
		},
		"delete robot": func(in input) (*model.AuditLogExt, error) {
			return (&DeleteRobotEvent{Robot: &robotModel.Robot{Name: in.robot}}).ResolveToAuditLog()
		},
	}
	for name, resolve := range tests {
		t.Run(name, func(t *testing.T) {
			a, err := resolve(inputA)
			require.NoError(t, err)
			b, err := resolve(inputB)
			require.NoError(t, err)
			facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
		})
	}
}

func TestScanImageEvent_SBOMRow(t *testing.T) {
	resolve := func(scanType string) *model.AuditLogExt {
		a, err := (&ScanImageEvent{EventType: TopicScanningCompleted, ScanType: scanType, Operator: "alice", Scanner: "Trivy",
			Artifact: &v1.Artifact{NamespaceID: 1, Repository: "library/nginx", Digest: "sha256:aaa"}}).ResolveToAuditLog()
		require.NoError(t, err)
		return a
	}
	scan, sbom := resolve(v1.ScanTypeVulnerability), resolve(v1.ScanTypeSbom)
	assert.Equal(t, resolve(""), scan)
	assert.Equal(t, "Trivy", scan.OperationDescription)
	assert.Equal(t, "generate SBOM: Trivy", sbom.OperationDescription)
	assert.Equal(t, append([]fact.Fact{{Key: "scan.type", Value: "sbom"}}, scan.OperationFacts.Facts()...), sbom.OperationFacts.Facts())

	// every other field, the operation included, is the one of a scan
	sbom.OperationDescription, sbom.OperationFacts = scan.OperationDescription, scan.OperationFacts
	assert.Equal(t, scan, sbom)
	assert.Contains(t, model.EventTypes, sbom.Operation+"_"+sbom.ResourceType)
}

func TestTopicEvents_DescriptionUnchanged(t *testing.T) {
	a := &artifact.Artifact{RepositoryName: "library/nginx", Digest: "sha256:aaa"}
	tag, err := (&CreateTagEvent{Repository: "library/nginx", Tag: "1.25", AttachedArtifact: a}).ResolveToAuditLog()
	require.NoError(t, err)
	assert.Equal(t, "create tag: library/nginx:1.25", tag.OperationDescription)
	assert.Equal(t, []fact.Fact{{Key: "artifact.repository", Value: "library/nginx"}, {Key: "artifact.tag", Value: "1.25"}}, tag.OperationFacts.Facts())

	scan, err := (&ScanImageEvent{Scanner: "Trivy", Artifact: &v1.Artifact{Repository: "library/nginx", Digest: "sha256:aaa"}}).ResolveToAuditLog()
	require.NoError(t, err)
	assert.Equal(t, "Trivy", scan.OperationDescription)
	assert.Equal(t, "library/nginx@sha256:aaa", scan.Resource)
	assert.Equal(t, []fact.Fact{
		{Key: "scanner.name", Value: "Trivy"},
		{Key: "artifact.repository", Value: "library/nginx"},
		{Key: "artifact.digest", Value: "sha256:aaa"},
	}, scan.OperationFacts.Facts())

	pull, err := (&PullArtifactEvent{ArtifactEvent: &ArtifactEvent{Artifact: a}}).ResolveToAuditLog()
	require.NoError(t, err)
	assert.Equal(t, "pull artifact: library/nginx@sha256:aaa (direct)", pull.OperationDescription)
	link := &pulllink.Link{IndexDigest: "sha256:iii", Tag: "1.25", Platform: "linux/arm64"}
	pull, err = (&PullArtifactEvent{ArtifactEvent: &ArtifactEvent{Artifact: a}, Link: link}).ResolveToAuditLog()
	require.NoError(t, err)
	assert.Equal(t, "pull artifact: library/nginx@sha256:aaa (via index sha256:iii tag 1.25, linux/arm64, same token)", pull.OperationDescription)
	assert.Equal(t, []fact.Fact{
		{Key: "artifact.repository", Value: "library/nginx"},
		{Key: "artifact.digest", Value: "sha256:aaa"},
		{Key: "artifact.index.digest", Value: "sha256:iii"},
		{Key: "artifact.index.tag", Value: "1.25"},
		{Key: "artifact.platform", Value: "linux/arm64"},
		{Key: "pull.via", Value: "index"},
	}, pull.OperationFacts.Facts())

	robot, err := (&DeleteRobotEvent{Robot: &robotModel.Robot{Name: "robot$ci"}}).ResolveToAuditLog()
	require.NoError(t, err)
	assert.Equal(t, "delete robot: robot$ci", robot.OperationDescription)
}
