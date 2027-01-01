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

package repoproxy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/docker/distribution"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"

	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/proxycachesecret"
	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/controller/event/metadata/requestinfo"
	"github.com/goharbor/harbor/src/controller/project"
	"github.com/goharbor/harbor/src/controller/proxy"
	"github.com/goharbor/harbor/src/controller/registry"
	robotCtl "github.com/goharbor/harbor/src/controller/robot"
	"github.com/goharbor/harbor/src/lib"
	libCache "github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/errors"
	httpLib "github.com/goharbor/harbor/src/lib/http"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/metric"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/lib/pattern"
	"github.com/goharbor/harbor/src/lib/q"
	"github.com/goharbor/harbor/src/lib/redis"
	"github.com/goharbor/harbor/src/pkg"
	"github.com/goharbor/harbor/src/pkg/accessory"
	accModel "github.com/goharbor/harbor/src/pkg/accessory/model"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/proxy/connection"
	"github.com/goharbor/harbor/src/pkg/proxy/secret"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	pkgRegistry "github.com/goharbor/harbor/src/pkg/registry"
	"github.com/goharbor/harbor/src/server/middleware"
	securitymiddleware "github.com/goharbor/harbor/src/server/middleware/security"
)

const (
	contentLength                  = "Content-Length"
	contentType                    = "Content-Type"
	dockerContentDigest            = "Docker-Content-Digest"
	etag                           = "Etag"
	ensureTagInterval              = 10 * time.Second
	ensureTagMaxRetry              = 60
	upstreamRegistryLimitOnProject = "UPSTREAM_REGISTRY_LIMIT_ON_PROJECT" // if UPSTREAM_REGISTRY_LIMIT_ON_PROJECT is true, the upstream registry connection is based on project level, by default it is artifact level
	referrerCacheTTL               = 7 * 24 * time.Hour
	link                           = "Link"
	xTotalCount                    = "X-Total-Count"
)

var proxyHeaderNames = []string{
	contentType,
	link,
	xTotalCount,
}

var tooManyRequestsError = errors.New("too many requests to upstream registry").WithCode(errors.RateLimitCode)

// BlobGetMiddleware handle get or head blob request
func BlobGetMiddleware() func(http.Handler) http.Handler {
	return middleware.New(func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		err := handleBlob(w, r, next)
		var refused refusedError
		switch {
		case errors.As(err, &refused):
			art := lib.GetArtifactInfo(r.Context())
			sendUpstreamRefused(w, fmt.Sprintf("blob %s@%s", art.Repository, art.Digest), refused.error, r.Method == http.MethodHead)
		case err != nil:
			httpLib.SendError(w, err)
		}
	})
}

func handleBlob(w http.ResponseWriter, r *http.Request, next http.Handler) error {
	ctx := r.Context()
	art, p, proxyCtl, err := preCheck(ctx, true)
	if err != nil {
		return err
	}
	// UseLocalBlob and the cache fill send this HEAD to learn what the cache holds
	if r.Method == http.MethodHead && p.IsProxy() && isProxySession(ctx, art.ProjectName) {
		next.ServeHTTP(w, r)
		return nil
	}

	// go will panic if the network connection is ever interrupted, despite recovering successfully
	// it will return an error type of http.ErrAbortHandler if it recovers. Middleware is expected to suppress this.
	// golang/go#28239
	defer func() {
		r := recover()
		err, ok := r.(error)

		switch {
		case r == nil:
			return

		case ok && errors.Is(err, http.ErrAbortHandler):
			log.Debugf("Suppressed HttpAbortHandler: %s", err)
			return // suppress

		default:
			panic(r)
		}
	}()

	// Handle dockerhub request without library prefix
	isDefault, name, err := defaultLibrary(ctx, p.RegistryID, art)
	if err != nil {
		return err
	}
	if isDefault {
		http.Redirect(w, r, defaultBlobURL(p.Name, name, art.Digest), http.StatusMovedPermanently)
		return nil
	}

	// Apply repository filter: if proxy_cache_filter_pattern is set, the repository must match
	if err := checkRepositoryFilter(p, art); err != nil {
		return err
	}

	// a cache check whose secret has expired is answered from the cache too, asking the cache again would start a loop
	if r.Method == http.MethodHead && p.IsProxy() && secret.GetSecret(r) != "" {
		next.ServeHTTP(w, r)
		return nil
	}

	if p.IsProxy() && config.Metric().Enabled {
		metric.TotalProxyReq.WithLabelValues(p.Name, r.Method).Inc()
	}
	if !p.IsProxy() || proxyCtl.UseLocalBlob(ctx, art) {
		next.ServeHTTP(w, r)
		return nil
	}
	if !canProxy(ctx, p) {
		return errors.ServiceUnavailableError(errors.Errorf("blob %s is not cached and the upstream registry is unhealthy", art.Digest))
	}

	if p.MaxUpstreamConnection() > 0 {
		client, err := redis.GetHarborClient()
		if err != nil {
			return errors.NewErrs(err)
		}
		key := upstreamRegistryConnectionKey(art)
		log.Debugf("handle blob, upstream registry connection limit key: %s", key)
		if !connection.Limiter.Acquire(ctx, client, key, p.MaxUpstreamConnection()) {
			log.Infof("current connection exceed max connections to upstream registry")
			// send http code 429 to client
			return tooManyRequestsError
		}
		defer connection.Limiter.Release(context.Background(), client, key) // use background context in defer to avoid been canceled
	}

	if config.Metric().Enabled {
		metric.TotalProxyUpstreamReq.WithLabelValues(p.Name, r.Method).Inc()
	}
	if r.Method == http.MethodHead {
		return upstreamBlobError(proxyBlobHead(ctx, w, p, art))
	}
	size, contentRange, reader, err := proxyCtl.ProxyBlobRange(ctx, p, art, singleRange(r))
	if err != nil {
		return upstreamBlobError(err)
	}
	defer reader.Close()
	if contentRange != "" {
		serveBlobRange(w, reader, size, contentRange, art.Digest)
		return nil
	}
	return upstreamBlobError(serveBlob(w, reader, size, art.Digest))
}

// proxyBlobHead answers a HEAD for a blob that is not cached, it does not fill the cache.
func proxyBlobHead(ctx context.Context, w http.ResponseWriter, p *proModels.Project, art lib.ArtifactInfo) error {
	remote, err := proxy.NewRemoteHelper(ctx, p.RegistryID)
	if err != nil {
		return err
	}
	size, err := remote.BlobSize(proxy.GetRemoteRepo(art), art.Digest)
	if err != nil {
		return err
	}
	setHeaders(w, size, "", art.Digest)
	if size == 0 { // the upstream does not tell it
		w.Header().Del(contentLength)
	}
	return nil
}

// refusedError is an upstream 401 or 403 that must not reach the client
type refusedError struct{ error }

// upstreamRefused reports whether the upstream or its token service answered 401 or 403
func upstreamRefused(err error) bool {
	return errors.IsErr(err, errors.UnAuthorizedCode) || errors.IsErr(err, errors.ForbiddenCode)
}

// sendUpstreamRefused answers a GET with 503, as after a 401 clients log in to Harbor again, and a HEAD with 404,
// so that a push goes on to the refusal of Harbor. SendError would hide the message.
// The error text holds the answer of the upstream, which can repeat a credential or a signed link, so it is not logged.
func sendUpstreamRefused(w http.ResponseWriter, what string, upstreamErr error, head bool) {
	status := http.StatusUnauthorized
	if errors.IsErr(upstreamErr, errors.ForbiddenCode) {
		status = http.StatusForbidden
	}
	log.Warningf("the upstream refused the %s: http status code: %d, %s", what, status, errors.ErrCode(upstreamErr))
	if head {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set(contentType, "application/json; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	fmt.Fprintln(w, errors.NewErrs(errors.New("the login to the upstream registry was refused").
		WithCode(errors.ServiceUnavailableCode)))
}

// storageRefused reports whether a 403 came from a storage link the upstream redirected to, which says nothing about the login
func storageRefused(err error) bool {
	var answer *errors.Error
	return errors.As(err, &answer) && answer.UpstreamRedirected && answer.Code == errors.ForbiddenCode
}

// upstreamBlobError turns an unclassified upstream failure into a 503, so clients see a temporary
// error, and marks a refused login. Answers with a meaning of their own, such as 404 and 429, are kept.
func upstreamBlobError(err error) error {
	if upstreamRefused(err) && !storageRefused(err) {
		return refusedError{err}
	}
	if err == nil || errors.ErrCode(err) != errors.GeneralCode {
		return err
	}
	return errors.ServiceUnavailableError(err)
}

// singleRange returns the Range header to pass to the upstream. Several ranges, conditional ranges and
// other units than bytes return empty, the client then gets the whole blob, which RFC 9110 allows.
func singleRange(r *http.Request) string {
	unit, byteRange, found := strings.Cut(r.Header.Get("Range"), "=")
	if !found || !strings.EqualFold(unit, "bytes") || strings.Contains(byteRange, ",") || r.Header.Get("If-Range") != "" {
		return ""
	}
	return "bytes=" + byteRange // in lower case, as some upstreams know no other
}

// serveBlobRange streams a part of the blob as 206. A failed copy leaves the response short of
// Content-Length, so the client sees the cut and can resume again.
func serveBlobRange(w http.ResponseWriter, reader io.Reader, size int64, contentRange, dig string) {
	setHeaders(w, size, "", dig)
	w.Header().Set("Content-Range", contentRange)
	w.WriteHeader(http.StatusPartialContent)
	if written, err := io.CopyN(w, reader, size); err != nil {
		log.Errorf("failed to stream range %q of blob %s after %d of %d bytes: %v", contentRange, dig, written, size, err)
	}
}

// serveBlob sets the blob headers before streaming the body: the first write
// commits the status line and headers, so setting Content-Length (and the
// digest/ETag headers) afterwards is a no-op and truncated upstream reads
// would be framed as complete chunked 200 responses that caches may store.
// A size of 0 means the upstream did not send one (or the blob is empty): the
// body is then sent without Content-Length.
func serveBlob(w http.ResponseWriter, reader io.Reader, size int64, dig string) error {
	setHeaders(w, size, "", dig)
	var written int64
	var err error
	if size > 0 {
		// Use io.CopyN to avoid out of memory when pulling big blob
		written, err = io.CopyN(w, reader, size)
	} else {
		w.Header().Del(contentLength)
		written, err = io.Copy(w, reader)
	}
	if err == nil {
		return nil
	}
	if written == 0 {
		// Headers are not committed yet; drop the blob headers so the caller's
		// error response is not framed with the blob's Content-Length.
		h := w.Header()
		h.Del(contentLength)
		h.Del(dockerContentDigest)
		h.Del(etag)

		return err
	}
	// The 200 and Content-Length are committed. Returning an error would make the
	// caller append an error body to the blob stream; returning nil instead leaves
	// the response short of Content-Length so clients and caches reject it.
	if size > 0 {
		log.Errorf("failed to stream blob %s after %d of %d bytes: %v", dig, written, size, err)
		return nil
	}
	log.Errorf("failed to stream blob %s of unknown size after %d bytes: %v", dig, written, err)
	// Without Content-Length only a closed connection shows that the blob is incomplete.
	conn, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		log.Errorf("failed to abort the response for blob %s: %v", dig, err)
		return nil
	}
	_ = conn.Close()
	return nil
}

func preCheck(ctx context.Context, withProjectMetadata bool) (art lib.ArtifactInfo, p *proModels.Project, ctl proxy.Controller, err error) {
	none := lib.ArtifactInfo{}
	art = lib.GetArtifactInfo(ctx)
	if art == none {
		return none, nil, nil, errors.New("artifactinfo is not found").WithCode(errors.NotFoundCode)
	}
	ctl = proxy.ControllerInstance()
	p, err = project.Ctl.GetByName(ctx, art.ProjectName, project.Metadata(withProjectMetadata))
	return
}

// ManifestMiddleware middleware handle request for get or head manifest
func ManifestMiddleware() func(http.Handler) http.Handler {
	return middleware.New(func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		if err := handleManifest(w, r, next); err != nil {
			if errors.IsNotFoundErr(err) {
				httpLib.SendError(w, err)
				return
			}
			if errors.IsRateLimitError(err) {
				httpLib.SendError(w, errors.New("too many requests to upstream registry").
					WithCode(errors.RateLimitCode).WithRetryAfter(errors.RetryAfter(err)))
				return
			}
			log.Errorf("failed to proxy manifest, fallback to local, request uri: %v, error: %v", r.RequestURI, err)
			next.ServeHTTP(w, r)
		}
	})
}

func defaultLibrary(ctx context.Context, registryID int64, a lib.ArtifactInfo) (bool, string, error) {
	if registryID <= 0 {
		return false, "", nil
	}
	reg, err := registry.Ctl.Get(ctx, registryID)
	if err != nil {
		return false, "", err
	}
	if reg.Type != model.RegistryTypeDockerHub {
		return false, "", nil
	}
	name := strings.TrimPrefix(a.Repository, a.ProjectName+"/")
	if strings.Contains(name, "/") {
		return false, "", nil
	}
	return true, name, nil
}

// defaultManifestURL return the real url for request with default project
func defaultManifestURL(projectName string, name string, a lib.ArtifactInfo) string {
	return fmt.Sprintf("/v2/%s/library/%s/manifests/%s", projectName, name, a.Reference)
}

// defaultBlobURL return the real url for request with default project
func defaultBlobURL(projectName string, name string, digest string) string {
	return fmt.Sprintf("/v2/%s/library/%s/blobs/%s", projectName, name, digest)
}

// defaultTagURL return the real url for request with default project
func defaultTagURL(projectName string, name string) string {
	return fmt.Sprintf("/v2/%s/library/%s/tags/list", projectName, name)
}

// matchRepositoryFilter returns true if repository matches the filter.
// filterPattern is the plain pattern string; filterKind is "doublestar" or "regex" (defaults to doublestar when empty).
// If filterPattern is empty, all repositories are allowed.
// An invalid pattern is treated as no match.
func matchRepositoryFilter(repository, filterPattern, filterKind string) bool {
	log.Debugf("matching repository %q against filter pattern: %q (kind: %s)", repository, filterPattern, filterKind)
	matched, err := pattern.Match(repository, filterPattern, filterKind)
	if err != nil {
		log.Warningf("invalid proxy_cache_filter_pattern %q (kind: %s): %v", filterPattern, filterKind, err)
		return false
	}
	log.Debugf("repository %q match result: %v (filter: %q, kind: %s)", repository, matched, filterPattern, filterKind)
	return matched
}

// checkRepositoryFilter returns a NotFoundError if the project has a proxy_cache_filter_pattern
// set and the artifact's repository does not match it. It is enforced for both manifest and
// blob requests so the filter acts as an access boundary rather than a manifest-only convenience,
// since a client that knows a blob digest out-of-band could otherwise bypass the filter.
func checkRepositoryFilter(p *proModels.Project, art lib.ArtifactInfo) error {
	filterPattern, ok := p.GetMetadata(proModels.ProMetaProxyCacheFilterPattern)
	if !ok || filterPattern == "" {
		return nil
	}
	filterKind, _ := p.GetMetadata(proModels.ProMetaProxyCacheFilterKind)
	remoteRepo := strings.TrimPrefix(art.Repository, art.ProjectName+"/")
	if !matchRepositoryFilter(remoteRepo, filterPattern, filterKind) {
		log.Debugf("blocked proxy cache pull for project %q repository %q: repository does not match filter %q (kind: %s)", p.Name, remoteRepo, filterPattern, filterKind)
		return errors.NotFoundError(fmt.Errorf("repository %q does not match project repository filter", remoteRepo))
	}
	return nil
}

// upstreamRegistryConnectionKey get upstream registry connection key
func upstreamRegistryConnectionKey(art lib.ArtifactInfo) string {
	limitOnProject := os.Getenv(upstreamRegistryLimitOnProject)
	if strings.EqualFold("true", limitOnProject) {
		return fmt.Sprintf("{upstream_registry_connection}:%s", art.ProjectName)
	}
	return fmt.Sprintf("{upstream_registry_connection}:%s:%s", art.Repository, art.Digest)
}

func handleManifest(w http.ResponseWriter, r *http.Request, next http.Handler) error {
	// carry the client address/user agent down into the (possibly async,
	// proxy-cache background) pull event so the eventual audit log entry
	// still records who triggered it.
	ctx := requestinfo.NewContext(r.Context(), securitymiddleware.GetClientIP(r), securitymiddleware.GetUserAgent(r))
	art, p, proxyCtl, err := preCheck(ctx, true)
	if err != nil {
		return err
	}

	// Handle dockerhub request without library prefix
	defaultProj, name, err := defaultLibrary(ctx, p.RegistryID, art)
	if err != nil {
		return err
	}
	if defaultProj {
		http.Redirect(w, r, defaultManifestURL(p.Name, name, art), http.StatusMovedPermanently)
		return nil
	}

	// Apply repository filter: if proxy_cache_filter_pattern is set, the repository must match
	if err := checkRepositoryFilter(p, art); err != nil {
		return err
	}

	if p.IsProxy() && config.Metric().Enabled {
		metric.TotalProxyReq.WithLabelValues(p.Name, r.Method).Inc()
	}
	if !p.IsProxy() {
		next.ServeHTTP(w, r)
		return nil
	}
	reg, ok := proxyRegistry(r.Context(), p)
	if !ok {
		return serveLocalManifest(w, r, next, art, errors.New("the upstream registry is unhealthy"))
	}
	remote := proxy.NewLazyRemoteHelper(r.Context(), p.RegistryID, proxy.WithSpeed(p.ProxyCacheSpeed()))
	useLocal, man, err := proxyCtl.UseLocalManifest(ctx, art, remote, p, reg.URL)
	if err != nil {
		return serveLocalManifest(w, r, next, art, err)
	}
	if useLocal {
		if man != nil {
			w.Header().Set(contentLength, fmt.Sprintf("%v", len(man.Content)))
			w.Header().Set(contentType, man.ContentType)
			w.Header().Set(dockerContentDigest, man.Digest)
			w.Header().Set(etag, man.Digest)
			if r.Method == http.MethodGet {
				_, err = w.Write(man.Content)
				if err != nil {
					return err
				}
			}
			return nil
		}
		next.ServeHTTP(w, r)
		return nil
	}
	if p.MaxUpstreamConnection() > 0 {
		client, err := redis.GetHarborClient()
		if err != nil {
			return errors.NewErrs(err)
		}
		key := upstreamRegistryConnectionKey(art)
		log.Debugf("handle manifest key %v", key)
		if !connection.Limiter.Acquire(ctx, client, key, p.MaxUpstreamConnection()) {
			log.Infof("current connection exceed max connections to upstream registry")
			// send http code 429 to client
			return tooManyRequestsError
		}
		defer connection.Limiter.Release(context.Background(), client, key) // use background context in defer to avoid been canceled
	}

	if config.Metric().Enabled {
		metric.TotalProxyUpstreamReq.WithLabelValues(p.Name, r.Method).Inc()
	}
	log.Debugf("the tag is %v, digest is %v", art.Tag, art.Digest)
	if r.Method == http.MethodHead {
		err = proxyManifestHead(ctx, w, proxyCtl, p, art, remote)
	} else if r.Method == http.MethodGet {
		log.Warningf("Artifact: %v:%v, digest:%v is not found in proxy cache, fetch it from remote repo", art.Repository, art.Tag, art.Digest)
		err = proxyManifestGet(ctx, w, proxyCtl, p, reg.URL, art, remote)
	}
	if err != nil {
		return serveLocalManifest(w, r, next, art, err)
	}
	return nil
}

// serveLocalManifest falls back to the local registry after an upstream failure, or answers 503 when
// the manifest is not stored there: a 404 would tell the client that the image does not exist.
// An adapter that refuses the content of upstream answers 412 with its reason.
// Harbor's own pushes, such as the SBOM of a cached image, need the 404 to go on.
func serveLocalManifest(w http.ResponseWriter, r *http.Request, next http.Handler, art lib.ArtifactInfo, upstreamErr error) error {
	if errors.IsNotFoundErr(upstreamErr) || errors.IsRateLimitError(upstreamErr) {
		return upstreamErr
	}
	if err := upstreamManifestError(upstreamErr); errors.IsErr(err, errors.ServiceUnavailableCode) || errors.IsErr(err, errors.PreconditionCode) {
		if _, localErr := artifact.Ctl.GetByReference(r.Context(), art.Repository, art.Reference, nil); errors.IsNotFoundErr(localErr) && !isProxySession(r.Context(), art.ProjectName) {
			httpLib.SendError(w, err)
			return nil
		}
	}
	log.Warningf("Proxy to remote failed, fallback to local repo, error: %v", upstreamErr)
	next.ServeHTTP(w, r)
	return nil
}

// upstreamManifestError turns an unclassified upstream failure into a 503, so clients see a temporary
// error. Answers with a meaning of their own, such as 401 and 403, are kept.
func upstreamManifestError(err error) error {
	if err == nil || errors.ErrCode(err) != errors.GeneralCode {
		return err
	}
	return errors.ServiceUnavailableError(err)
}

func proxyManifestGet(ctx context.Context, w http.ResponseWriter, ctl proxy.Controller, p *proModels.Project, upstream string, art lib.ArtifactInfo, remote proxy.RemoteInterface) error {
	man, err := ctl.ProxyManifest(ctx, art, remote, p, upstream)
	if err != nil {
		return err
	}
	ct, payload, err := man.Payload()
	if err != nil {
		return err
	}
	setHeaders(w, int64(len(payload)), ct, art.Digest)
	if _, err = w.Write(payload); err != nil {
		return err
	}
	return nil
}

func canProxy(ctx context.Context, p *proModels.Project) bool {
	_, ok := proxyRegistry(ctx, p)
	return ok
}

// proxyRegistry returns the project's upstream registry and whether it can be proxied to.
func proxyRegistry(ctx context.Context, p *proModels.Project) (*model.Registry, bool) {
	if p.RegistryID < 1 {
		return nil, false
	}
	reg, err := registry.Ctl.Get(ctx, p.RegistryID)
	if err != nil {
		log.Errorf("failed to get registry, error:%v", err)
		return nil, false
	}
	if reg.Status != model.Healthy {
		log.Errorf("current registry is unhealthy, regID:%v, Name:%v, Status: %v", reg.ID, reg.Name, reg.Status)
	}
	return reg, reg.Status == model.Healthy
}

func setHeaders(w http.ResponseWriter, size int64, mediaType string, dig string) {
	h := w.Header()
	h.Set(contentLength, fmt.Sprintf("%v", size))
	if len(mediaType) > 0 {
		h.Set(contentType, mediaType)
	}
	h.Set(dockerContentDigest, dig)
	h.Set(etag, dig)
}

// isProxySession check if current security context is proxy session
func isProxySession(ctx context.Context, projectName string) bool {
	sc, ok := security.FromContext(ctx)
	if !ok {
		log.Error("Failed to get security context")
		return false
	}
	username := sc.GetUsername()
	if username == proxycachesecret.ProxyCacheService {
		return true
	}

	robotPrefix := config.RobotPrefix(ctx)
	scannerPrefix := config.ScannerRobotPrefix(ctx)
	prefix := fmt.Sprintf("%s%s+%s", robotPrefix, projectName, scannerPrefix)
	if !strings.HasPrefix(username, prefix) {
		return false
	}

	// Since we cannot rely on getting robot.SecurityContext directly under proxy cache sbom generation,
	// its security context is v2_token when pushing sbom, not robot SecurityContext
	// we verify by fetching the robot account by username from database / controller.
	// The robot name used to query is the username without the robot prefix.
	robotName := strings.TrimPrefix(username, robotPrefix)
	robots, err := robotCtl.Ctl.List(ctx, q.New(q.KeyWords{
		"name": robotName,
	}), nil)
	if err != nil {
		log.Errorf("failed to list robots for validation: %v", err)
		return false
	}
	if len(robots) == 0 {
		log.Infof("no robot found with name: %s", robotName)
		return false
	}
	r := robots[0]
	// Scanner robot accounts created by system must be invisible and have CreatorRef == 0.
	// User-created robot accounts created via API have Visible == true and CreatorRef > 0.
	if r.Visible || r.CreatorRef != 0 {
		log.Warningf("current robot is not a scanner robot, visible: %v, creatorRef: %v", r.Visible, r.CreatorRef)
		return false
	}
	return true
}

// DisableBlobAndManifestUploadMiddleware disable push artifact to a proxy project with a non-proxy session
func DisableBlobAndManifestUploadMiddleware() func(http.Handler) http.Handler {
	return middleware.New(func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		ctx := r.Context()
		art := lib.GetArtifactInfo(ctx)
		p, err := project.Ctl.GetByName(ctx, art.ProjectName)
		if err != nil {
			httpLib.SendError(w, err)
			return
		}
		if p.IsProxy() && !isProxySession(ctx, art.ProjectName) {
			httpLib.SendError(w,
				errors.DeniedError(
					errors.Errorf("cannot push artifact to a proxy project: %v", p.Name)))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func proxyManifestHead(ctx context.Context, w http.ResponseWriter, ctl proxy.Controller, _ *proModels.Project, art lib.ArtifactInfo, remote proxy.RemoteInterface) error {
	exist, desc, err := ctl.HeadManifest(ctx, art, remote)
	if err != nil {
		return err
	}
	if !exist || desc == nil {
		return errors.NotFoundError(fmt.Errorf("the tag %v:%v is not found", art.Repository, art.Tag))
	}
	// Ensure the tag in the proxy cache after the HEAD, bounded by the global
	// proxy-cache concurrency limit and an overall deadline so this retry loop
	// can neither accumulate without bound under load nor run unbounded when
	// EnsureTag keeps failing.
	dgst := string(desc.Digest)
	proxy.GoCacheFill("ensure-tag:"+art.Repository, func() {
		bCtx, cancel := context.WithTimeout(orm.Context(), time.Duration(ensureTagMaxRetry)*ensureTagInterval)
		defer cancel()
		ensureTagWithRetry(bCtx, ctl, art, dgst)
	})

	w.Header().Set(contentType, desc.MediaType)
	w.Header().Set(contentLength, fmt.Sprintf("%v", desc.Size))
	w.Header().Set(dockerContentDigest, string(desc.Digest))
	w.Header().Set(etag, string(desc.Digest))
	return nil
}

// tagEnsurer is the subset of proxy.Controller used by ensureTagWithRetry.
type tagEnsurer interface {
	EnsureTag(ctx context.Context, art lib.ArtifactInfo, tagName string) error
}

// ensureTagWithRetry retries EnsureTag until it succeeds, the context is done,
// or the retry budget (ensureTagMaxRetry) is exhausted. It is context-aware, so
// it stops promptly on cancellation/deadline instead of always sleeping the
// full interval.
//
// Background: after docker 20.10 or containerd, the client HEADs the tag first
// and then GETs the image by digest; the GET is what associates the tag with
// the digest, so we retry to keep the proxy-cache tag up to date.
func ensureTagWithRetry(ctx context.Context, te tagEnsurer, art lib.ArtifactInfo, digest string) {
	bArt := lib.ArtifactInfo{ProjectName: art.ProjectName, Repository: art.Repository, Digest: digest}
	for range ensureTagMaxRetry {
		if ctx.Err() != nil {
			return
		}

		timer := time.NewTimer(ensureTagInterval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return
		case <-timer.C:
		}
		err := te.EnsureTag(ctx, bArt, art.Tag)
		if err == nil {
			return
		}
		log.Debugf("Failed to ensure tag %+v , error %v", art, err)
	}
}

func ProxyReferrerMiddleware() func(http.Handler) http.Handler {
	return middleware.New(func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		ctx := r.Context()
		art := lib.GetArtifactInfo(ctx)
		p, err := project.Ctl.GetByName(ctx, art.ProjectName, project.Metadata(true))
		if err != nil {
			httpLib.SendError(w, err)
			return
		}
		if !p.IsProxy() {
			next.ServeHTTP(w, r)
			return
		}

		if !p.ProxyReferrerAPI() {
			log.Debug("the proxy referrer API is not enabled for current project, fallback to local registry")
			next.ServeHTTP(w, r)
			return
		}

		// Apply repository filter: if proxy_cache_filter_pattern is set, the repository must match
		if err := checkRepositoryFilter(p, art); err != nil {
			httpLib.SendError(w, err)
			return
		}

		log.Debug("current project is a harbor proxy cache project, will proxy the referrer API to the upstream")
		remote, err := proxy.NewRemoteHelper(r.Context(), p.RegistryID, proxy.WithSpeed(p.ProxyCacheSpeed()))
		if err != nil {
			// NewRemoteHelper refuses unhealthy registries
			serveReferrersWithoutUpstream(w, r, next, art, err)
			return
		}
		if err := proxyReferrerGet(r, w, art, remote, p.RegistryID); err != nil {
			serveReferrersWithoutUpstream(w, r, next, art, err)
		}
	})
}

// serveReferrersWithoutUpstream answers after an upstream failure. The local registry knows only a part of the
// referrers, and clients read a list without the upstream ones as an unsigned image, so it answers only when the
// upstream has no usable referrers API. Harbor's own SBOM push asks for the referrers too and must not fail.
func serveReferrersWithoutUpstream(w http.ResponseWriter, r *http.Request, next http.Handler, art lib.ArtifactInfo, upstreamErr error) {
	ctx := r.Context()
	unavailable := referrersUnavailable(upstreamErr)
	// sent as 503: after a 401 clients log in to Harbor again, after a 404 they take the image as unsigned
	refused := upstreamRefused(upstreamErr)
	if (unavailable || refused || errors.IsRateLimitError(upstreamErr)) && !isProxySession(ctx, art.ProjectName) {
		if (unavailable || refused) && serveCachedReferrers(w, r, art, upstreamErr) == nil {
			return
		}
		switch {
		case unavailable:
			httpLib.SendError(w, errors.ServiceUnavailableError(upstreamErr))
		case refused:
			sendUpstreamRefused(w, fmt.Sprintf("referrers of %s@%s", art.Repository, art.Reference), upstreamErr, false)
		default:
			httpLib.SendError(w, errors.New("too many requests to upstream registry").
				WithCode(errors.RateLimitCode).WithRetryAfter(errors.RetryAfter(upstreamErr)))
		}
		return
	}
	log.Errorf("failed to proxy the referrer API to upstream, error %v, fallback to local registry", upstreamErr)
	next.ServeHTTP(w, r)
}

// referrersUnavailable tells a failed upstream from one that answers, but has no usable referrers API:
// some registries answer 400, 405 or 501 instead of 404, or 200 with nothing or something that is no index.
func referrersUnavailable(err error) bool {
	if errors.ErrCode(err) != errors.GeneralCode {
		return false
	}
	var answer *errors.Error
	if errors.As(err, &answer) && answer.UpstreamStatus != 0 {
		return answer.UpstreamStatus >= http.StatusInternalServerError && answer.UpstreamStatus != http.StatusNotImplemented
	}
	if err == io.EOF { // an empty body, a dropped connection comes wrapped in a url.Error
		return false
	}
	var badSyntax *json.SyntaxError
	var badType *json.UnmarshalTypeError
	return !errors.As(err, &badSyntax) && !errors.As(err, &badType)
}

// referrerCache defines the cache structure for referrer index
type referrerCache struct {
	Content []byte              `json:"content"`
	Header  map[string][]string `json:"header"`
	SavedAt time.Time           `json:"saved_at"`
}

// writeProxyHeaders writes proxy-allowed headers from headerMap to response writer
func writeProxyHeaders(w http.ResponseWriter, headerMap map[string][]string) {
	for k, v := range headerMap {
		if slices.Contains(proxyHeaderNames, k) {
			for _, hv := range v {
				w.Header().Add(k, hv)
			}
		}
	}
}

// referrerCacheKey generates cache key for referrer index
func referrerCacheKey(requestURI string) string {
	return fmt.Sprintf("{referrer_cache}:%s", requestURI)
}

// hasNextLink checks whether the Link header in headerMap contains a rel="next" entry,
// indicating that there are more pages of results from the upstream.
func hasNextLink(headerMap map[string][]string) bool {
	linkValues, ok := headerMap[link]
	if !ok || len(linkValues) == 0 {
		return false
	}
	for _, lv := range linkValues {
		links := lib.ParseLinks(lv)
		for _, l := range links {
			if l.Rel == "next" {
				return true
			}
		}
	}
	return false
}

// rewritePaginationLinks rewrites any Link pagination headers to reference the local Harbor proxy-cache path instead of the upstream remote path.
func rewritePaginationLinks(headerMap map[string][]string, art lib.ArtifactInfo) {
	linkValues, ok := headerMap[link]
	if !ok || len(linkValues) == 0 {
		return
	}

	remoteRepo := proxy.GetRemoteRepo(art)
	localRepo := art.Repository

	remotePathPrefix := "/v2/" + remoteRepo + "/referrers/"
	localPathPrefix := "/v2/" + localRepo + "/referrers/"

	var rewrittenLinkValues []string
	for _, lv := range linkValues {
		links := lib.ParseLinks(lv)
		for _, l := range links {
			u, err := url.Parse(l.URL)
			if err != nil {
				log.Warningf("failed to parse pagination link URL %s: %v", l.URL, err)
				continue
			}
			// Rewrite the path prefix and clear scheme/host to ensure a relative Link
			if strings.HasPrefix(u.Path, remotePathPrefix) {
				u.Path = localPathPrefix + strings.TrimPrefix(u.Path, remotePathPrefix)
				u.Scheme = ""
				u.Host = ""
				l.URL = u.String()
			}
		}
		rewrittenLinkValues = append(rewrittenLinkValues, links.String())
	}
	headerMap[link] = rewrittenLinkValues
}

// getLocalReferrers queries the local accessory table for accessories with source "local"
// and builds OCI descriptors from the corresponding artifacts.
func getLocalReferrers(ctx context.Context, art lib.ArtifactInfo, artifactType string) []ocispec.Descriptor {
	query := q.New(q.KeyWords{
		"SubjectArtifactDigest": art.Reference,
		"SubjectArtifactRepo":   art.Repository,
		"Source":                accModel.TypeLocalReferrer,
	})
	accs, err := accessory.Mgr.List(ctx, query)
	if err != nil {
		log.Warningf("failed to list local accessories for %s@%s: %v", art.Repository, art.Reference, err)
		return nil
	}
	if len(accs) == 0 {
		return nil
	}

	var descs []ocispec.Descriptor
	for _, acc := range accs {
		accData := acc.GetData()
		accArt, err := pkg.ArtifactMgr.GetByDigest(ctx, art.Repository, accData.Digest)
		if err != nil {
			log.Warningf("failed to get artifact for local accessory %s: %v", accData.Digest, err)
			continue
		}
		if artifactType != "" && accArt.ArtifactType != artifactType {
			continue
		}
		// accArt.Size includes the layers, the descriptor needs the size of the manifest alone
		mani, _, err := pkgRegistry.Cli.PullManifest(art.Repository, accArt.Digest)
		if err != nil {
			log.Warningf("failed to pull manifest of local accessory %s: %v", accArt.Digest, err)
			continue
		}
		_, payload, err := mani.Payload()
		if err != nil {
			log.Warningf("failed to read manifest of local accessory %s: %v", accArt.Digest, err)
			continue
		}
		desc := ocispec.Descriptor{
			MediaType:    accArt.ManifestMediaType,
			Size:         int64(len(payload)),
			Digest:       digest.Digest(accArt.Digest),
			Annotations:  accArt.Annotations,
			ArtifactType: accArt.ArtifactType,
		}
		descs = append(descs, desc)
	}
	return descs
}

// listReferrersByTag reads the OCI fallback tag from the upstream, by the spec no valid image index there means no referrers.
func listReferrersByTag(remote proxy.RemoteInterface, upstream string, art lib.ArtifactInfo, artifactType string) (*ocispec.Index, error) {
	subject, err := digest.Parse(art.Reference)
	if err != nil {
		return nil, errors.BadRequestError(err)
	}
	encoded := subject.Encoded()
	tag := fmt.Sprintf("%s-%s", subject.Algorithm(), encoded[:min(len(encoded), 64)]) // the spec limits the part to 64 characters

	index := &ocispec.Index{MediaType: ocispec.MediaTypeImageIndex, Manifests: []ocispec.Descriptor{}}
	index.SchemaVersion = 2

	mani, _, err := remote.Manifest(proxy.GetRemoteRepo(art), tag)
	if errors.IsNotFoundErr(err) {
		return index, nil
	}
	var tagged ocispec.Index
	if err == nil {
		tagged, err = parseImageIndex(mani)
	}
	var invalid *pkgRegistry.InvalidManifestError
	if errors.As(err, &invalid) {
		log.Warningf("referrers tag %q of upstream %q is not a valid image index, media type %q", tag, upstream, invalid.MediaType)
		return index, nil
	}
	if err != nil {
		return nil, err
	}
	for _, desc := range tagged.Manifests {
		if artifactType == "" || desc.ArtifactType == artifactType {
			index.Manifests = append(index.Manifests, desc)
		}
	}
	return index, nil
}

func parseImageIndex(mani distribution.Manifest) (ocispec.Index, error) {
	var index ocispec.Index
	mediaType, payload, err := mani.Payload()
	if err != nil {
		return index, err
	}
	if mediaType != ocispec.MediaTypeImageIndex {
		err = fmt.Errorf("not an image index")
	} else {
		err = json.Unmarshal(payload, &index)
	}
	if err != nil {
		return index, &pkgRegistry.InvalidManifestError{MediaType: mediaType, Err: err}
	}
	return index, nil
}

// serveCachedReferrers answers with the last list from the upstream and the referrers Harbor stores itself now.
// It logs why and how old the upstream list is.
func serveCachedReferrers(w http.ResponseWriter, r *http.Request, art lib.ArtifactInfo, upstreamErr error) error {
	c := libCache.Default()
	if c == nil {
		return fmt.Errorf("the global cache is not initialized")
	}
	key := referrerCacheKey(r.URL.RequestURI())
	cachedContent := referrerCache{}
	err := c.Fetch(r.Context(), key, &cachedContent)
	if err != nil {
		log.Debugf("failed to get referrer index from cache, key: %s, error: %v", key, err)
		return fmt.Errorf("failed to get referrer index from cache")
	}
	if len(cachedContent.Content) == 0 {
		log.Debugf("no cached referrer index found in cache, key: %s", key)
		return fmt.Errorf("the upstream registry is unhealthy or no cached referrer index found")
	}
	var index ocispec.Index
	if err := json.Unmarshal(cachedContent.Content, &index); err != nil {
		return fmt.Errorf("failed to read the cached referrer index: %w", err)
	}

	age := "unknown" // entries of older versions have no time
	if !cachedContent.SavedAt.IsZero() {
		age = time.Since(cachedContent.SavedAt).Round(time.Second).String()
	}
	log.Warningf("serving the cached referrers of %s@%s, age %s, as the upstream failed: %v", art.Repository, art.Reference, age, upstreamErr)
	return writeReferrers(w, r, art, &index, cachedContent.Header)
}

func proxyReferrerGet(r *http.Request, w http.ResponseWriter, art lib.ArtifactInfo, remote proxy.RemoteInterface, registryID int64) error {
	c := libCache.Default()
	if c == nil {
		return fmt.Errorf("the global cache is not initialized")
	}
	ctx := r.Context()
	// get registry status
	reg, err := registry.Ctl.Get(ctx, registryID)
	if err != nil {
		return err
	}
	// URL carries the default-project rewrite; RequestURI is the raw client path
	key := referrerCacheKey(r.URL.RequestURI())
	if reg.Status != model.Healthy {
		return errors.New("the upstream registry is unhealthy")
	}

	index, headerMap, err := remote.ListReferrers(proxy.GetRemoteRepo(art), art.Reference, r.URL.RawQuery)
	// a 404 means the upstream has no referrers API
	if errors.IsNotFoundErr(err) {
		headerMap = map[string][]string{contentType: {ocispec.MediaTypeImageIndex}}
		index, err = listReferrersByTag(remote, reg.Name, art, r.URL.Query().Get("artifactType"))
	}
	if err != nil {
		return err
	}

	// Rewrite upstream pagination links before caching or writing headers
	rewritePaginationLinks(headerMap, art)

	// only the upstream part is cached, the referrers Harbor stores itself are read for each answer
	b, err := json.Marshal(index)
	if err != nil {
		return err
	}
	cacheContent := referrerCache{
		Content: b,
		Header:  headerMap,
		SavedAt: time.Now(),
	}
	log.Debugf("save referrer index to cache, key: %s", key)
	if err := c.Save(ctx, key, cacheContent, referrerCacheTTL); err != nil {
		log.Warningf("failed to save referrer index to cache, key: %s, error: %v", key, err)
	}

	log.Debugf("current headers from upstream registry: %v", headerMap)
	return writeReferrers(w, r, art, index, headerMap)
}

// writeReferrers answers with a list from the upstream, and on its last page also with the referrers Harbor stores itself.
func writeReferrers(w http.ResponseWriter, r *http.Request, art lib.ArtifactInfo, index *ocispec.Index, headerMap map[string][]string) error {
	total := len(index.Manifests) // if the upstream sends no total
	if values := headerMap[xTotalCount]; len(values) > 0 {
		if n, err := strconv.Atoi(values[0]); err == nil {
			total = n
		}
	}
	if !hasNextLink(headerMap) {
		for _, desc := range getLocalReferrers(r.Context(), art, r.URL.Query().Get("artifactType")) {
			// lists cached by older versions hold them already
			if slices.ContainsFunc(index.Manifests, func(d ocispec.Descriptor) bool { return d.Digest == desc.Digest }) {
				continue
			}
			index.Manifests = append(index.Manifests, desc)
			total++
		}
	}

	// Marshal before touching the response so we can still return an error on failure.
	b, err := json.Marshal(index)
	if err != nil {
		return err
	}
	writeProxyHeaders(w, headerMap)
	w.Header().Set(xTotalCount, strconv.Itoa(total))
	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(b); err != nil {
		// just log the error, as the response has already been committed
		log.Errorf("failed to write response body, %v", err)
	}
	return nil
}
