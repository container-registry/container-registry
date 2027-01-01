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
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/clearsign"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/opencontainers/go-digest"
	"github.com/opencontainers/image-spec/specs-go"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

func signed(t *testing.T, text string) []byte {
	t.Helper()
	key, err := openpgp.NewEntity("demo", "", "demo@example.com", nil)
	require.NoError(t, err)
	var buf bytes.Buffer
	w, err := clearsign.Encode(&buf, key.PrivateKey, nil)
	require.NoError(t, err)
	_, err = w.Write([]byte(text))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return buf.Bytes()
}

func manifestOf(t *testing.T, a *adapter, tag string) (v1.Manifest, string) {
	t.Helper()
	man, dgst, err := a.PullManifest("demo", tag)
	require.NoError(t, err)
	_, raw, err := man.Payload()
	require.NoError(t, err)
	var m v1.Manifest
	require.NoError(t, json.Unmarshal(raw, &m))
	return m, dgst
}

func TestProvenanceThatComesLater(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	a := newTestAdapter(t, r)
	m, _ := manifestOf(t, a, "1.2.3_build.1")
	require.Len(t, m.Layers, 1)
	artifacts = newArtifactCache(maxArtifactMemory)
	r.files["/demo.tgz.prov"] = signed(t, "files:\n  demo.tgz: sha256:"+sum(raw)+"\n")
	m, _ = manifestOf(t, a, "1.2.3_build.1")
	require.Len(t, m.Layers, 2, "the tag must not fail until its record expires")
	assert.Equal(t, r.files["/demo.tgz.prov"], pullBlob(t, a, m.Layers[1]))
}

func TestProvenance(t *testing.T) {
	raw := demoArchive(t)
	good := signed(t, "name: demo\n\n...\nfiles:\n  demo.tgz: sha256:"+sum(raw)+"\n")
	for name, c := range map[string]struct {
		prov []byte
		want int
	}{
		"signs this chart":    {good, 2},
		"signs another chart": {signed(t, "files:\n  demo.tgz: sha256:"+sum(nil)+"\n"), 1},
		"web page":            {[]byte("<html>sha256:" + sum(raw)), 1},
		"too large":           {append(bytes.Clone(good), make([]byte, maxPieceBytes)...), 1},
		"none":                {nil, 1},
	} {
		files := map[string][]byte{"demo.tgz": raw}
		if c.prov != nil {
			files["demo.tgz.prov"] = c.prov
		}
		a := newTestAdapter(t, newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), files))
		m, _ := manifestOf(t, a, "1.2.3_build.1")
		require.Len(t, m.Layers, c.want, name)
		assert.Equal(t, chartMediaType, m.Layers[0].MediaType, name)
		if c.want == 2 {
			assert.Equal(t, provMediaType, m.Layers[1].MediaType)
			assert.Equal(t, c.prov, pullBlob(t, a, m.Layers[1]))
			artifacts = newArtifactCache(maxArtifactMemory)
			assert.Equal(t, c.prov, pullBlob(t, a, m.Layers[1]), "read again")
		}
	}
}

func TestProvenanceFailureFailsThePull(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	r.fail = map[string]int{"/demo.tgz.prov": http.StatusBadGateway}
	a := newTestAdapter(t, r)
	_, _, err := a.PullManifest("demo", "1.2.3_build.1")
	assert.ErrorContains(t, err, "demo.tgz.prov answered 502")
	r.fail = nil
	_, _, err = a.PullManifest("demo", "1.2.3_build.1")
	assert.NoError(t, err)
}

// pushOCI puts a chart into the registry at /v2/ and returns its manifest digest.
func pushOCI(t *testing.T, r *repository, tag, configType, config string, chart []byte, extra ...v1.Descriptor) string {
	t.Helper()
	put := func(method, path, contentType string, body []byte) {
		req, err := http.NewRequest(method, r.URL+path, bytes.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", contentType)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)
	}
	for _, blob := range [][]byte{[]byte(config), chart} {
		put(http.MethodPost, "/v2/charts/demo/blobs/uploads/?digest="+digest.FromBytes(blob).String(), "application/octet-stream", blob)
	}
	manifest, err := json.MarshalIndent(v1.Manifest{ // not the layout this package writes
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: v1.MediaTypeImageManifest,
		Config:    v1.Descriptor{MediaType: configType, Digest: digest.FromString(config), Size: int64(len(config))},
		Layers:    append([]v1.Descriptor{{MediaType: chartMediaType, Digest: digest.FromBytes(chart), Size: int64(len(chart))}}, extra...),
	}, "", "  ")
	require.NoError(t, err)
	put(http.MethodPut, "/v2/charts/demo/manifests/"+tag, v1.MediaTypeImageManifest, manifest)
	return digest.FromBytes(manifest).String()
}

func TestOCIEntries(t *testing.T) {
	const demo = `{"name":"demo","version":"1.2.3+build.1"}`
	raw := demoArchive(t)
	for name, c := range map[string]struct{ digest, suffix, configType, config, want string }{
		"with tag":                    {sum(raw), ":1.2.3_build.1", configMediaType, demo, ""},
		"without tag":                 {sum(raw), "", configMediaType, demo, ""},
		"no digest":                   {"", ":1.2.3_build.1", configMediaType, demo, ""},
		"another digest":              {sum(nil), ":1.2.3_build.1", configMediaType, demo, "no layer with the sha256"},
		"an image":                    {sum(raw), ":1.2.3_build.1", v1.MediaTypeImageConfig, demo, "is no Helm chart"},
		"another chart, no digest":    {"", ":1.2.3_build.1", configMediaType, `{"name":"other","version":"1.2.3+build.1"}`, "holds chart other"},
		"another version, no digest":  {"", ":1.2.3_build.1", configMediaType, `{"name":"demo","version":"1"}`, "holds chart demo 1,"},
		"another chart, right digest": {sum(raw), ":1.2.3_build.1", configMediaType, `{"name":"other"}`, ""},
		"no such version":             {sum(raw), ":9", configMediaType, demo, "its file is gone"},
		"no valid name":               {sum(raw), ":a b", configMediaType, demo, "has the address"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRepository(t, "", nil)
			r.oci = registry.New(registry.Logger(log.New(io.Discard, "", 0)))
			address := "oci://" + strings.TrimPrefix(r.URL, "http://") + "/charts/demo" + c.suffix
			r.files["/index.yaml"] = []byte(indexOf(entry(c.digest, address)))
			want := pushOCI(t, r, "1.2.3_build.1", c.configType, c.config, raw)
			a := newTestAdapter(t, r)
			if c.want != "" {
				_, _, err := a.PullManifest("demo", "1.2.3_build.1")
				assert.ErrorContains(t, err, c.want)
				return
			}
			m, dgst := manifestOf(t, a, "1.2.3_build.1")
			assert.Equal(t, want, dgst, "the digest is the one of the registry")
			assert.Equal(t, c.config, string(pullBlob(t, a, m.Config)))
			assert.Equal(t, raw, pullBlob(t, a, m.Layers[0]))
			artifacts = newArtifactCache(maxArtifactMemory)
			delete(r.files, "/index.yaml")
			assert.Equal(t, c.config, string(pullBlob(t, a, m.Config)), "found again by its record")
		})
	}
}

// The manifest names the size of each layer: it is checked before anything is read.
func TestOCILayerSizeIsLimited(t *testing.T) {
	raw := demoArchive(t)
	for name, c := range map[string]v1.Descriptor{
		"chart of 101 MB": {MediaType: chartMediaType, Size: 101 << 20},
		"prov of 2 MB":    {MediaType: provMediaType, Size: 2 << 20},
		"negative":        {MediaType: chartMediaType, Size: -1},
	} {
		t.Run(name, func(t *testing.T) {
			c.Digest = digest.FromBytes(raw)
			r := newRepository(t, "", nil)
			r.oci = registry.New(registry.Logger(log.New(io.Discard, "", 0)))
			r.files["/index.yaml"] = []byte(indexOf(entry(sum(raw), "oci://"+strings.TrimPrefix(r.URL, "http://")+"/charts/demo:1.2.3_build.1")))
			pushOCI(t, r, "1.2.3_build.1", configMediaType, `{"name":"demo","version":"1.2.3+build.1"}`, raw, c)
			_, _, err := newTestAdapter(t, r).PullManifest("demo", "1.2.3_build.1")
			assert.ErrorContains(t, err, "the limit is")
		})
	}
}

func TestOCIRegistryIsGuarded(t *testing.T) {
	raw := demoArchive(t)
	other := newRepository(t, "", nil)
	other.oci = registry.New(registry.Logger(log.New(io.Discard, "", 0)))
	pushOCI(t, other, "1", configMediaType, `{"name":"demo"}`, raw)
	r := newRepository(t, indexOf(entry(sum(raw), "oci://"+strings.TrimPrefix(other.URL, "http://")+"/charts/demo:1")), nil)
	_, _, err := newTestAdapter(t, r).PullManifest("demo", "1.2.3_build.1")
	assert.ErrorContains(t, err, "are blocked", "a private registry that is not the endpoint")
}

func TestOCIHostNeedsADot(t *testing.T) {
	a := newTestAdapter(t, newRepository(t, indexOf(entry("", "oci://harbor/demo:1")), nil))
	_, _, err := a.PullManifest("demo", "1.2.3_build.1")
	assert.ErrorContains(t, err, "neither a dot nor a port", "not a repository of Docker Hub")
}

// Whoever writes the index chooses the registry, so it never gets the login, not even on the host of the endpoint.
func TestOCIRegistryGetsNoLogin(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, "", nil)
	inner, asked, withLogin := registry.New(registry.Logger(log.New(io.Discard, "", 0))), 0, 0
	r.oci = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		asked++
		if req.Header.Get("Authorization") != "" {
			withLogin++
		}
		inner.ServeHTTP(w, req)
	})
	r.files["/index.yaml"] = []byte(indexOf(entry(sum(raw), "oci://"+strings.TrimPrefix(r.URL, "http://")+"/charts/demo:1")))
	pushOCI(t, r, "1", configMediaType, `{"name":"demo"}`, raw)
	a := newTestAdapter(t, r)
	a, err := newAdapter(&model.Registry{ID: 7, URL: r.URL, Credential: &model.Credential{AccessKey: "demo", AccessSecret: "x"}}, a.records.cache)
	require.NoError(t, err)
	asked = 0
	m, _ := manifestOf(t, a, "1.2.3_build.1")
	pullBlob(t, a, m.Layers[0])
	assert.Positive(t, asked)
	assert.Zero(t, withLogin)
}

func TestOCIRateLimitAndLongAnswer(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, "", nil)
	r.files["/index.yaml"] = []byte(indexOf(entry(sum(raw), "oci://"+strings.TrimPrefix(r.URL, "http://")+"/charts/demo:1")))
	limited := true
	r.oci = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case !strings.Contains(req.URL.Path, "/manifests/"):
		case limited:
			w.Header().Set("Retry-After", "9")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			w.Header().Set("Content-Type", v1.MediaTypeImageManifest)
			_, _ = w.Write(make([]byte, maxManifestBytes+1))
		}
	})
	a := newTestAdapter(t, r)
	_, _, err := a.PullManifest("demo", "1.2.3_build.1")
	assert.True(t, errors.IsRateLimitError(err))
	assert.Equal(t, "9", errors.RetryAfter(err))
	limited = false
	_, _, err = a.PullManifest("demo", "1.2.3_build.1")
	assert.ErrorContains(t, err, "too long")
}

// A caller that stops at the size never reads an EOF, which is where the registry library checks the digest.
func TestOCILayerIsCheckedAtItsSize(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, "", nil)
	inner, corrupt := registry.New(registry.Logger(log.New(io.Discard, "", 0))), false
	r.oci = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if corrupt && strings.HasSuffix(req.URL.Path, "/blobs/"+digest.FromBytes(raw).String()) {
			bad := bytes.Clone(raw)
			bad[len(bad)-1] ^= 1
			_, _ = w.Write(bad)
			return
		}
		inner.ServeHTTP(w, req)
	})
	r.files["/index.yaml"] = []byte(indexOf(entry(sum(raw), "oci://"+strings.TrimPrefix(r.URL, "http://")+"/charts/demo:1.2.3_build.1")))
	pushOCI(t, r, "1.2.3_build.1", configMediaType, `{"name":"demo","version":"1.2.3+build.1"}`, raw)
	a := newTestAdapter(t, r)
	m, _ := manifestOf(t, a, "1.2.3_build.1")
	size, body, err := a.PullBlob("demo", m.Layers[0].Digest.String())
	require.NoError(t, err)
	defer body.Close()
	var got bytes.Buffer
	assert.NoError(t, copyN(&got, body, size))
	assert.Equal(t, raw, got.Bytes())

	corrupt = true
	size, body, err = a.PullBlob("demo", m.Layers[0].Digest.String())
	require.NoError(t, err)
	defer body.Close()
	got.Reset()
	assert.ErrorContains(t, copyN(&got, body, size), "checksum")
	assert.Less(t, got.Len(), len(raw), "the last piece is not handed on")
}

func copyN(w io.Writer, r io.Reader, n int64) error {
	_, err := io.CopyN(w, r, n)
	return err
}
