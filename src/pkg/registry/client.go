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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/docker/distribution"
	"github.com/docker/distribution/manifest/manifestlist"
	_ "github.com/docker/distribution/manifest/ocischema" // register oci manifest unmarshal function
	"github.com/docker/distribution/manifest/schema1"
	"github.com/docker/distribution/manifest/schema2"
	"github.com/opencontainers/go-digest"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"

	commonhttp "github.com/goharbor/harbor/src/common/http"
	"github.com/goharbor/harbor/src/common/utils"
	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/pkg/registry/auth"
	"github.com/goharbor/harbor/src/pkg/registry/auth/bearer"
	"github.com/goharbor/harbor/src/pkg/registry/interceptor"
	"github.com/goharbor/harbor/src/pkg/registry/interceptor/readonly"
)

var (
	// Cli is the global registry client instance, it targets to the backend docker registry
	Cli = func() Client {
		url, _ := config.RegistryURL()
		username, password := config.RegistryCredential()
		return NewClient(url, username, password, false, readonly.NewInterceptor())
	}()

	accepts = []string{
		v1.MediaTypeImageIndex,
		manifestlist.MediaTypeManifestList,
		v1.MediaTypeImageManifest,
		schema2.MediaTypeManifest,
		schema1.MediaTypeSignedManifest,
		schema1.MediaTypeManifest,
	}
)

// InvalidManifestError means the registry answered, but with content that is not a valid manifest of its media type.
type InvalidManifestError struct {
	MediaType string
	Err       error
}

func (e *InvalidManifestError) Error() string { return e.Err.Error() }

func (e *InvalidManifestError) Unwrap() error { return e.Err }

// blobIdleTimeout is how long a pulled blob may go without new data before the pull is given up
const blobIdleTimeout = 5 * time.Minute

// Client defines the methods that a registry client should implements
type Client interface {
	// Ping the base API endpoint "/v2/"
	Ping() (err error)
	// Catalog the repositories
	Catalog() (repositories []string, err error)
	// ListTags lists the tags under the specified repository
	ListTags(repository string) (tags []string, err error)
	// ManifestExist checks the existence of the manifest
	ManifestExist(repository, reference string) (exist bool, desc *distribution.Descriptor, err error)
	// PullManifest pulls the specified manifest
	PullManifest(repository, reference string, acceptedMediaTypes ...string) (manifest distribution.Manifest, digest string, err error)
	// PushManifest pushes the specified manifest
	PushManifest(repository, reference, mediaType string, payload []byte) (digest string, err error)
	// DeleteManifest deletes the specified manifest. The "reference" can be "tag" or "digest"
	DeleteManifest(repository, reference string) (err error)
	// BlobExist checks the existence of the specified blob
	BlobExist(repository, digest string) (exist bool, err error)
	// BlobSize asks for the size of the specified blob with HEAD, it is 0 when the answer does not tell it
	BlobSize(repository, digest string) (size int64, err error)
	// PullBlob pulls the specified blob. The caller must close the returned "blob"
	PullBlob(repository, digest string) (size int64, blob io.ReadCloser, err error)
	// PullBlobChunk pulls the specified blob, but by chunked
	PullBlobChunk(repository, digest string, blobSize, start, end int64) (size int64, blob io.ReadCloser, err error)
	// PullBlobRange pulls the part of the blob named by the Range header value byteRange. contentRange is the
	// Content-Range of the answer, empty when the registry ignored the range and sent the whole blob
	PullBlobRange(repository, digest, byteRange string) (size int64, contentRange string, blob io.ReadCloser, err error)
	// PushBlob pushes the specified blob
	PushBlob(repository, digest string, size int64, blob io.Reader) error
	// PushBlobChunk pushes the specified blob, but by chunked
	PushBlobChunk(repository, digest string, blobSize int64, chunk io.Reader, start, end int64, location string) (nextUploadLocation string, endRange int64, err error)
	// MountBlob mounts the blob from the source repository
	MountBlob(srcRepository, digest, dstRepository string) (err error)
	// DeleteBlob deletes the specified blob
	DeleteBlob(repository, digest string) (err error)
	// Copy the artifact from source repository to the destination. The "override"
	// is used to specify whether the destination artifact will be overridden if
	// its name is same with source but digest isn't
	Copy(srcRepository, srcReference, dstRepository, dstReference string, override bool) (err error)
	// Do send generic HTTP requests to the target registry service
	Do(req *http.Request) (*http.Response, error)
	// ListReferrers returns all referrers
	ListReferrers(repository, digest string, rawQuery string) (*v1.Index, map[string][]string, error)
}

// NewClient creates a registry client with the default authorizer which determines the auth scheme
// of the registry automatically and calls the corresponding underlying authorizers(basic/bearer) to
// do the auth work. If a customized authorizer is needed, use "NewClientWithAuthorizer" instead
func NewClient(url, username, password string, insecure bool, interceptors ...interceptor.Interceptor) Client {
	authorizer := auth.NewAuthorizer(username, password, insecure)
	return NewClientWithAuthorizer(url, authorizer, insecure, "", interceptors...)
}

// NewClientWithCACert creates a registry client with custom CA certificate
func NewClientWithCACert(url, username, password string, insecure bool, caCert string, interceptors ...interceptor.Interceptor) Client {
	authorizer := auth.NewAuthorizer(username, password, insecure, caCert)
	return NewClientWithAuthorizer(url, authorizer, insecure, caCert, interceptors...)
}

// NewClientWithAuthorizer creates a registry client with the provided authorizer
func NewClientWithAuthorizer(url string, authorizer lib.Authorizer, insecure bool, caCert string, interceptors ...interceptor.Interceptor) Client {
	// When CACertificate is set, it takes precedence and Insecure is ignored
	transport := commonhttp.GetHTTPTransport(
		commonhttp.WithInsecure(insecure),
		commonhttp.WithCACert(caCert),
	)

	return &client{
		url:          url,
		authorizer:   authorizer,
		interceptors: interceptors,
		client: &http.Client{
			Transport: transport,
			Timeout:   config.RegistryHTTPClientTimeout(),
		},
		blobIdleTimeout: blobIdleTimeout,
	}
}

type client struct {
	url          string
	authorizer   lib.Authorizer
	interceptors []interceptor.Interceptor
	client       *http.Client

	blobIdleTimeout time.Duration
}

func (c *client) Ping() error {
	req, err := http.NewRequest(http.MethodGet, buildPingURL(c.url), nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *client) Catalog() ([]string, error) {
	var repositories []string
	url := buildCatalogURL(c.url)
	for {
		repos, next, err := c.catalog(url)
		if err != nil {
			return nil, err
		}
		repositories = append(repositories, repos...)

		// no next page, end the loop
		if len(next) == 0 {
			break
		}
		url, err = nextPageURL(c.url, next)
		if err != nil {
			return nil, err
		}
	}
	return repositories, nil
}

func (c *client) catalog(url string) ([]string, string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	repositories := struct {
		Repositories []string `json:"repositories"`
	}{}
	if err := json.Unmarshal(body, &repositories); err != nil {
		return nil, "", err
	}
	return repositories.Repositories, next(resp.Header.Get("Link")), nil
}

func (c *client) ListTags(repository string) ([]string, error) {
	var tags []string
	url := buildTagListURL(c.url, repository)
	for {
		tgs, next, err := c.listTags(url)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tgs...)

		// no next page, end the loop
		if len(next) == 0 {
			break
		}
		url, err = nextPageURL(c.url, next)
		if err != nil {
			return nil, err
		}
	}
	return tags, nil
}

func (c *client) listTags(url string) ([]string, string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	tgs := struct {
		Tags []string `json:"tags"`
	}{}
	if err := json.Unmarshal(body, &tgs); err != nil {
		return nil, "", err
	}
	return tgs.Tags, next(resp.Header.Get("Link")), nil
}

func (c *client) ManifestExist(repository, reference string) (bool, *distribution.Descriptor, error) {
	req, err := http.NewRequest(http.MethodHead, buildManifestURL(c.url, repository, reference), nil)
	if err != nil {
		return false, nil, err
	}
	for _, mediaType := range accepts {
		req.Header.Add("Accept", mediaType)
	}
	resp, err := c.do(req)
	if err != nil {
		if errors.IsErr(err, errors.NotFoundCode) {
			return false, nil, nil
		}
		return false, nil, err
	}
	defer resp.Body.Close()
	dig := resp.Header.Get("Docker-Content-Digest")
	contentType := resp.Header.Get("Content-Type")
	contentLen := resp.Header.Get("Content-Length")
	length, _ := strconv.Atoi(contentLen)
	return true, &distribution.Descriptor{Digest: digest.Digest(dig), MediaType: contentType, Size: int64(length)}, nil
}

func (c *client) PullManifest(repository, reference string, acceptedMediaTypes ...string) (
	distribution.Manifest, string, error) {
	req, err := http.NewRequest(http.MethodGet, buildManifestURL(c.url, repository, reference), nil)
	if err != nil {
		return nil, "", err
	}
	if len(acceptedMediaTypes) == 0 {
		acceptedMediaTypes = accepts
	}
	for _, mediaType := range acceptedMediaTypes {
		req.Header.Add("Accept", mediaType)
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	mediaType := resp.Header.Get("Content-Type")
	manifest, _, err := distribution.UnmarshalManifest(mediaType, payload)
	if err != nil {
		return nil, "", &InvalidManifestError{MediaType: mediaType, Err: err}
	}
	digest := resp.Header.Get("Docker-Content-Digest")
	return manifest, digest, nil
}

func (c *client) PushManifest(repository, reference, mediaType string, payload []byte) (string, error) {
	req, err := http.NewRequest(http.MethodPut, buildManifestURL(c.url, repository, reference),
		bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mediaType)
	resp, err := c.do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	return resp.Header.Get("Docker-Content-Digest"), nil
}

func (c *client) DeleteManifest(repository, reference string) error {
	_, err := digest.Parse(reference)
	if err != nil {
		// the reference is tag, get the digest first
		exist, desc, err := c.ManifestExist(repository, reference)
		if err != nil {
			return err
		}
		if !exist {
			return errors.New(nil).WithCode(errors.NotFoundCode).
				WithMessagef("%s:%s not found", repository, reference)
		}
		reference = string(desc.Digest)
	}
	req, err := http.NewRequest(http.MethodDelete, buildManifestURL(c.url, repository, reference), nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *client) BlobExist(repository, digest string) (bool, error) {
	req, err := http.NewRequest(http.MethodHead, buildBlobURL(c.url, repository, digest), nil)
	if err != nil {
		return false, err
	}
	resp, err := c.do(req)
	if err != nil {
		if errors.IsErr(err, errors.NotFoundCode) {
			return false, nil
		}
		return false, err
	}
	defer resp.Body.Close()
	return true, nil
}

func (c *client) BlobSize(repository, digest string) (int64, error) {
	req, err := http.NewRequest(http.MethodHead, buildBlobURL(c.url, repository, digest), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := c.do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return max(resp.ContentLength, 0), nil
}

func (c *client) PullBlob(repository, digest string) (int64, io.ReadCloser, error) {
	req, err := http.NewRequest(http.MethodGet, buildBlobURL(c.url, repository, digest), nil)
	if err != nil {
		return 0, nil, err
	}

	req.Header.Add("Accept-Encoding", "identity")
	resp, err := c.doBlob(req)
	if err != nil {
		return 0, nil, err
	}

	var size int64
	n := resp.Header.Get("Content-Length")
	// no content-length is acceptable, which can taken from manifests
	if len(n) > 0 {
		size, err = strconv.ParseInt(n, 10, 64)
		if err != nil {
			defer resp.Body.Close()
			return 0, nil, err
		}
	}

	return size, resp.Body, nil
}

// PullBlobChunk pulls the specified blob, but by chunked, refer to https://github.com/opencontainers/distribution-spec/blob/main/spec.md#pull for more details.
func (c *client) PullBlobChunk(repository, digest string, _ int64, start, end int64) (int64, io.ReadCloser, error) {
	req, err := http.NewRequest(http.MethodGet, buildBlobURL(c.url, repository, digest), nil)
	if err != nil {
		return 0, nil, err
	}

	req.Header.Add("Accept-Encoding", "identity")
	req.Header.Add("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	resp, err := c.do(req)
	if err != nil {
		return 0, nil, err
	}

	var size int64
	n := resp.Header.Get("Content-Length")
	// no content-length is acceptable, which can taken from manifests
	if len(n) > 0 {
		size, err = strconv.ParseInt(n, 10, 64)
		if err != nil {
			defer resp.Body.Close()
			return 0, nil, err
		}
	}

	return size, resp.Body, nil
}

func (c *client) PullBlobRange(repository, digest, byteRange string) (int64, string, io.ReadCloser, error) {
	req, err := http.NewRequest(http.MethodGet, buildBlobURL(c.url, repository, digest), nil)
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Range", byteRange)
	resp, err := c.doBlob(req)
	if err != nil {
		return 0, "", nil, err
	}
	if resp.StatusCode != http.StatusPartialContent {
		return max(resp.ContentLength, 0), "", resp.Body, nil
	}
	contentRange := resp.Header.Get("Content-Range")
	size, err := contentRangeSize(contentRange)
	// a chunked answer has no Content-Length
	if err == nil && resp.ContentLength >= 0 && resp.ContentLength != size {
		err = errors.Errorf("Content-Range %q does not match Content-Length %d", contentRange, resp.ContentLength)
	}
	if err != nil {
		resp.Body.Close()
		return 0, "", nil, errors.Wrapf(err, "partial content of blob %s", digest)
	}
	return size, contentRange, resp.Body, nil
}

// at most 18 digits, so every number fits an int64
var contentRangePattern = regexp.MustCompile(`^(?i:bytes) (\d{1,18})-(\d{1,18})/(\d{1,18}|\*)$`)

// contentRangeSize returns the length of the part named by a Content-Range such as "bytes 4-9/10".
func contentRangeSize(contentRange string) (int64, error) {
	if m := contentRangePattern.FindStringSubmatch(contentRange); m != nil {
		first, _ := strconv.ParseInt(m[1], 10, 64)
		last, _ := strconv.ParseInt(m[2], 10, 64)
		total, _ := strconv.ParseInt(m[3], 10, 64)
		if first <= last && (last < total || m[3] == "*") {
			return last - first + 1, nil
		}
	}
	return 0, errors.Errorf("missing or invalid Content-Range %q", contentRange)
}

func (c *client) PushBlob(repository, digest string, size int64, blob io.Reader) error {
	location, _, err := c.initiateBlobUpload(repository)
	if err != nil {
		return err
	}
	return c.monolithicBlobUpload(location, digest, size, blob)
}

// PushBlobChunk pushes the specified blob, but by chunked, refer to https://github.com/opencontainers/distribution-spec/blob/main/spec.md#push for more details.
func (c *client) PushBlobChunk(repository, digest string, blobSize int64, chunk io.Reader, start, end int64, location string) (string, int64, error) {
	var err error
	// first chunk need to initialize blob upload location
	if start == 0 {
		location, _, err = c.initiateBlobUpload(repository)
		if err != nil {
			return location, end, err
		}
	}

	// the range is from 0 to (blobSize-1), so (end == blobSize-1) means it is last chunk
	lastChunk := end == blobSize-1
	url, err := buildChunkBlobUploadURL(location, digest, lastChunk)
	if err != nil {
		return location, end, err
	}

	// use PUT instead of PATCH for last chunk which can reduce a final request
	method := http.MethodPatch
	if lastChunk {
		method = http.MethodPut
	}
	req, err := http.NewRequest(method, url, chunk)
	if err != nil {
		return location, end, err
	}

	req.ContentLength = end - start + 1
	req.Header.Set("Content-Range", fmt.Sprintf("%d-%d", start, end))
	resp, err := c.do(req)
	if err != nil {
		// if push chunk error, we should query the upload progress for new location and end range.
		newLocation, newEnd, err1 := c.getUploadStatus(url)
		if err1 == nil {
			return newLocation, newEnd, err
		}
		// end should return start-1 to re-push this chunk
		return location, start - 1, fmt.Errorf("failed to get upload status: %w", err1)
	}

	defer resp.Body.Close()
	// return the location for next chunk upload
	next, err := c.uploadLocation(req, resp)
	if err != nil {
		return location, end, err
	}
	return next, end, nil
}

func (c *client) getUploadStatus(location string) (string, int64, error) {
	req, err := http.NewRequest(http.MethodGet, location, nil)
	if err != nil {
		return location, -1, err
	}

	resp, err := c.do(req)
	if err != nil {
		return location, -1, err
	}

	defer resp.Body.Close()

	_, end, err := parseContentRange(resp.Header.Get("Range"))
	if err != nil {
		return location, -1, err
	}

	next, err := c.uploadLocation(req, resp)
	if err != nil {
		return location, -1, err
	}
	return next, end, nil
}

func parseContentRange(cr string) (int64, int64, error) {
	ranges := strings.Split(cr, "-")
	if len(ranges) != 2 {
		return -1, -1, fmt.Errorf("invalid content range format, %s", cr)
	}
	start, err := strconv.ParseInt(ranges[0], 10, 64)
	if err != nil {
		return -1, -1, err
	}
	end, err := strconv.ParseInt(ranges[1], 10, 64)
	if err != nil {
		return -1, -1, err
	}

	return start, end, nil
}

func (c *client) initiateBlobUpload(repository string) (string, string, error) {
	req, err := http.NewRequest(http.MethodPost, buildInitiateBlobUploadURL(c.url, repository), nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Length", "0")
	resp, err := c.do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	location, err := c.uploadLocation(req, resp)
	if err != nil {
		return "", "", err
	}
	return location, resp.Header.Get("Docker-Upload-UUID"), nil
}

// uploadLocation returns the upload Location header of resp resolved to an absolute URL, see
// resolveUploadLocation. The origin is the URL the request was sent to; when the HTTP client followed
// redirects, the final request URL is used so that relative values resolve against the URL that
// actually answered. A redirect that moved to a different origin is rejected.
func (c *client) uploadLocation(req *http.Request, resp *http.Response) (string, error) {
	location := resp.Header.Get("Location")
	if location == "" {
		return "", nil
	}
	origin := req.URL
	if resp.Request != nil && resp.Request.URL != nil {
		if !sameRegistryOrigin(origin, resp.Request.URL) {
			return "", fmt.Errorf("registry upload response redirected to a different origin than %q", redactUploadLocation(origin))
		}
		origin = resp.Request.URL
	}
	return resolveUploadLocation(c.url, origin, location)
}

func (c *client) monolithicBlobUpload(location, digest string, size int64, data io.Reader) error {
	url, err := buildMonolithicBlobUploadURL(location, digest)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPut, url, data)
	if err != nil {
		return err
	}
	req.ContentLength = size
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *client) MountBlob(srcRepository, digest, dstRepository string) error {
	req, err := http.NewRequest(http.MethodPost, buildMountBlobURL(c.url, dstRepository, digest, srcRepository), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Length", "0")
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *client) DeleteBlob(repository, digest string) error {
	req, err := http.NewRequest(http.MethodDelete, buildBlobURL(c.url, repository, digest), nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *client) Copy(srcRepo, srcRef, dstRepo, dstRef string, override bool) error {
	// pull the manifest from the source repository
	manifest, srcDgt, err := c.PullManifest(srcRepo, srcRef)
	if err != nil {
		return err
	}

	// check the existence of the artifact on the destination repository
	exist, desc, err := c.ManifestExist(dstRepo, dstRef)
	if err != nil {
		return err
	}
	if exist {
		// the same artifact already exists
		if desc != nil && srcDgt == string(desc.Digest) {
			return nil
		}
		// the same name artifact exists, but not allowed to override
		if !override {
			return errors.New(nil).WithCode(errors.PreconditionCode).
				WithMessage("the same name but different digest artifact exists, but the override is set to false")
		}
	}

	for _, descriptor := range manifest.References() {
		digest := descriptor.Digest.String()
		switch descriptor.MediaType {
		// skip foreign layer
		case schema2.MediaTypeForeignLayer:
			continue
		// manifest or index
		case v1.MediaTypeImageIndex, manifestlist.MediaTypeManifestList,
			v1.MediaTypeImageManifest, schema2.MediaTypeManifest,
			schema1.MediaTypeSignedManifest, schema1.MediaTypeManifest:
			if err = c.Copy(srcRepo, digest, dstRepo, digest, false); err != nil {
				return err
			}
		// common layer
		default:
			exist, err := c.BlobExist(dstRepo, digest)
			if err != nil {
				return err
			}
			// the layer already exist, skip
			if exist {
				continue
			}
			// when the copy happens inside the same registry, use mount
			if err = c.MountBlob(srcRepo, digest, dstRepo); err != nil {
				return err
			}
		}
	}

	mediaType, payload, err := manifest.Payload()
	if err != nil {
		return err
	}
	// push manifest to the destination repository
	if _, err = c.PushManifest(dstRepo, dstRef, mediaType, payload); err != nil {
		return err
	}

	return nil
}

func (c *client) Do(req *http.Request) (*http.Response, error) {
	return c.do(req)
}

// doBlob is do for a blob body: the client timeout covers the request up to the response headers only,
// the body may take any time as long as data keeps coming
func (c *client) doBlob(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(req.Context())
	timer := time.AfterFunc(c.client.Timeout, func() {
		cancel(fmt.Errorf("no response from the registry within %s", c.client.Timeout))
	})
	defer timer.Stop()

	stream := *c
	stream.client = &http.Client{Transport: c.client.Transport}
	resp, err := stream.do(req.WithContext(ctx))
	if err != nil {
		cancel(nil)
		return nil, err
	}
	resp.Body = &idleTimeoutBody{ReadCloser: resp.Body, timeout: c.blobIdleTimeout, cancel: cancel}
	return resp, nil
}

// idleTimeoutBody cancels the request when a single Read waits longer than timeout for data
type idleTimeoutBody struct {
	io.ReadCloser
	timeout time.Duration
	cancel  context.CancelCauseFunc
}

func (b *idleTimeoutBody) Read(p []byte) (int, error) {
	timer := time.AfterFunc(b.timeout, func() {
		b.cancel(fmt.Errorf("no data from the registry for %s", b.timeout))
	})
	defer timer.Stop()
	return b.ReadCloser.Read(p)
}

func (b *idleTimeoutBody) Close() error {
	defer b.cancel(nil)
	return b.ReadCloser.Close()
}

// sameHost compares host and port. Letter case and the default port of the scheme make no difference.
func sameHost(a, b *url.URL) bool {
	return strings.EqualFold(a.Hostname(), b.Hostname()) && explicitPort(a) == explicitPort(b)
}

// explicitPort returns the port, or empty for the default port of the scheme
func explicitPort(u *url.URL) string {
	port := u.Port()
	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		return ""
	}
	return port
}

func (c *client) do(req *http.Request) (*http.Response, error) {
	for _, interceptor := range c.interceptors {
		if err := interceptor.Intercept(req); err != nil {
			return nil, err
		}
	}
	if c.authorizer != nil {
		if err := c.authorizer.Modify(req); err != nil {
			return nil, err
		}
	}
	utils.SetUserAgentHeader(req)
	resp, err := c.client.Do(req) // nolint:gosec // G704: registry clients intentionally call administrator-configured registry endpoints
	// the registry, not a redirect target, refused a cached token: try once more with a new one
	drop, cached := req.Context().Value(bearer.DropTokenKey{}).(func())
	if cached && err == nil && resp.StatusCode == http.StatusUnauthorized && resp.Request.Response == nil &&
		(req.Body == nil || req.Body == http.NoBody) && (req.Method == http.MethodGet || req.Method == http.MethodHead) {
		resp.Body.Close()
		drop()
		req.Header.Del("Authorization")
		if err = c.authorizer.Modify(req); err != nil {
			return nil, err
		}
		resp, err = c.client.Do(req) // nolint:gosec // G704: registry clients intentionally call administrator-configured registry endpoints
	}
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		code := errors.GeneralCode
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			code = errors.UnAuthorizedCode
		case http.StatusForbidden:
			code = errors.ForbiddenCode
		case http.StatusNotFound:
			code = errors.NotFoundCode
		case http.StatusTooManyRequests:
			code = errors.RateLimitCode
		case http.StatusRequestedRangeNotSatisfiable:
			code = errors.RangeNotSatisfiableCode
		}
		return nil, errors.New(nil).WithCode(code).
			WithUpstreamRedirected(!sameHost(resp.Request.URL, req.URL)).
			WithMessagef("http status code: %d, body: %s", resp.StatusCode, string(body)).
			WithRetryAfter(resp.Header.Get("Retry-After")).
			WithUpstreamStatus(resp.StatusCode)
	}
	return resp, nil
}

func (c *client) ListReferrers(repository, digest string, rawQuery string) (*v1.Index, map[string][]string, error) {
	remoteURL := buildReferrersURL(c.url, repository, digest, rawQuery)
	req, err := http.NewRequest(http.MethodGet, remoteURL, nil)
	if err != nil {
		return nil, nil, err
	}
	log.Debugf("upstream url %v", remoteURL)

	if c.authorizer == nil {
		log.Debug("registry client authorizer is nil") // only log this case, not an error
	}

	resp, err := c.do(req)
	if err != nil {
		if errors.IsErr(err, errors.NotFoundCode) {
			return nil, nil, errors.New(nil).WithCode(errors.NotFoundCode).
				WithMessagef("referrers for %s:%s not found", repository, digest)
		}
		return nil, nil, err
	}
	defer resp.Body.Close()

	// Decode JSON into ocispec.Index
	var index v1.Index
	decoder := json.NewDecoder(resp.Body)
	// copy the header to headerMap
	headerMap := make(map[string][]string)
	for k, v := range resp.Header {
		headerMap[k] = v
	}
	log.Debugf("headerMap from upstream %v", headerMap)
	if err := decoder.Decode(&index); err != nil {
		return nil, nil, err
	}

	return &index, headerMap, nil
}

// parse the next page link from the link header
func next(link string) string {
	links := lib.ParseLinks(link)
	for _, lk := range links {
		if lk.Rel == "next" {
			return lk.URL
		}
	}
	return ""
}

// nextPageURL builds the URL of the next page from a registry-provided Link value exactly as
// before (relative values are appended to the endpoint, absolute values are used as is) and
// rejects the result unless it stays on the endpoint's origin with the endpoint's userinfo.
// The Link value is controlled by the remote registry, and some adapters' authorizers attach
// credentials to every request regardless of host, so following it elsewhere leaks them.
func nextPageURL(endpoint, link string) (string, error) {
	next := link
	if !strings.Contains(next, "://") {
		next = endpoint + next
	}
	base, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(next)
	if err != nil {
		return "", err
	}
	if u.User.String() != base.User.String() || !commonhttp.SameOrigin(base, u) {
		return "", fmt.Errorf("pagination Link %q leaves the registry origin %q", commonhttp.RedactedURL(u), commonhttp.RedactedURL(base))
	}
	return next, nil
}

func buildPingURL(endpoint string) string {
	return fmt.Sprintf("%s/v2/", endpoint)
}

func buildCatalogURL(endpoint string) string {
	return fmt.Sprintf("%s/v2/_catalog?n=1000", endpoint)
}

func buildTagListURL(endpoint, repository string) string {
	return fmt.Sprintf("%s/v2/%s/tags/list", endpoint, repository)
}

func buildManifestURL(endpoint, repository, reference string) string {
	return fmt.Sprintf("%s/v2/%s/manifests/%s", endpoint, repository, reference)
}

func buildBlobURL(endpoint, repository, reference string) string {
	return fmt.Sprintf("%s/v2/%s/blobs/%s", endpoint, repository, reference)
}

func buildMountBlobURL(endpoint, repository, digest, from string) string {
	return fmt.Sprintf("%s/v2/%s/blobs/uploads/?mount=%s&from=%s", endpoint, repository, digest, from)
}

func buildInitiateBlobUploadURL(endpoint, repository string) string {
	return fmt.Sprintf("%s/v2/%s/blobs/uploads/", endpoint, repository)
}

func buildReferrersURL(endpoint, repository, digest, rawQuery string) string {
	url := fmt.Sprintf("%s/v2/%s/referrers/%s", endpoint, repository, digest)
	if len(rawQuery) > 0 {
		url = url + "?" + rawQuery
	}
	return url
}

func buildChunkBlobUploadURL(location, digest string, lastChunk bool) (string, error) {
	u, err := parseUploadLocation(location)
	if err != nil {
		return "", err
	}
	q := u.Query()
	if lastChunk {
		q.Set("digest", digest)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func buildMonolithicBlobUploadURL(location, digest string) (string, error) {
	u, err := parseUploadLocation(location)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("digest", digest)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// parseUploadLocation parses an upload location already resolved by resolveUploadLocation and only
// re-checks that it is a plain absolute URL.
func parseUploadLocation(location string) (*url.URL, error) {
	if location == "" {
		return nil, errors.New(nil).WithMessage("empty registry upload Location")
	}
	u, err := url.Parse(location)
	if err != nil {
		return nil, uploadLocationParseError(err)
	}
	if u.User != nil {
		return nil, fmt.Errorf("registry upload Location must not contain userinfo: %q", redactUploadLocation(u))
	}
	if !u.IsAbs() || u.Host == "" {
		return nil, fmt.Errorf("registry upload Location must be an absolute URL: %q", redactUploadLocation(u))
	}
	return u, nil
}

// resolveUploadLocation resolves the upload Location header returned by the registry to an absolute
// URL and makes sure it stays on the same origin (scheme, host, port) as the request that produced it.
//
// origin is the URL of that request after the authorizer ran, not the configured endpoint: some
// adapters (e.g. AWS ECR, configured with api.ecr.<region> but served from <account>.dkr.ecr.<region>)
// rewrite the request host, and the Location then follows the rewritten host.
//
// Root-relative values ("/v2/...", distribution's relativeurls mode) are appended to the endpoint so
// that a path prefix the registry is served under is preserved.
func resolveUploadLocation(endpoint string, origin *url.URL, location string) (string, error) {
	ref, err := url.Parse(location)
	if err != nil {
		return "", uploadLocationParseError(err)
	}
	// userinfo has no legitimate use in an upload Location and makes the host ambiguous.
	if ref.User != nil {
		return "", fmt.Errorf("registry upload Location must not contain userinfo: %q", redactUploadLocation(ref))
	}
	// "//host/..." is a network-path reference and is resolved against origin below.
	if ref.Scheme == "" && ref.Host == "" && strings.HasPrefix(location, "/") && !strings.HasPrefix(location, "//") {
		u, err := url.Parse(endpoint + location)
		if err != nil {
			return "", uploadLocationParseError(err)
		}
		return u.String(), nil
	}
	if origin == nil {
		if origin, err = url.Parse(endpoint); err != nil {
			return "", err
		}
	}
	next := origin.ResolveReference(ref)
	if !sameRegistryOrigin(origin, next) {
		return "", fmt.Errorf("registry upload Location %q resolves to a different origin than %q", redactUploadLocation(next), redactUploadLocation(origin))
	}
	return next.String(), nil
}

// redactUploadLocation renders a Location for error messages without userinfo, query or fragment,
// since registries may put credentials or signed upload tokens there and callers log these errors.
func redactUploadLocation(u *url.URL) string {
	r := *u
	r.User = nil
	r.RawQuery = ""
	r.ForceQuery = false
	r.Fragment = ""
	r.RawFragment = ""
	return r.String()
}

// uploadLocationParseError drops the Location from a parse error, which quotes it verbatim.
func uploadLocationParseError(err error) error {
	if urlErr, ok := err.(*url.Error); ok {
		err = urlErr.Err
	}
	return fmt.Errorf("registry upload Location is not a valid URL: %w", err)
}

func sameRegistryOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectiveRegistryPort(a) == effectiveRegistryPort(b)
}

func effectiveRegistryPort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return "443"
	case "http":
		return "80"
	}
	return ""
}
