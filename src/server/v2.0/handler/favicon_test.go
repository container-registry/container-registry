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
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/goharbor/harbor/src/server/v2.0/restapi/operations/systeminfo"
)

func getFavicon(t *testing.T, theme string, source func(context.Context, bool) string) *httptest.ResponseRecorder {
	t.Helper()
	old := faviconSource
	faviconSource = source
	t.Cleanup(func() { faviconSource = old })

	req := httptest.NewRequest(http.MethodGet, "/api/v2.0/branding/favicon", nil)
	params := systeminfo.GetFaviconParams{HTTPRequest: req}
	if theme != "" {
		params.Theme = &theme
	}
	rec := httptest.NewRecorder()
	(&sysInfoAPI{}).GetFavicon(context.Background(), params).WriteResponse(rec, nil)
	return rec
}

func TestGetFaviconDefaultsToStockIcon(t *testing.T) {
	for _, theme := range []string{"", "light", "dark"} {
		rec := getFavicon(t, theme, func(context.Context, bool) string { return "" })
		assert.Equal(t, http.StatusFound, rec.Code, theme)
		assert.Equal(t, stockFaviconPath, rec.Header().Get("Location"), theme)
		assert.Equal(t, "public, max-age=300", rec.Header().Get("Cache-Control"), theme)
	}
}

func TestGetFaviconPicksTheScheme(t *testing.T) {
	source := func(_ context.Context, dark bool) string {
		if dark {
			return "https://cdn.example.com/dark.svg"
		}
		return "https://cdn.example.com/light.svg"
	}
	for theme, want := range map[string]string{
		"":      "https://cdn.example.com/light.svg",
		"light": "https://cdn.example.com/light.svg",
		"dark":  "https://cdn.example.com/dark.svg",
	} {
		rec := getFavicon(t, theme, source)
		assert.Equal(t, http.StatusFound, rec.Code, theme)
		assert.Equal(t, want, rec.Header().Get("Location"), theme)
	}
}

func TestGetFaviconRedirectsToSameOriginPath(t *testing.T) {
	for _, icon := range []string{"/images/custom.svg", "HTTPS://cdn.example.com/Icon.PNG"} {
		rec := getFavicon(t, "", func(context.Context, bool) string { return icon })
		assert.Equal(t, http.StatusFound, rec.Code, icon)
		assert.Equal(t, icon, rec.Header().Get("Location"), icon)
	}
}

func TestGetFaviconRejectsUnsafeTargets(t *testing.T) {
	for _, icon := range []string{
		"javascript:alert(1)",
		"//evil.example.com/x.png",
		"/\\evil.example.com/x.png",
		"\\\\evil.example.com/x.png",
		"/x.svg\r\nSet-Cookie: a=1",
		"data:image/svg+xml;base64,PHN2Zy8+",
		"ftp://example.com/x.png",
		"relative/x.svg",
	} {
		rec := getFavicon(t, "", func(context.Context, bool) string { return icon })
		assert.Equal(t, http.StatusNotFound, rec.Code, icon)
		assert.Empty(t, rec.Header().Get("Location"), icon)
	}
}
