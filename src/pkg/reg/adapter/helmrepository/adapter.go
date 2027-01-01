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
	"bytes"
	"context"
	"io"
	"time"

	"github.com/opencontainers/image-spec/specs-go"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	adp "github.com/goharbor/harbor/src/pkg/reg/adapter"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

const (
	healthTimeout = 30 * time.Second
	healthBytes   = 64 << 10
)

func init() {
	if err := adp.RegisterFactory(model.RegistryTypeHelmRepository, new(factory)); err != nil {
		log.Errorf("failed to register factory for %s: %v", model.RegistryTypeHelmRepository, err)
	}
}

type factory struct{}

// Create ...
func (f *factory) Create(r *model.Registry) (adp.Adapter, error) {
	return newAdapter(r, cache.Default())
}

// AdapterPattern ...
func (f *factory) AdapterPattern() *model.AdapterPattern { return nil }

var indexes = newIndexCache()

type adapter struct {
	registry *model.Registry
	sources  []*source // in search order
	records  *records
}

var (
	_ adp.Adapter          = (*adapter)(nil)
	_ adp.ArtifactRegistry = (*adapter)(nil)
)

func newAdapter(registry *model.Registry, c cache.Cache) (*adapter, error) {
	if err := registry.ValidateChartRepositories(); err != nil {
		return nil, err
	}
	a := &adapter{registry: registry, records: newRecords(c, registry.ID)}
	for _, u := range registry.ChartRepositories() {
		src, err := newSource(registry, u)
		if err != nil {
			return nil, errors.BadRequestError(err)
		}
		a.sources = append(a.sources, src)
	}
	return a, nil
}

// Info ...
func (a *adapter) Info() (*model.RegistryInfo, error) {
	return &model.RegistryInfo{
		Type:                     model.RegistryTypeHelmRepository,
		SupportedResourceTypes:   []string{},
		SupportedResourceFilters: []*model.FilterStyle{},
		SupportedTriggers:        []string{},
	}, nil
}

// HealthCheck is fine if one repository answers: Harbor asks nothing upstream of an unhealthy endpoint.
func (a *adapter) HealthCheck() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), healthTimeout)
	defer cancel()
	results := make(chan error, len(a.sources))
	for _, src := range a.sources {
		go func() {
			err := src.ping(ctx)
			if err != nil {
				log.Errorf("health check of chart repository %s failed: %v", src.client.base.Redacted(), err)
			}
			results <- err
		}()
	}
	status := model.Unhealthy
	for range a.sources {
		if err := <-results; err == nil {
			status = model.Healthy
		}
	}
	return status, nil
}

// ping reads the start of index.yaml only: it runs every few minutes, and an index can have 27 MB.
func (s *source) ping(ctx context.Context) error {
	resp, err := s.client.get(ctx, s.client.base.JoinPath("index.yaml"), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	head, err := io.ReadAll(io.LimitReader(resp.Body, healthBytes))
	if err != nil {
		return err
	}
	if head = bytes.TrimSpace(head); len(head) == 0 || head[0] == '<' {
		return errors.New("index.yaml is empty or a web page")
	}
	return nil
}

func errUnsupported() error {
	return errors.New(nil).WithCode(errors.MethodNotAllowedCode).
		WithMessagef("a %s registry can only be the upstream of a proxy project", model.RegistryTypeHelmRepository)
}

// FetchArtifacts ...
func (a *adapter) FetchArtifacts([]*model.Filter) ([]*model.Resource, error) {
	return nil, errUnsupported()
}

// PrepareForPush ...
func (a *adapter) PrepareForPush([]*model.Resource) error { return errUnsupported() }

// PushManifest ...
func (a *adapter) PushManifest(_, _, _ string, _ []byte) (string, error) { return "", errUnsupported() }

// DeleteManifest ...
func (a *adapter) DeleteManifest(_, _ string) error { return errUnsupported() }

// PushBlob ...
func (a *adapter) PushBlob(_, _ string, _ int64, _ io.Reader) error { return errUnsupported() }

// PushBlobChunk ...
func (a *adapter) PushBlobChunk(_, _ string, _ int64, _ io.Reader, _, _ int64, _ string) (string, int64, error) {
	return "", -1, errUnsupported()
}

// PullBlobChunk ...
func (a *adapter) PullBlobChunk(_, _ string, _, _, _ int64) (int64, io.ReadCloser, error) {
	return 0, nil, errUnsupported()
}

// MountBlob ...
func (a *adapter) MountBlob(_, _, _ string) error { return errUnsupported() }

// CanBeMount ...
func (a *adapter) CanBeMount(string) (bool, string, error) { return false, "", nil }

// DeleteTag ...
func (a *adapter) DeleteTag(_, _ string) error { return errUnsupported() }

// ListReferrers answers that there are none: a chart repository has no signatures but .prov files.
func (a *adapter) ListReferrers(_, _, _ string) (*v1.Index, map[string][]string, error) {
	return &v1.Index{
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: v1.MediaTypeImageIndex,
		Manifests: []v1.Descriptor{},
	}, map[string][]string{}, nil
}
