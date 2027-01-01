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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"
	"github.com/opencontainers/go-digest"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"

	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/spool"
)

const (
	ociScheme        = "oci://"
	maxManifestBytes = 4 << 20
	maxLayers        = 10
)

// limitedReader fails past its limit instead of reporting a short input.
type limitedReader struct {
	r    io.Reader
	left int64
	what string
}

func (l *limitedReader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if l.left -= int64(n); l.left < 0 {
		return 0, fmt.Errorf("%w: %s is too long", spool.ErrTooLarge, l.what)
	}
	return n, err
}

// ociTransport is for registries an index names: no login of the endpoint, and
// nothing but blobs may be large.
type ociTransport struct{ next http.RoundTripper }

func (t ociTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		resp.Body.Close()
		return nil, liberrors.New(&statusError{url: withoutQuery(req.URL), status: resp.StatusCode}).
			WithCode(liberrors.RateLimitCode).WithRetryAfter(resp.Header.Get("Retry-After"))
	}
	if !strings.Contains(req.URL.Path, "/blobs/") {
		resp.Body = struct {
			io.Reader
			io.Closer
		}{&limitedReader{r: resp.Body, left: maxManifestBytes, what: "an answer of " + req.URL.Host}, resp.Body}
	}
	return resp, nil
}

func (s *source) ociOptions(ctx context.Context) []remote.Option {
	return []remote.Option{remote.WithContext(ctx), remote.WithTransport(ociTransport{next: s.client.transport})}
}

// ociError keeps a rate limit and tells an answer of the registry from a failure that may pass.
func ociError(err error) error {
	var limited *liberrors.Error
	if errors.As(err, &limited) {
		return limited
	}
	var answer *transport.Error
	if errors.As(err, &answer) {
		status := &statusError{status: answer.StatusCode}
		if answer.Request != nil {
			status.url = withoutQuery(answer.Request.URL)
		}
		if refused(status) {
			return &refusal{error: status, gone: status.missing()}
		}
	}
	return hideQuery(err)
}

// buildFromOCI takes over the manifest of a chart that the index only points to,
// unchanged, so that its digest is the one of its registry.
func (s *source) buildFromOCI(ctx context.Context, chart string, rel *release, raw string) (*ociArtifact, error) {
	address := strings.TrimPrefix(raw, ociScheme)
	// a name without a dot or port would be read as one of Docker Hub, but Helm takes it for a host
	if host, _, _ := strings.Cut(address, "/"); !strings.ContainsAny(host, ".:") {
		return nil, &refusal{error: fmt.Errorf("index.yaml has the address %.200q, whose host has neither a dot nor a port", raw)}
	}
	if last := address[strings.LastIndex(address, "/")+1:]; !strings.ContainsAny(last, ":@") {
		address += ":" + tagOf(rel.Version)
	}
	ref, err := name.ParseReference(address)
	if err != nil {
		return nil, &refusal{error: fmt.Errorf("index.yaml has the address %.200q: %w", raw, err)}
	}
	options := s.ociOptions(ctx)
	desc, err := remote.Get(ref, options...)
	if err != nil {
		return nil, ociError(err)
	}
	repo := ociScheme + ref.Context().Name()
	art := &ociArtifact{Manifest: desc.Manifest}
	var m v1.Manifest
	if err := json.Unmarshal(desc.Manifest, &m); err != nil {
		return nil, &refusal{error: fmt.Errorf("%s has no valid manifest: %w", raw, err)}
	}
	if string(desc.MediaType) != v1.MediaTypeImageManifest || m.Config.MediaType != configMediaType ||
		len(m.Layers) == 0 || len(m.Layers) > maxLayers || m.Config.Size > maxPieceBytes {
		return nil, &refusal{error: fmt.Errorf("%s is no Helm chart", raw)}
	}
	if len(rel.Digests) > 0 && !slices.ContainsFunc(m.Layers, func(l v1.Descriptor) bool { return slices.Contains(rel.Digests, l.Digest.Encoded()) }) {
		return nil, &refusal{error: fmt.Errorf("%s has no layer with the sha256 of index.yaml, %s", raw, shorten(rel.Digests))}
	}
	dgst := digest.Digest(desc.Digest.String())
	art.record = record{URL: repo + "@" + dgst.String(), Digest: dgst, Size: int64(len(desc.Manifest)), Config: m.Config.Digest}
	for _, l := range m.Layers {
		limit := int64(maxChartBytes)
		if l.MediaType == provMediaType {
			limit = maxPieceBytes
		}
		if l.Size < 0 || l.Size > limit {
			return nil, &refusal{error: fmt.Errorf("%s has a layer of %d bytes, the limit is %d: %w", raw, l.Size, limit, spool.ErrTooLarge)}
		}
		art.Layers = append(art.Layers, layer{URL: repo, Digest: l.Digest, Size: l.Size})
	}
	config, err := s.openOCI(ctx, layer{URL: repo, Digest: m.Config.Digest, Size: m.Config.Size})
	if err != nil {
		return nil, err
	}
	defer config.Close()
	art.ConfigRaw, err = spool.ReadLimited(config, maxPieceBytes)
	if err != nil {
		return nil, err
	}
	var meta struct{ Name, Version string }
	if err := json.Unmarshal(art.ConfigRaw, &meta); err != nil {
		return nil, &refusal{error: fmt.Errorf("%s has no valid config: %w", raw, err)}
	}
	if err := checkName(raw, rel, chart, meta.Name, meta.Version); err != nil {
		return nil, err
	}
	return art, nil
}

// openOCI streams a blob, checked as openLayer does.
func (s *source) openOCI(ctx context.Context, l layer) (io.ReadCloser, error) {
	ref, err := name.NewDigest(strings.TrimPrefix(l.URL, ociScheme) + "@" + l.Digest.String())
	if err != nil {
		return nil, err
	}
	blob, err := remote.Layer(ref, s.ociOptions(ctx)...)
	if err != nil {
		return nil, ociError(err)
	}
	body, err := blob.Compressed()
	if err != nil {
		return nil, ociError(err)
	}
	// the registry library checks the digest only at EOF, which a caller that stops at the size never reads
	return &verifiedBody{ReadCloser: body, left: l.Size, verifier: l.Digest.Verifier(), what: "layer " + l.Digest.String()}, nil
}
