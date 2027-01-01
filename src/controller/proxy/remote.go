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

package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/docker/distribution"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg"
	"github.com/goharbor/harbor/src/pkg/reg/adapter"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

// RemoteInterface defines operations related to remote repository under proxy
type RemoteInterface interface {
	// BlobReader create a reader for remote blob
	BlobReader(repo, dig string) (int64, io.ReadCloser, error)
	// BlobRangeReader create a reader for the part of the remote blob named by the Range header value byteRange,
	// contentRange is empty when the reader returns the whole blob
	BlobRangeReader(repo, dig, byteRange string) (size int64, contentRange string, reader io.ReadCloser, err error)
	// BlobSize gets the size of the remote blob without its content, 0 when the remote does not tell it
	BlobSize(repo, dig string) (int64, error)
	// Manifest get manifest by reference
	Manifest(repo string, ref string) (distribution.Manifest, string, error)
	// ManifestExist checks manifest exist, if exist, returns digest
	ManifestExist(repo string, ref string) (bool, *distribution.Descriptor, error)
	// ListTags returns all tags of the repo
	ListTags(repo string) ([]string, error)
	// ListReferrers returns all referrers
	ListReferrers(repo string, digest string, rawQuery string) (*ocispec.Index, map[string][]string, error)
}

// remoteHelper defines operations related to remote repository under proxy
type remoteHelper struct {
	regID       int64
	registry    adapter.ArtifactRegistry
	registryMgr reg.Manager
	opts        *Options
}

// NewRemoteHelper create a remote interface
func NewRemoteHelper(ctx context.Context, regID int64, opts ...Option) (RemoteInterface, error) {
	r := &remoteHelper{
		regID:       regID,
		registryMgr: reg.Mgr,
		opts:        NewOptions(opts...),
	}
	if err := r.init(ctx); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *remoteHelper) init(ctx context.Context) error {
	if r.registry != nil {
		return nil
	}
	reg, err := r.registryMgr.Get(ctx, r.regID)
	if err != nil {
		return err
	}
	if reg == nil {
		return fmt.Errorf("failed to get registry, registryID: %v", r.regID)
	}
	if reg.Status != model.Healthy {
		return fmt.Errorf("current registry is unhealthy, regID:%v, Name:%v, Status: %v", reg.ID, reg.Name, reg.Status)
	}
	r.registry, err = sharedAdapter(reg)
	return err
}

// adapterSettings is what an adapter is built from, comparable with ==
type adapterSettings struct {
	registry   model.Registry
	credential model.Credential
}

type sharedEntry struct {
	settings adapterSettings
	registry adapter.ArtifactRegistry
}

// shared holds one adapter per upstream registry, so its ping and its tokens serve all requests
var shared = struct {
	sync.Mutex
	m map[int64]sharedEntry
}{m: map[int64]sharedEntry{}}

// sharedAdapter returns the adapter of the registry and builds a new one when the settings have changed
func sharedAdapter(reg *model.Registry) (adapter.ArtifactRegistry, error) {
	settings := adapterSettings{registry: *reg}
	if reg.Credential != nil {
		settings.credential = *reg.Credential
	}
	// not settings: the pointer and what a health check changes
	settings.registry.Credential, settings.registry.Status = nil, ""
	settings.registry.CreationTime, settings.registry.UpdateTime = time.Time{}, time.Time{}

	shared.Lock()
	entry, ok := shared.m[reg.ID]
	shared.Unlock()
	if ok && reflect.DeepEqual(entry.settings, settings) {
		return entry.registry, nil
	}

	// built without the lock, some adapters log in to the upstream here
	factory, err := adapter.GetFactory(reg.Type)
	if err != nil {
		return nil, err
	}
	adp, err := factory.Create(reg)
	if err != nil {
		return nil, err
	}
	registry := adp.(adapter.ArtifactRegistry)
	shared.Lock()
	defer shared.Unlock()
	shared.m[reg.ID] = sharedEntry{settings: settings, registry: registry}
	return registry, nil
}

// dropAfter drops the shared adapter after an upstream error, so the next request finds out again how
// to authenticate. Not found, rate limit and a range outside the blob say nothing about that.
func (r *remoteHelper) dropAfter(err error) {
	if err == nil || errors.IsErr(err, errors.NotFoundCode) || errors.IsErr(err, errors.RateLimitCode) ||
		errors.IsErr(err, errors.RangeNotSatisfiableCode) {
		return
	}
	shared.Lock()
	defer shared.Unlock()
	if shared.m[r.regID].registry == r.registry {
		delete(shared.m, r.regID)
	}
}

func (r *remoteHelper) BlobReader(repo, dig string) (int64, io.ReadCloser, error) {
	sz, bReader, err := r.registry.PullBlob(repo, dig)
	if err != nil {
		r.dropAfter(err)
		return 0, nil, err
	}
	if r.opts != nil && r.opts.Speed > 0 {
		bReader = lib.NewReader(bReader, r.opts.Speed)
	}
	return sz, bReader, err
}

func (r *remoteHelper) BlobRangeReader(repo, dig, byteRange string) (int64, string, io.ReadCloser, error) {
	// not every adapter talks to a registry that can serve a range
	puller, ok := r.registry.(interface {
		PullBlobRange(repository, digest, byteRange string) (int64, string, io.ReadCloser, error)
	})
	if byteRange == "" || !ok {
		sz, bReader, err := r.BlobReader(repo, dig)
		return sz, "", bReader, err
	}
	sz, contentRange, bReader, err := puller.PullBlobRange(repo, dig, byteRange)
	if err != nil {
		r.dropAfter(err)
		return 0, "", nil, err
	}
	if r.opts != nil && r.opts.Speed > 0 {
		bReader = lib.NewReader(bReader, r.opts.Speed)
	}
	return sz, contentRange, bReader, nil
}

func (r *remoteHelper) BlobSize(repo, dig string) (int64, error) {
	// not every adapter talks to a registry that answers HEAD
	if registry, ok := r.registry.(interface {
		BlobSize(repository, digest string) (int64, error)
	}); ok {
		size, err := registry.BlobSize(repo, dig)
		if size > 0 || (err != nil && !headRefused(err)) {
			r.dropAfter(err)
			return size, err
		}
	}
	size, reader, err := r.BlobReader(repo, dig)
	if err != nil {
		return 0, err
	}
	_ = reader.Close() // only the headers are of use
	return size, nil
}

// headRefused reports whether the error of a HEAD is about the method and says nothing about the blob
func headRefused(err error) bool {
	var answer *errors.Error
	if !errors.As(err, &answer) {
		return false
	}
	switch answer.UpstreamStatus {
	case http.StatusMethodNotAllowed, http.StatusNotImplemented:
		return true
	case http.StatusForbidden:
		return answer.UpstreamRedirected // a storage link can be signed for GET only
	}
	return false
}

func (r *remoteHelper) Manifest(repo string, ref string) (distribution.Manifest, string, error) {
	man, dig, err := r.registry.PullManifest(repo, ref)
	r.dropAfter(err)
	return man, dig, err
}

func (r *remoteHelper) ManifestExist(repo string, ref string) (bool, *distribution.Descriptor, error) {
	exist, desc, err := r.registry.ManifestExist(repo, ref)
	r.dropAfter(err)
	return exist, desc, err
}

func (r *remoteHelper) ListTags(repo string) ([]string, error) {
	tags, err := r.registry.ListTags(repo)
	r.dropAfter(err)
	return tags, err
}

func (r *remoteHelper) ListReferrers(repo string, digest string, rawQuery string) (*ocispec.Index, map[string][]string, error) {
	index, header, err := r.registry.ListReferrers(repo, digest, rawQuery)
	r.dropAfter(err)
	return index, header, err
}

// NewLazyRemoteHelper builds the remote on its first call, so a pull served from the cache makes no
// upstream request (the Docker Hub adapter logs in when it is created)
func NewLazyRemoteHelper(ctx context.Context, regID int64, opts ...Option) RemoteInterface {
	return &lazyRemote{build: func() (RemoteInterface, error) { return NewRemoteHelper(ctx, regID, opts...) }}
}

type lazyRemote struct {
	build  func() (RemoteInterface, error)
	once   sync.Once
	remote RemoteInterface
	err    error
}

func (l *lazyRemote) get() (RemoteInterface, error) {
	l.once.Do(func() {
		l.remote, l.err = l.build()
	})
	return l.remote, l.err
}

func (l *lazyRemote) BlobReader(repo, dig string) (int64, io.ReadCloser, error) {
	r, err := l.get()
	if err != nil {
		return 0, nil, err
	}
	return r.BlobReader(repo, dig)
}

func (l *lazyRemote) BlobRangeReader(repo, dig, byteRange string) (int64, string, io.ReadCloser, error) {
	r, err := l.get()
	if err != nil {
		return 0, "", nil, err
	}
	return r.BlobRangeReader(repo, dig, byteRange)
}

func (l *lazyRemote) BlobSize(repo, dig string) (int64, error) {
	r, err := l.get()
	if err != nil {
		return 0, err
	}
	return r.BlobSize(repo, dig)
}

func (l *lazyRemote) Manifest(repo string, ref string) (distribution.Manifest, string, error) {
	r, err := l.get()
	if err != nil {
		return nil, "", err
	}
	return r.Manifest(repo, ref)
}

func (l *lazyRemote) ManifestExist(repo string, ref string) (bool, *distribution.Descriptor, error) {
	r, err := l.get()
	if err != nil {
		return false, nil, err
	}
	return r.ManifestExist(repo, ref)
}

func (l *lazyRemote) ListTags(repo string) ([]string, error) {
	r, err := l.get()
	if err != nil {
		return nil, err
	}
	return r.ListTags(repo)
}

func (l *lazyRemote) ListReferrers(repo string, digest string, rawQuery string) (*ocispec.Index, map[string][]string, error) {
	r, err := l.get()
	if err != nil {
		return nil, nil, err
	}
	return r.ListReferrers(repo, digest, rawQuery)
}
