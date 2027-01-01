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
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	commonhttp "github.com/goharbor/harbor/src/common/http"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

// Limits for repositories a client names, which anybody who may pull can choose.
const (
	anyIndexBytes  = 50 << 20
	anyIndexReads  = 4
	anyIndexesKept = 20
	anyChartReads  = 8
)

// source is one chart repository.
type source struct {
	client *client
	key    indexKey
}

func (s *source) index() (index, error) { return indexes.get(s.key, s.client) }

func newSource(registry *model.Registry, repositoryURL string) (*source, error) {
	r := *registry
	r.URL = repositoryURL
	client, err := newClient(&r)
	if err != nil {
		return nil, err
	}
	return &source{client: client, key: keyOf(&r)}, nil
}

// hostPattern is a DNS name with a dot. The last label starts with a letter, so an IP address is none.
var hostPattern = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

// newPublicSource returns the source for a repository that is not in the list, or nil if name holds no host.
func newPublicSource(name string) *source {
	host, repoPath, _ := strings.Cut(name, "/")
	if !hostPattern.MatchString(host) {
		return nil
	}
	base := &url.URL{Scheme: "https", Host: host}
	if repoPath != "" {
		base.Path = "/" + repoPath
	}
	transport := httpsOnly{next: publicTransport()}
	return &source{
		client: &client{
			base: base, transport: transport, http: &http.Client{Transport: transport, CheckRedirect: checkRedirect}, public: true,
		},
		key: indexKey{url: base.String(), public: true},
	}
}

var (
	publicTransport  = commonhttp.PublicTransport // a variable for tests
	publicIndexReads = make(chan struct{}, anyIndexReads)
	publicReads      = make(chan struct{}, anyChartReads)
)

// httpsOnly refuses anything but https on its port, redirects included.
type httpsOnly struct{ next http.RoundTripper }

func (t httpsOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := checkHTTPS(req.URL); err != nil {
		return nil, err
	}
	return t.next.RoundTrip(req)
}

func checkHTTPS(u *url.URL) error {
	if u.Scheme != "https" || u.Port() != "" && u.Port() != "443" {
		return fmt.Errorf("%s is refused: only https on port 443 is allowed for a repository that is not in the list", withoutQuery(u))
	}
	return nil
}

// found is a chart in one source.
type found struct {
	*source
	index index
	chart string
}

// locate finds the chart repository that answers for a name.
//
// The long name is host and path of a repository, then the chart. The short
// name is the chart alone; the first repository of the list that has it owns
// it, for all its tags and versions. If one before it cannot be read, nobody
// knows whether it has the chart, and a later one must not answer in its place.
func (a *adapter) locate(name string) (*found, error) {
	src, chart := a.byLongName(name)
	if src == nil && strings.Contains(name, "/") {
		return nil, (&refusal{gone: true, error: fmt.Errorf("the chart repository of %s is not in the list of this endpoint", name)}).coded()
	}
	if src != nil {
		idx, err := src.index()
		if src.client.public && (refused(err) || errors.Is(err, errWebPage)) {
			return nil, (&refusal{gone: true, error: fmt.Errorf("there is no chart repository at %s: %w", src.client.base, err)}).coded()
		}
		if err != nil {
			return nil, err
		}
		return &found{source: src, index: idx, chart: chart}, nil
	}
	for _, src := range a.sources {
		idx, err := src.index()
		if liberrors.IsRateLimitError(err) {
			return nil, err
		}
		if err != nil {
			return nil, fmt.Errorf("chart repository %s cannot be read, so nobody knows whether it has chart %s: %w", withoutQuery(src.client.base), name, err)
		}
		if _, ok := idx[name]; ok {
			return &found{source: src, index: idx, chart: name}, nil
		}
		// a chart of a later repository must not take its place because of its spelling
		for chart := range idx {
			if strings.EqualFold(chart, name) {
				return nil, (&refusal{gone: true, error: fmt.Errorf("chart repository %s spells chart %s with capital letters, which no OCI client can ask for", src.client.origin(), chart)}).coded()
			}
		}
	}
	return nil, notFound("no chart repository of this endpoint has chart %s", name)
}

// byLongName returns the source with the longest matching name, so that one below the path of another is found.
func (a *adapter) byLongName(name string) (src *source, chart string) {
	longest := 0
	for _, s := range a.sources {
		origin := s.client.origin()
		if rest, ok := strings.CutPrefix(name, origin+"/"); ok && len(origin) > longest && !strings.Contains(rest, "/") {
			longest, src, chart = len(origin), s, rest
		}
	}
	if i := strings.LastIndex(name, "/"); src == nil && a.registry.AnyPublicRepository && i > 0 {
		if s := newPublicSource(name[:i]); s != nil {
			return s, name[i+1:]
		}
	}
	return src, chart
}

func (a *adapter) sourceOf(rec *record) (*source, error) {
	if src := a.byOrigin(rec.Origin); src != nil {
		return src, nil
	}
	return nil, notFound("chart repository %s is not in the list of this endpoint", rec.Origin)
}

// byOrigin returns the source an artifact came from, or nil if the endpoint does not serve it any more.
func (a *adapter) byOrigin(origin string) *source {
	src, _ := a.byLongName(origin + "/x")
	if src == nil || src.client.origin() != origin {
		return nil
	}
	return src
}

// acquire waits for one of the slots shared by all repositories that clients name.
func acquire(ctx context.Context, slots chan struct{}) (release func(), err error) {
	select {
	case slots <- struct{}{}:
		return func() { <-slots }, nil
	case <-ctx.Done():
		return nil, errBusy
	}
}
