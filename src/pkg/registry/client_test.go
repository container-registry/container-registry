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

package registry

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/docker/distribution/manifest/schema2"
	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/common/utils/test"
	"github.com/goharbor/harbor/src/lib"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

type clientTestSuite struct {
	suite.Suite
	client Client
}

func (c *clientTestSuite) TestPing() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  http.MethodGet,
			Pattern: "/v2/",
			Handler: test.Handler(nil),
		})
	defer server.Close()

	err := NewClient(server.URL, "", "", true).Ping()
	c.Require().Nil(err)
}

func (c *clientTestSuite) TestCatalog() {
	type repositories struct {
		Repositories []string `json:"repositories"`
	}

	isFirstRequest := true

	handler := func(w http.ResponseWriter, r *http.Request) {
		if isFirstRequest {
			isFirstRequest = false

			repos := &repositories{
				Repositories: []string{"library/alpine"},
			}
			link := lib.Link{
				URL: `/v2/_catalog?last=library/alpine`,
				Rel: "next",
			}
			w.Header().Set(http.CanonicalHeaderKey("link"), link.String())
			encoder := json.NewEncoder(w)
			err := encoder.Encode(repos)
			c.Require().Nil(err)
			return
		}

		if r.URL.String() != "/v2/_catalog?last=library/alpine" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		repos := &repositories{
			Repositories: []string{"library/hello-world"},
		}
		encoder := json.NewEncoder(w)
		err := encoder.Encode(repos)
		c.Require().Nil(err)
		return
	}

	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "GET",
			Pattern: "/v2/_catalog",
			Handler: handler,
		})
	defer server.Close()

	repos, err := NewClient(server.URL, "", "", true).Catalog()
	c.Require().Nil(err)
	c.Len(repos, 2)
	c.EqualValues([]string{"library/alpine", "library/hello-world"}, repos)
}

func (c *clientTestSuite) TestListTags() {
	type tags struct {
		Tags []string `json:"tags"`
	}

	isFirstRequest := true
	handler := func(w http.ResponseWriter, r *http.Request) {
		if isFirstRequest {
			isFirstRequest = false

			tgs := &tags{
				Tags: []string{"1.0"},
			}
			link := lib.Link{
				URL: `/v2/library/hello-world/tags/list?last=1.0`,
				Rel: "next",
			}
			w.Header().Set(http.CanonicalHeaderKey("link"), link.String())
			encoder := json.NewEncoder(w)
			err := encoder.Encode(tgs)
			c.Require().Nil(err)
			return
		}

		if r.URL.String() != "/v2/library/hello-world/tags/list?last=1.0" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		tgs := &tags{
			Tags: []string{"2.0"},
		}
		encoder := json.NewEncoder(w)
		err := encoder.Encode(tgs)
		c.Require().Nil(err)
		return
	}

	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "GET",
			Pattern: "/v2/library/hello-world/tags/list",
			Handler: handler,
		})
	defer server.Close()

	repos, err := NewClient(server.URL, "", "", true).ListTags("library/hello-world")
	c.Require().Nil(err)
	c.Len(repos, 2)
	c.EqualValues([]string{"1.0", "2.0"}, repos)
}

func (c *clientTestSuite) TestManifestExist() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "HEAD",
			Pattern: "/v2/library/alpine/manifests/latest",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusNotFound,
			}),
		},
		&test.RequestHandlerMapping{
			Method:  "HEAD",
			Pattern: "/v2/library/hello-world/manifests/latest",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusOK,
				Headers: map[string]string{
					"Docker-Content-Digest": "digest",
				},
			}),
		},
	)
	defer server.Close()

	client := NewClient(server.URL, "", "", true)
	// doesn't exist
	exist, desc, err := client.ManifestExist("library/alpine", "latest")
	c.Require().Nil(err)
	c.False(exist)

	// exist
	exist, desc, err = client.ManifestExist("library/hello-world", "latest")
	c.Require().Nil(err)
	c.True(exist)
	c.Equal("digest", string(desc.Digest))
}

func (c *clientTestSuite) TestPullManifest() {
	data := `{
   "schemaVersion": 2,
   "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
   "config": {
      "mediaType": "application/vnd.docker.container.image.v1+json",
      "size": 1510,
      "digest": "sha256:fce289e99eb9bca977dae136fbe2a82b6b7d4c372474c9235adc1741675f587e"
   },
   "layers": [
      {
         "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
         "size": 977,
         "digest": "sha256:1b930d010525941c1d56ec53b97bd057a67ae1865eebf042686d2a2d18271ced"
      }
   ]
}`
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "GET",
			Pattern: "/v2/library/hello-world/manifests/latest",
			Handler: test.Handler(&test.Response{
				Headers: map[string]string{
					"Docker-Content-Digest": "digest",
					"Content-Type":          schema2.MediaTypeManifest,
				},
				Body: []byte(data),
			}),
		})
	defer server.Close()

	manifest, digest, err := NewClient(server.URL, "", "", true).PullManifest("library/hello-world", "latest")
	c.Require().Nil(err)
	c.Equal("digest", digest)

	mediaType, payload, err := manifest.Payload()
	c.Require().Nil(err)
	c.Equal(schema2.MediaTypeManifest, mediaType)
	c.Equal(data, string(payload))
}

func (c *clientTestSuite) TestPushManifest() {

	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "PUT",
			Pattern: "/v2/library/hello-world/manifests/latest",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusCreated,
				Headers: map[string]string{
					"Docker-Content-Digest": "digest",
				},
			}),
		})
	defer server.Close()

	digest, err := NewClient(server.URL, "", "", true).PushManifest("library/hello-world", "latest", "", nil)
	c.Require().Nil(err)
	c.Equal("digest", digest)
}

func (c *clientTestSuite) TestDeleteManifest() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "HEAD",
			Pattern: "/v2/library/hello-world/manifests/latest",
			Handler: test.Handler(&test.Response{
				Headers: map[string]string{
					"Docker-Content-Digest": "digest",
				},
			}),
		},
		&test.RequestHandlerMapping{
			Method:  "DELETE",
			Pattern: "/v2/library/hello-world/manifests/digest",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusAccepted,
			}),
		})
	defer server.Close()

	err := NewClient(server.URL, "", "", true).DeleteManifest("library/hello-world", "latest")
	c.Require().Nil(err)
}

func (c *clientTestSuite) TestBlobExist() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "HEAD",
			Pattern: "/v2/library/hello-world/blobs/digest1",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusNotFound,
			}),
		},
		&test.RequestHandlerMapping{
			Method:  "HEAD",
			Pattern: "/v2/library/hello-world/blobs/digest2",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusOK,
			}),
		},
	)
	defer server.Close()

	// doesn't exist
	client := NewClient(server.URL, "", "", true)
	exist, err := client.BlobExist("library/hello-world", "digest1")
	c.Require().Nil(err)
	c.False(exist)

	// exist
	exist, err = client.BlobExist("library/hello-world", "digest2")
	c.Require().Nil(err)
	c.True(exist)
}

func (c *clientTestSuite) TestPullBlob() {
	data := []byte{'a'}
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "GET",
			Pattern: "/v2/library/hello-world/blobs/digest",
			Handler: test.Handler(&test.Response{
				Headers: map[string]string{
					"Content-Length": strconv.Itoa(len(data)),
				},
				Body: data,
			}),
		})
	defer server.Close()

	size, blob, err := NewClient(server.URL, "", "", true).PullBlob("library/hello-world", "digest")
	c.Require().Nil(err)
	c.Equal(int64(len(data)), size)

	b, err := io.ReadAll(blob)
	c.Require().Nil(err)
	c.EqualValues(data, b)
}

// stall blocks a handler until the test ends, or for 10 seconds, so that a broken timeout fails the test instead of hanging it
func stall(stop <-chan struct{}) {
	select {
	case <-stop:
	case <-time.After(10 * time.Second):
	}
}

func (c *clientTestSuite) TestPullBlobSlowBody() {
	const chunks = 10
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(chunks))
		for range chunks {
			_, _ = w.Write([]byte{'a'})
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	}))
	defer server.Close()

	cli := NewClient(server.URL, "", "", true).(*client)
	cli.client.Timeout = 500 * time.Millisecond
	size, blob, err := cli.PullBlob("library/hello-world", "digest")
	c.Require().NoError(err)
	defer blob.Close()
	c.EqualValues(chunks, size)

	b, err := io.ReadAll(blob)
	c.Require().NoError(err)
	c.Len(b, chunks)
}

func (c *clientTestSuite) TestPullBlobRangeSlowAndStalled() {
	stop := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			return // the ping of the authorizer
		}
		w.Header().Set("Content-Length", "10")
		w.Header().Set("Content-Range", "bytes 10-19/20")
		w.WriteHeader(http.StatusPartialContent)
		for range 9 {
			_, _ = w.Write([]byte{'a'})
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
		stall(stop)
	}))
	defer server.Close()
	defer close(stop)

	cli := NewClient(server.URL, "", "", true).(*client)
	cli.client.Timeout = 500 * time.Millisecond
	cli.blobIdleTimeout = time.Second
	size, contentRange, blob, err := cli.PullBlobRange("library/hello-world", "digest", "bytes=10-19")
	c.Require().NoError(err)
	defer blob.Close()
	c.EqualValues(10, size)
	c.Equal("bytes 10-19/20", contentRange)

	b, err := io.ReadAll(blob)
	c.ErrorContains(err, "no data from the registry for 1s")
	c.Len(b, 9)
}

func (c *clientTestSuite) TestPullBlobStalled() {
	stop := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/library/hello-world/blobs/body":
			w.Header().Set("Content-Length", "2")
			_, _ = w.Write([]byte{'a'})
			w.(http.Flusher).Flush()
			stall(stop)
		case "/v2/library/hello-world/blobs/headers":
			stall(stop)
		}
	}))
	defer server.Close()
	defer close(stop)

	cli := NewClient(server.URL, "", "", true).(*client)
	cli.blobIdleTimeout = 100 * time.Millisecond
	_, blob, err := cli.PullBlob("library/hello-world", "body")
	c.Require().NoError(err)
	defer blob.Close()
	b, err := io.ReadAll(blob)
	c.ErrorContains(err, "no data from the registry for 100ms")
	c.Len(b, 1)

	cli.client.Timeout = 100 * time.Millisecond
	_, _, err = cli.PullBlob("library/hello-world", "headers")
	c.ErrorContains(err, "no response from the registry within 100ms")
}

func (c *clientTestSuite) TestPushBlob() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "POST",
			Pattern: "/v2/library/hello-world/blobs/uploads/",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusAccepted,
				Headers: map[string]string{
					"Location": "/v2/library/hello-world/blobs/uploads/uuid",
				},
			}),
		},
		&test.RequestHandlerMapping{
			Method:  "PUT",
			Pattern: "/v2/library/hello-world/blobs/uploads/uuid",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusCreated,
			}),
		})
	defer server.Close()

	err := NewClient(server.URL, "", "", true).PushBlob("library/hello-world", "digest", 0, nil)
	c.Require().Nil(err)
}

func (c *clientTestSuite) TestDeleteBlob() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "DELETE",
			Pattern: "/v2/library/hello-world/blobs/digest",
			Handler: test.Handler(&test.Response{
				StatusCode: http.StatusAccepted,
			}),
		})
	defer server.Close()

	err := NewClient(server.URL, "", "", true).DeleteBlob("library/hello-world", "digest")
	c.Require().Nil(err)
}

func (c *clientTestSuite) TestMountBlob() {
	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "POST",
			Pattern: "/v2/library/hello-world/blobs/uploads/",
			Handler: func(w http.ResponseWriter, r *http.Request) {
				mount := r.URL.Query().Get("mount")
				from := r.URL.Query().Get("from")
				if mount != "digest" || from != "library/alpine" {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.WriteHeader(http.StatusAccepted)
			},
		})
	defer server.Close()

	err := NewClient(server.URL, "", "", true).MountBlob("library/alpine", "digest", "library/hello-world")
	c.Require().Nil(err)
}

func (c *clientTestSuite) TestListReferrers() {
	handler := func(w http.ResponseWriter, r *http.Request) {
		index := ocispec.Index{
			MediaType: ocispec.MediaTypeImageIndex,
			Manifests: []ocispec.Descriptor{
				{
					MediaType: "application/vnd.oci.image.manifest.v1+json",
					Digest:    "digest1",
				},
				{
					MediaType: "application/vnd.oci.image.manifest.v1+json",
					Digest:    "digest2",
				},
			},
		}
		encoder := json.NewEncoder(w)
		err := encoder.Encode(&index)
		c.Require().Nil(err)
	}

	server := test.NewServer(
		&test.RequestHandlerMapping{
			Method:  "GET",
			Pattern: "/v2/library/hello-world/referrers/digest",
			Handler: handler,
		})
	defer server.Close()

	referrers, headerMap, err := NewClient(server.URL, "", "", true).ListReferrers("library/hello-world", "digest", "")
	c.Require().Nil(err)
	c.NotNil(headerMap)
	c.Len(referrers.Manifests, 2)
	for i, manifest := range referrers.Manifests {
		c.Equal("digest"+strconv.Itoa(i+1), string(manifest.Digest))
	}
}

func (c *clientTestSuite) TestBuildReferrersURL() {
	url := buildReferrersURL("https://example.com", "library/hello-world", "digest", "")
	c.Equal("https://example.com/v2/library/hello-world/referrers/digest", url)

	url = buildReferrersURL("https://example.com", "library/hello-world", "digest", "mediaType=sbom")
	c.Equal("https://example.com/v2/library/hello-world/referrers/digest?mediaType=sbom", url)
}

func TestClientTestSuite(t *testing.T) {
	suite.Run(t, &clientTestSuite{})
}
