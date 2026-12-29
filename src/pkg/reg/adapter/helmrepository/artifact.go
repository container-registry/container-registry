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

package helmrepository

import (
	"encoding/json"
	"strings"

	"github.com/opencontainers/go-digest"
	"github.com/opencontainers/image-spec/specs-go"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	chart "helm.sh/helm/v4/pkg/chart/v2"
)

// Media types of Helm's registry package.
const (
	configMediaType = "application/vnd.cncf.helm.config.v1+json"
	chartMediaType  = "application/vnd.cncf.helm.chart.content.v1.tar+gzip"
	provMediaType   = "application/vnd.cncf.helm.chart.provenance.v1.prov"
)

// ociArtifact is a chart as an OCI registry serves it.
type ociArtifact struct {
	record
	Manifest  []byte
	ConfigRaw []byte
	// Provenance is the .prov file, a layer without a URL.
	Provenance []byte
}

func (a *ociArtifact) bytes() int { return len(a.Manifest) + len(a.ConfigRaw) + len(a.Provenance) }

// layer is content that stays upstream if it has a URL.
type layer struct {
	URL    string
	Digest digest.Digest
	Size   int64
}

// buildArtifact makes the config and manifest "helm push" would make. Two
// Harbors, and one Harbor after its cache is gone, must get the same digest, so
// nothing but the chart goes in: no time of creation, neither from a clock nor
// from the index, which gets new times whenever its owner rebuilds it.
func buildArtifact(meta *chart.Metadata, origin string, content layer, prov []byte) (*ociArtifact, error) {
	config, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	// the chart comes first: Harbor reads values and readme from the first layer
	layers := []layer{content}
	descriptors := []v1.Descriptor{{MediaType: chartMediaType, Digest: content.Digest, Size: content.Size}}
	if prov != nil {
		l := layer{Digest: digest.FromBytes(prov), Size: int64(len(prov))}
		layers = append(layers, l)
		descriptors = append(descriptors, v1.Descriptor{MediaType: provMediaType, Digest: l.Digest, Size: l.Size})
	}
	manifest, err := json.Marshal(v1.Manifest{
		Versioned:   specs.Versioned{SchemaVersion: 2},
		MediaType:   v1.MediaTypeImageManifest,
		Config:      v1.Descriptor{MediaType: configMediaType, Digest: digest.FromBytes(config), Size: int64(len(config))},
		Layers:      descriptors,
		Annotations: annotationsOf(meta, origin),
	})
	if err != nil {
		return nil, err
	}
	return &ociArtifact{
		record:   record{Digest: digest.FromBytes(manifest), Size: int64(len(manifest)), Config: digest.FromBytes(config), Layers: layers},
		Manifest: manifest, ConfigRaw: config, Provenance: prov,
	}, nil
}

// originAnnotation names the chart repository by host and path.
const originAnnotation = "io.goharbor.chart.repository"

// annotationsOf follows generateOCIAnnotations of Helm's registry package, without the time of creation, and adds the origin.
func annotationsOf(meta *chart.Metadata, origin string) map[string]string {
	annotations := map[string]string{}
	for k, v := range meta.Annotations {
		annotations[k] = v
	}
	delete(annotations, v1.AnnotationTitle)
	delete(annotations, v1.AnnotationVersion)
	set := func(key, value string, override bool) {
		if _, ok := annotations[key]; strings.TrimSpace(value) != "" && (override || !ok) {
			annotations[key] = value
		}
	}
	set(originAnnotation, origin, true)
	set(v1.AnnotationTitle, meta.Name, true)
	set(v1.AnnotationVersion, meta.Version, true)
	set(v1.AnnotationDescription, meta.Description, false)
	set(v1.AnnotationURL, meta.Home, false)
	if len(meta.Sources) > 0 {
		set(v1.AnnotationSource, meta.Sources[0], false)
	}
	var authors []string
	for _, m := range meta.Maintainers {
		author := m.Name
		if m.Email != "" {
			author += " (" + m.Email + ")"
		}
		authors = append(authors, author)
	}
	set(v1.AnnotationAuthors, strings.Join(authors, ", "), false)
	return annotations
}
