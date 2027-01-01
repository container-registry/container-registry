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

package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/goharbor/harbor/src/server/v2.0/restapi/operations/systeminfo"
)

// stockFaviconPath is the stock Harbor icon the portal serves.
const stockFaviconPath = "/stock/favicon.ico"

// faviconSource returns the tab icon URL for the light or dark color scheme, or
// "" for the stock icon. It returns "" unless another file in this package sets it.
var faviconSource = func(context.Context, bool) string { return "" }

// GetFavicon redirects to the tab icon. The portal nginx sends /favicon.ico,
// /favicon-dark.ico and /apple-touch-icon.png here.
func (s *sysInfoAPI) GetFavicon(ctx context.Context, params systeminfo.GetFaviconParams) middleware.Responder {
	dark := params.Theme != nil && *params.Theme == "dark"
	return faviconRedirect(faviconSource(ctx, dark), params.HTTPRequest)
}

func faviconRedirect(iconURL string, req *http.Request) middleware.Responder {
	return middleware.ResponderFunc(func(w http.ResponseWriter, _ runtime.Producer) {
		// short, so a changed icon shows up within minutes
		w.Header().Set("Cache-Control", "public, max-age=300")
		switch {
		case iconURL == "":
			http.Redirect(w, req, stockFaviconPath, http.StatusFound)
		case isRedirectableIcon(iconURL):
			http.Redirect(w, req, iconURL, http.StatusFound)
		default:
			// e.g. a data URL, which browsers refuse as a redirect target
			http.NotFound(w, req)
		}
	})
}

// isRedirectableIcon accepts absolute http(s) URLs and same-origin paths such as
// /images/icon.svg, never protocol-relative or backslash forms that browsers
// would resolve to another host.
func isRedirectableIcon(u string) bool {
	if strings.ContainsAny(u, "\\\r\n") {
		return false
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		return true
	}
	return strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//")
}
