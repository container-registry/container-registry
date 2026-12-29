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
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/docker/distribution"
	_ "github.com/docker/distribution/manifest/ocischema" // registers the OCI manifest unmarshaller
	"github.com/opencontainers/go-digest"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"golang.org/x/sync/singleflight"

	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/spool"
)

const (
	maxChartBytes = 100 << 20
	chartTimeout  = 5 * time.Minute
	// maxTries bounds the addresses read for one version.
	maxTries = 5
)

// ManifestExist ...
func (a *adapter) ManifestExist(repository, reference string) (bool, *distribution.Descriptor, error) {
	rec, err := a.resolve(context.Background(), repository, reference)
	var no *refusal
	// a version whose file is gone goes on as an error: its text reaches the client, and a stored copy is still served
	if liberrors.IsNotFoundErr(err) && !errors.As(err, &no) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return true, &distribution.Descriptor{MediaType: v1.MediaTypeImageManifest, Digest: rec.Digest, Size: rec.Size}, nil
}

// PullManifest accepts a tag or a manifest digest.
func (a *adapter) PullManifest(repository, reference string, _ ...string) (distribution.Manifest, string, error) {
	ctx := context.Background()
	rec, err := a.resolve(ctx, repository, reference)
	if err != nil {
		return nil, "", err
	}
	art, err := a.complete(ctx, repository, rec)
	if liberrors.IsNotFoundErr(err) || liberrors.IsErr(err, liberrors.PreconditionCode) {
		// upstream moved or changed the file since it was recorded, so the index decides again
		if err := a.records.forget(ctx, repository, rec.Digest); err != nil {
			return nil, "", err
		}
		if rec, err = a.resolve(ctx, repository, reference); err == nil {
			art, err = a.complete(ctx, repository, rec)
		}
	}
	if err != nil {
		return nil, "", err
	}
	manifest, _, err := distribution.UnmarshalManifest(v1.MediaTypeImageManifest, art.Manifest)
	if err != nil {
		return nil, "", err
	}
	return manifest, art.Digest.String(), nil
}

// BlobExist ...
func (a *adapter) BlobExist(repository, dgst string) (bool, error) {
	_, err := a.recordOf(context.Background(), repository, digest.Digest(dgst))
	if liberrors.IsNotFoundErr(err) {
		return false, nil
	}
	return err == nil, err
}

// PullBlob ...
func (a *adapter) PullBlob(repository, dgst string) (int64, io.ReadCloser, error) {
	ctx, d := context.Background(), digest.Digest(dgst)
	rec, err := a.recordOf(ctx, repository, d)
	if err != nil {
		return 0, nil, err
	}
	isProvenance := false
	for _, l := range rec.Layers {
		switch {
		case l.Digest != d:
		case l.URL == "":
			isProvenance = true
		default:
			src, err := a.sourceOf(rec)
			if err != nil {
				return 0, nil, err
			}
			body, err := src.openLayer(ctx, l)
			return l.Size, body, err
		}
	}
	if rec.Config != d && !isProvenance {
		return 0, nil, notFound("%s is not a blob of %s", d, repository)
	}
	art, err := a.complete(ctx, repository, rec)
	if err != nil {
		return 0, nil, err
	}
	raw := art.ConfigRaw
	if isProvenance {
		raw = art.Provenance
	}
	return int64(len(raw)), io.NopCloser(bytes.NewReader(raw)), nil
}

// ListTags ...
func (a *adapter) ListTags(repository string) ([]string, error) {
	f, err := a.locate(repository)
	if err != nil {
		return nil, err
	}
	if len(f.index[f.chart]) == 0 {
		return nil, notFound("chart repository %s has no chart %s", f.client.origin(), f.chart)
	}
	return f.index.tags(f.chart), nil
}

func notFound(format string, args ...any) error {
	return liberrors.NotFoundError(fmt.Errorf(format, args...))
}

func (a *adapter) resolve(ctx context.Context, repository, reference string) (*record, error) {
	if d, err := digest.Parse(reference); err == nil {
		rec, err := a.recordOf(ctx, repository, d)
		if err == nil && rec.Digest != d {
			return nil, notFound("%s is not a manifest of %s", d, repository)
		}
		return rec, err
	}
	f, err := a.locate(repository)
	if err != nil {
		return nil, err
	}
	rel := f.index.find(f.chart, reference)
	if rel == nil {
		return nil, notFound("chart repository %s has no version %s of chart %s", f.client.origin(), reference, f.chart)
	}
	return a.record(ctx, repository, f, rel)
}

// recordOf returns the record of the artifact a digest belongs to. If its record is gone, a
// chart is still found by the digest in the index; anything else is recorded
// again by the next request for its tag.
func (a *adapter) recordOf(ctx context.Context, repository string, d digest.Digest) (*record, error) {
	if err := d.Validate(); err != nil {
		return nil, liberrors.BadRequestError(err)
	}
	rec, err := a.records.ofDigest(ctx, repository, d)
	if err != nil {
		return nil, err
	}
	if rec != nil && a.byOrigin(rec.Origin) != nil {
		return rec, nil
	}
	f, err := a.locate(repository)
	if err != nil {
		return nil, err
	}
	for _, rel := range f.index[f.chart] {
		if !slices.Contains(rel.Digests, d.Encoded()) {
			continue
		}
		rec, err := a.record(ctx, repository, f, rel)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(rec.Layers, func(l layer) bool { return l.Digest == d }) {
			return rec, nil
		}
	}
	return nil, notFound("digest %s of chart %s is not known", d, repository)
}

var builds singleflight.Group

// record returns the record of a version and builds its artifact if there is none.
func (a *adapter) record(ctx context.Context, repository string, f *found, rel *release) (*record, error) {
	origin := f.client.origin()
	rec, err := a.records.ofRelease(ctx, repository, origin, rel)
	if rec != nil || err != nil {
		return rec, err
	}
	v, err, _ := builds.Do(a.records.key("release", repository, fingerprint(origin, rel)), func() (any, error) {
		rec, err := a.records.ofRelease(ctx, repository, origin, rel)
		if rec != nil || err != nil {
			return rec, err
		}
		art, err := f.build(ctx, f.chart, rel)
		var no *refusal
		switch {
		case errors.As(err, &no):
			if err := a.records.saveRefusal(ctx, repository, origin, rel, no); err != nil {
				log.Warningf("failed to remember that %v: %v", no, err)
			}
			log.Warningf("chart repository %s: %v", origin, no)
			return nil, no.coded()
		case err != nil:
			return nil, err
		}
		// without its record the blobs of this manifest could not be served
		artifacts.put(a.records.key("artifact", repository, art.Digest.String()), art)
		ttl := releaseTTL
		if f.client.public {
			ttl = publicTTL
		}
		return &art.record, a.records.save(ctx, repository, origin, rel, &art.record, ttl)
	})
	if err != nil {
		return nil, err
	}
	return v.(*record), nil
}

// complete returns an artifact with its bytes, built again if this process does not have it.
func (a *adapter) complete(ctx context.Context, repository string, rec *record) (*ociArtifact, error) {
	key := a.records.key("artifact", repository, rec.Digest.String())
	if art := artifacts.get(key); art != nil {
		return art, nil
	}
	v, err, _ := builds.Do(key, func() (any, error) {
		if art := artifacts.get(key); art != nil {
			return art, nil
		}
		src, err := a.sourceOf(rec)
		if err != nil {
			return nil, err
		}
		art, err := src.build(ctx, rec.Chart, rec.release())
		var no *refusal
		if errors.As(err, &no) {
			return nil, no.coded()
		}
		if err != nil {
			return nil, err
		}
		if art.Digest != rec.Digest {
			return nil, notFound("chart %s %s changed upstream, %s is gone", rec.Chart, rec.Version, rec.Digest)
		}
		artifacts.put(key, art)
		return art, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*ociArtifact), nil
}

// refusal is a reason that stays until upstream changes, unlike a failed request.
type refusal struct {
	error
	gone bool // upstream lists the version but has no file
}

func (r *refusal) Unwrap() error { return r.error }

func (r *refusal) coded() error {
	if r.gone {
		return liberrors.NotFoundError(r)
	}
	return liberrors.PreconditionFailedError(r)
}

// build reads the chart from the first address that serves what the index
// promises. An index may list a version several times with wrong digests among them.
func (s *source) build(ctx context.Context, chart string, rel *release) (*ociArtifact, error) {
	ctx, cancel := context.WithTimeout(ctx, chartTimeout)
	defer cancel()
	if s.client.public {
		release, err := acquire(ctx, publicReads)
		if err != nil {
			return nil, err
		}
		defer release()
	}
	var reasons []string
	gone := true
	for i, raw := range rel.URLs {
		if i == maxTries {
			gone = false
			reasons = append(reasons, fmt.Sprintf("%d more addresses not tried", len(rel.URLs)-i))
			break
		}
		art, err := s.buildFrom(ctx, chart, rel, raw)
		var no *refusal
		if err != nil && !errors.As(err, &no) {
			return nil, err
		}
		if err == nil {
			art.Origin, art.Chart, art.Version = s.client.origin(), chart, rel.Version
			return art, nil
		}
		gone = gone && no.gone
		reasons = append(reasons, err.Error())
	}
	what := "is refused"
	if gone {
		what = "is listed, but its file is gone"
	}
	return nil, &refusal{error: fmt.Errorf("chart %s %s %s: %s", chart, rel.Version, what, strings.Join(reasons, "; ")), gone: gone}
}

func (s *source) buildFrom(ctx context.Context, chart string, rel *release, raw string) (*ociArtifact, error) {
	if strings.HasPrefix(raw, ociScheme) {
		return s.buildFromOCI(ctx, chart, rel, raw)
	}
	target, err := s.client.resolve(raw)
	if err != nil {
		return nil, &refusal{error: err}
	}
	resp, err := s.client.get(ctx, target, asStored)
	if refused(err) {
		var status *statusError
		return nil, &refusal{error: err, gone: errors.As(err, &status) && status.missing()}
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	content, err := spool.FromReader(resp.Body, maxChartBytes)
	if errors.Is(err, spool.ErrTooLarge) {
		return nil, &refusal{error: err}
	}
	if err != nil {
		return nil, err
	}
	defer content.Close()
	if len(rel.Digests) > 0 && !slices.Contains(rel.Digests, content.Digest().Encoded()) {
		return nil, &refusal{error: fmt.Errorf("%s has sha256 %s, but index.yaml says %s", withoutQuery(target), content.Digest().Encoded(), shorten(rel.Digests))}
	}
	r, err := content.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	meta, err := readMetadata(ctx, r)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, &refusal{error: fmt.Errorf("%s is no valid chart: %w", withoutQuery(target), err)}
	}
	if err := checkName(withoutQuery(target), rel, chart, meta.Name, meta.Version); err != nil {
		return nil, err
	}
	prov, err := s.provenance(ctx, target, content.Digest())
	if err != nil {
		return nil, err
	}
	art, err := buildArtifact(meta, s.client.origin(), layer{URL: target.String(), Digest: content.Digest(), Size: content.Size()}, prov)
	if err != nil {
		return nil, err
	}
	art.URL = target.String()
	return art, nil
}

// checkName is for a version without a digest in the index: nothing else tells whether the file is the right one.
func checkName(from string, rel *release, chart, name, version string) error {
	if len(rel.Digests) > 0 || name == chart && strings.TrimPrefix(version, "v") == strings.TrimPrefix(rel.Version, "v") {
		return nil
	}
	return &refusal{error: fmt.Errorf("%s holds chart %.60s %.60s, and index.yaml has no digest for it", from, name, version)}
}

func shorten(digests []string) string {
	if len(digests) == 1 {
		return fmt.Sprintf("%.64s", digests[0])
	}
	return fmt.Sprintf("%.64s and %d others", digests[0], len(digests)-1)
}

// openLayer streams a chart from upstream. A reader that reaches the end without an error has the right bytes.
func (s *source) openLayer(ctx context.Context, l layer) (io.ReadCloser, error) {
	if strings.HasPrefix(l.URL, ociScheme) {
		return s.openOCI(ctx, l)
	}
	target, err := url.Parse(l.URL)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.get(ctx, target, asStored)
	if err != nil {
		return nil, err
	}
	if resp.ContentLength >= 0 && resp.ContentLength != l.Size {
		resp.Body.Close()
		return nil, fmt.Errorf("%s has %d bytes instead of %d", withoutQuery(target), resp.ContentLength, l.Size)
	}
	return &verifiedBody{ReadCloser: resp.Body, left: l.Size, verifier: l.Digest.Verifier(), url: withoutQuery(target)}, nil
}

type verifiedBody struct {
	io.ReadCloser
	left     int64
	verifier digest.Verifier
	url      string
}

func (b *verifiedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	_, _ = b.verifier.Write(p[:n])
	b.left -= int64(n)
	if b.left < 0 || errors.Is(err, io.EOF) && (b.left != 0 || !b.verifier.Verified()) {
		return 0, fmt.Errorf("the content of %s changed", b.url)
	}
	return n, err
}
