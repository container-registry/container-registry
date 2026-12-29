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
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	commonhttp "github.com/goharbor/harbor/src/common/http"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/spool"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

const maxRedirects = 10

// client talks to one chart repository and to the hosts its index names.
type client struct {
	base      *url.URL
	http      *http.Client
	transport http.RoundTripper // without the login
	public    bool              // of a repository that a client names, not the admin
}

func newClient(registry *model.Registry) (*client, error) {
	base, err := url.Parse(strings.TrimSuffix(registry.URL, "/"))
	if err != nil {
		return nil, errors.New("the URL of the chart repository cannot be parsed")
	}
	transport, err := commonhttp.NewEndpointTransport(registry.URL,
		commonhttp.WithInsecure(registry.Insecure), commonhttp.WithCACert(registry.CACertificate))
	if err != nil {
		return nil, err
	}
	plain := transport
	if c := registry.Credential; c != nil && (c.AccessKey != "" || c.AccessSecret != "") {
		transport = &endpointLogin{next: transport, base: base, user: c.AccessKey, password: c.AccessSecret}
	}
	// no timeout here: it would also cut a slow download, so each call sets its own through ctx
	return &client{base: base, transport: plain, http: &http.Client{Transport: transport, CheckRedirect: checkRedirect}}, nil
}

// origin names the chart repository by host and path. An OCI name cannot hold a port.
func (c *client) origin() string {
	return model.ChartRepositoryName(c.base)
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	if via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("%s redirects from https to %s", via[len(via)-1].URL.Host, req.URL.Scheme)
	}
	return nil
}

// endpointLogin sends the login to the endpoint only. It works below the
// redirects, so a redirect to another host does not take it along.
type endpointLogin struct {
	next           http.RoundTripper
	base           *url.URL
	user, password string
}

func (l *endpointLogin) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme == l.base.Scheme && strings.EqualFold(req.URL.Host, l.base.Host) {
		req = req.Clone(req.Context())
		req.SetBasicAuth(l.user, l.password)
	}
	return l.next.RoundTrip(req)
}

// errWebPage is how many sites answer any path.
var errWebPage = errors.New("index.yaml is a web page")

// statusError is an answer other than the wanted one.
type statusError struct {
	url    string
	status int
}

func (e *statusError) Error() string { return fmt.Sprintf("%s answered %d", e.url, e.status) }

// withoutQuery is for texts: a query or user info may hold a secret.
func withoutQuery(u *url.URL) string {
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}).String()
}

func (e *statusError) missing() bool {
	return e.status == http.StatusNotFound || e.status == http.StatusGone
}

// hideQuery cuts the address in an error of net/http: a redirect may lead to a signed one.
func hideQuery(err error) error {
	var e *url.Error
	if errors.As(err, &e) {
		if u, parseErr := url.Parse(e.URL); parseErr == nil {
			e.URL = withoutQuery(u)
		} else {
			e.URL = ""
		}
	}
	return err
}

// refused reports whether upstream answered that there is nothing for this login, as opposed to a failure that may pass.
func refused(err error) bool {
	var e *statusError
	if !errors.As(err, &e) {
		return false
	}
	switch e.status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
		return true
	}
	return false
}

// get returns an answer of 200, or of 304 if header asks for one. The caller closes its body.
func (c *client) get(ctx context.Context, target *url.URL, header http.Header) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	for name, values := range header {
		req.Header[name] = values
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, hideQuery(err)
	}
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNotModified && conditional(header) {
		return resp, nil
	}
	resp.Body.Close()
	err = &statusError{url: withoutQuery(target), status: resp.StatusCode}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, liberrors.New(err).WithCode(liberrors.RateLimitCode).WithRetryAfter(resp.Header.Get("Retry-After"))
	}
	return nil, err
}

func conditional(header http.Header) bool {
	return header.Get("If-None-Match") != "" || header.Get("If-Modified-Since") != ""
}

// asStored keeps net/http from unpacking an archive that is sent with "Content-Encoding: gzip". Helm asks for no compression either.
var asStored = http.Header{"Accept-Encoding": {"identity"}}

// fetchIndex reads index.yaml. It returns nil if old is still current. The
// download goes to disk first, so that a slow upstream holds up nobody else.
func (c *client) fetchIndex(ctx context.Context, old *indexVersion, r *reading) (index, *indexVersion, error) {
	header := http.Header{}
	if old != nil && old.etag != "" {
		header.Set("If-None-Match", old.etag)
	}
	if old != nil && old.modified != "" {
		header.Set("If-Modified-Since", old.modified)
	}
	resp, err := c.get(ctx, c.base.JoinPath("index.yaml"), header)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, old, nil
	}
	limit := int64(maxIndexBytes)
	if c.public {
		limit = anyIndexBytes
	}
	body := bufio.NewReader(resp.Body)
	if head, _ := body.Peek(512); bytes.HasPrefix(bytes.TrimSpace(head), []byte("<")) {
		return nil, nil, errWebPage
	}
	content, err := spool.FromReader(body, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("index.yaml: %w", err)
	}
	defer content.Close()
	if err := r.start(ctx); err != nil {
		return nil, nil, err
	}
	raw, err := content.Open()
	if err != nil {
		return nil, nil, err
	}
	defer raw.Close()
	idx, err := parseIndex(raw, r.take)
	if err != nil {
		return nil, nil, err
	}
	return idx, &indexVersion{etag: resp.Header.Get("ETag"), modified: resp.Header.Get("Last-Modified")}, nil
}

// indexVersion holds what upstream needs to tell whether index.yaml changed.
type indexVersion struct{ etag, modified string }

const (
	indexTTL     = 5 * time.Minute
	indexRetry   = 30 * time.Second // after a failure
	indexTimeout = 25 * time.Second
	indexIdle    = time.Hour
	maxRetryWait = 15 * time.Minute // whatever Retry-After says
)

// resolve returns the address of a chart as Helm does: relative to the
// repository, whose query, as a token, goes along.
func (c *client) resolve(raw string) (*url.URL, error) {
	ref, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("index.yaml has an address that cannot be parsed")
	}
	if !ref.IsAbs() {
		base := c.base.JoinPath("/")
		ref = base.ResolveReference(ref)
		ref.RawQuery = c.base.RawQuery
	}
	if ref.Scheme != "http" && ref.Scheme != "https" {
		return nil, fmt.Errorf("index.yaml has an address with the scheme %.20q, which is not supported", ref.Scheme)
	}
	if c.public {
		if err := checkHTTPS(ref); err != nil {
			return nil, err
		}
	}
	return ref, nil
}
