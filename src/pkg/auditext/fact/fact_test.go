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

package fact

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestText(t *testing.T) {
	var empty Text
	assert.Equal(t, "", empty.String())
	assert.Nil(t, empty.Facts())

	base := Text{}.Lit("update feature ").Fact("feature.name", "scan")
	on := base.Lit(", enabled: ").Fact("feature.enabled", true)
	off := base.Lit(", kind ").Shown("member.type", "group", "a group").Carry("artifact.digest", "sha256:1")

	assert.Equal(t, "update feature scan, enabled: true", on.String())
	assert.Equal(t, "update feature {feature.name}, enabled: {feature.enabled}", on.Skeleton())
	assert.Equal(t, []Fact{{"feature.name", "scan"}, {"feature.enabled", true}}, on.Facts())

	assert.Equal(t, "update feature scan, kind a group", off.String())
	assert.Equal(t, "update feature {feature.name}, kind {member.type}", off.Skeleton())
	assert.Equal(t, []Fact{{"feature.name", "scan"}, {"member.type", "group"}, {"artifact.digest", "sha256:1"}}, off.Facts())

	assert.Equal(t, "update feature scan", base.String(), "appending to a copy leaves the base alone")

	joined := base.Lit(": ").Append(Text{}.Lit("enabled ").Fact("feature.enabled", false))
	assert.Equal(t, "update feature scan: enabled false", joined.String())
	assert.Equal(t, []Fact{{"feature.name", "scan"}, {"feature.enabled", false}}, joined.Facts())
}
