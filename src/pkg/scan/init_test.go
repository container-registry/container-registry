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

package scan

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/q"
	"github.com/goharbor/harbor/src/pkg/scan/dao/scanner"
	"github.com/goharbor/harbor/src/testing/mock"
	mocks "github.com/goharbor/harbor/src/testing/pkg/scan/scanner"
)

func TestEnsureScanners(t *testing.T) {

	t.Run("Should do nothing when list of wanted scanners is empty", func(t *testing.T) {
		err := EnsureScanners(context.TODO(), []scanner.Registration{})
		assert.NoError(t, err)
	})

	t.Run("Should return error when listing scanners fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"name__in": []string{"scanner"},
			},
		}).Return(nil, errors.New("DB error"))

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "scanner", URL: "http://scanner:8080"},
		})

		assert.EqualError(t, err, "listing scanners: DB error")
		mgr.AssertExpectations(t)
	})

	t.Run("Should create only non-existing scanners", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"name__in": []string{
					"trivy",
				},
			},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "http://trivy:8080"},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("Create", mock.Anything, &scanner.Registration{
			Name: "trivy",
			URL:  "http://trivy:8080",
		}).Return("uuid-trivy", nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "trivy", URL: "http://trivy:8080"},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should update scanners", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"name__in": []string{
					"trivy",
				},
			},
		}).Return([]*scanner.Registration{
			{Name: "trivy", URL: "http://trivy:8080"},
		}, nil)
		mgr.On("Update", mock.Anything, &scanner.Registration{
			Name: "trivy",
			URL:  "http://trivy:8443",
		}).Return(nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "trivy", URL: "http://trivy:8443"},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should not update scanners when URL only differs in host case", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"name__in": []string{
					"trivy",
				},
			},
		}).Return([]*scanner.Registration{
			{Name: "trivy", URL: "http://trivy:8080"},
		}, nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "trivy", URL: "http://TRIVY:8080"},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

}

func TestEnsureDefaultScanner(t *testing.T) {

	t.Run("Should return error when getting default scanner fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(nil, errors.New("DB error"))

		err := EnsureDefaultScanner(context.TODO(), "trivy", false)
		assert.EqualError(t, err, "getting default scanner: DB error")
		mgr.AssertExpectations(t)
	})

	t.Run("Should do nothing when the default scanner is already set", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(&scanner.Registration{
			Name: "trivy",
		}, nil)

		err := EnsureDefaultScanner(context.TODO(), "trivy", false)
		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should return error when listing scanners fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(nil, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "trivy"},
		}).Return(nil, errors.New("DB error"))

		err := EnsureDefaultScanner(context.TODO(), "trivy", false)
		assert.EqualError(t, err, "listing scanners: DB error")
		mgr.AssertExpectations(t)
	})

	t.Run("Should return error when listing scanners returns unexpected scanners count", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(nil, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "trivy"},
		}).Return([]*scanner.Registration{
			{Name: "trivy"},
			{Name: "trivy"},
		}, nil)

		err := EnsureDefaultScanner(context.TODO(), "trivy", false)
		assert.EqualError(t, err, "expected only one scanner with name trivy but got 2")
		mgr.AssertExpectations(t)
	})

	t.Run("Should set the default scanner when it is not set", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(nil, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "trivy"},
		}).Return([]*scanner.Registration{
			{
				Name: "trivy",
				UUID: "trivy-uuid",
				URL:  "http://trivy:8080",
			},
		}, nil)
		mgr.On("SetAsDefault", mock.Anything, "trivy-uuid").Return(nil)

		err := EnsureDefaultScanner(context.TODO(), "trivy", false)
		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should return error when setting the default scanner fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(nil, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "trivy"},
		}).Return([]*scanner.Registration{
			{
				Name: "trivy",
				UUID: "trivy-uuid",
				URL:  "http://trivy:8080",
			},
		}, nil)
		mgr.On("SetAsDefault", mock.Anything, "trivy-uuid").Return(errors.New("DB error"))

		err := EnsureDefaultScanner(context.TODO(), "trivy", false)
		assert.EqualError(t, err, "setting trivy as default scanner: DB error")
		mgr.AssertExpectations(t)
	})

}

func TestEnsureScannersAdoptsAndSyncs(t *testing.T) {

	t.Run("Should adopt a registration with the same URL and another name", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NeuVector"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "https://nv-adapter:9443"},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "nv by hand", URL: "https://nv-adapter:9443"},
		}, nil)
		mgr.On("Update", mock.Anything, &scanner.Registration{
			UUID:             "uuid-nv",
			Name:             "NeuVector",
			URL:              "https://nv-adapter:9443",
			Auth:             "Basic",
			AccessCredential: "user:pass",
			SkipCertVerify:   true,
			Immutable:        true,
		}).Return(nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{{
			Name:             "NeuVector",
			URL:              "https://nv-adapter:9443/",
			Auth:             "Basic",
			AccessCredential: "user:pass",
			SkipCertVerify:   true,
			Immutable:        true,
		}})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should sync a changed credential", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NeuVector"}},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv-adapter:9443", Auth: "Basic", AccessCredential: "user:old", Immutable: true},
		}, nil)
		mgr.On("Update", mock.Anything, &scanner.Registration{
			UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv-adapter:9443", Auth: "Basic", AccessCredential: "user:new", Immutable: true,
		}).Return(nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NeuVector", URL: "https://nv-adapter:9443", Auth: "Basic", AccessCredential: "user:new", Immutable: true},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should not update an unchanged registration", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NeuVector"}},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv-adapter:9443", Auth: "Basic", AccessCredential: "user:pass", Immutable: true},
		}, nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NeuVector", URL: "https://nv-adapter:9443", Auth: "Basic", AccessCredential: "user:pass", Immutable: true},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})
}

func TestEnsureDefaultScannerOverride(t *testing.T) {

	t.Run("Should replace another default when overriding", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(&scanner.Registration{Name: "Trivy"}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "NeuVector"},
		}).Return([]*scanner.Registration{{Name: "NeuVector", UUID: "uuid-nv"}}, nil)
		mgr.On("SetAsDefault", mock.Anything, "uuid-nv").Return(nil)

		assert.NoError(t, EnsureDefaultScanner(context.TODO(), "NeuVector", true))
		mgr.AssertExpectations(t)
	})

	t.Run("Should do nothing when the wanted scanner is already default", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("GetDefault", mock.Anything).Return(&scanner.Registration{Name: "NeuVector"}, nil)

		assert.NoError(t, EnsureDefaultScanner(context.TODO(), "NeuVector", true))
		mgr.AssertExpectations(t)
	})
}

func TestEnsureScannersRenameAndConflicts(t *testing.T) {

	t.Run("Should keep the UUID when the configured name changes", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NV"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "https://nv-adapter:9443/endpoint"},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv-adapter:9443/endpoint", Immutable: true},
		}, nil)
		mgr.On("Update", mock.Anything, &scanner.Registration{
			UUID: "uuid-nv", Name: "NV", URL: "https://nv-adapter:9443/endpoint", Immutable: true,
		}).Return(nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NV", URL: "https://nv-adapter:9443/endpoint", Immutable: true},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
		mgr.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mgr.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Should refuse a URL another wanted scanner holds", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		// B holds the URL but appeared after the name lookup, so it was not moved first.
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"A", "B"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "http://shared:8080"},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-b", Name: "B", URL: "http://shared:8080"},
		}, nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "A", URL: "http://shared:8080"},
			{Name: "B", URL: "http://other:8080"},
		})

		assert.EqualError(t, err, "scanner A: url http://shared:8080 is registered to scanner B")
		mgr.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Should move an existing entry off a URL before another entry claims it", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"B", "A"}},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-a", Name: "A", URL: "http://x:8080"},
		}, nil)
		updateA := mgr.On("Update", mock.Anything, &scanner.Registration{
			UUID: "uuid-a", Name: "A", URL: "http://y:8080",
		}).Return(nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "http://x:8080"},
		}).Return([]*scanner.Registration{}, nil).NotBefore(updateA)
		mgr.On("Create", mock.Anything, &scanner.Registration{Name: "B", URL: "http://x:8080"}).Return("uuid-b", nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "B", URL: "http://x:8080"},
			{Name: "A", URL: "http://y:8080"},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should sync the registration another replica created first", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NeuVector"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "https://nv:9443"},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("Create", mock.Anything, mock.Anything).Return("", errors.New("conflict"))
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "NeuVector"},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv:9443", Immutable: true},
		}, nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NeuVector", URL: "https://nv:9443", Immutable: true},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should adopt a registration created concurrently with the wanted name", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NeuVector"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "https://nv:9443"},
		}).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv:9443", Immutable: true},
		}, nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NeuVector", URL: "https://nv:9443", Immutable: true},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
		mgr.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Should adopt the URL holder when the create conflicts on the URL", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		urlQuery := &q.Query{Keywords: map[string]any{"url": "https://nv:9443"}}
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NV"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, urlQuery).Return([]*scanner.Registration{}, nil).Once()
		mgr.On("Create", mock.Anything, mock.Anything).Return("", errors.New("conflict"))
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "NV"},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, urlQuery).Return([]*scanner.Registration{
			{UUID: "uuid-nv", Name: "NeuVector", URL: "https://nv:9443", Immutable: true},
		}, nil).Once()
		mgr.On("Update", mock.Anything, &scanner.Registration{
			UUID: "uuid-nv", Name: "NV", URL: "https://nv:9443", Immutable: true,
		}).Return(nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NV", URL: "https://nv:9443", Immutable: true},
		})

		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should report the create error when nothing was created", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name__in": []string{"NeuVector"}},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"url": "https://nv:9443"},
		}).Return([]*scanner.Registration{}, nil)
		mgr.On("Create", mock.Anything, mock.Anything).Return("", errors.New("DB error"))
		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{"name": "NeuVector"},
		}).Return([]*scanner.Registration{}, nil)

		err := EnsureScanners(context.TODO(), []scanner.Registration{
			{Name: "NeuVector", URL: "https://nv:9443"},
		})

		assert.EqualError(t, err, "creating registration NeuVector at https://nv:9443 failed: DB error")
	})
}

func TestReleaseImmutableScanners(t *testing.T) {
	immutableQuery := &q.Query{Keywords: map[string]any{"immutable": true}}

	t.Run("Should return error when listing scanners fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, immutableQuery).Return(nil, errors.New("DB error"))

		err := ReleaseImmutableScanners(context.TODO(), []string{"Trivy"})
		assert.EqualError(t, err, "listing scanners: DB error")
		mgr.AssertExpectations(t)
	})

	t.Run("Should make only registrations that are not kept editable", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, immutableQuery).Return([]*scanner.Registration{
			{Name: "Trivy", UUID: "uuid-trivy", Immutable: true},
			{Name: "NeuVector", UUID: "uuid-nv", Immutable: true},
			{Name: "Old", UUID: "uuid-old", Immutable: true},
		}, nil)
		mgr.On("Release", mock.Anything, "uuid-old").Return(nil)

		err := ReleaseImmutableScanners(context.TODO(), []string{"Trivy", "NeuVector"})
		assert.NoError(t, err)
		mgr.AssertExpectations(t)
		mgr.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mgr.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Should return error when the release fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, immutableQuery).Return([]*scanner.Registration{
			{Name: "Old", UUID: "uuid-old", Immutable: true},
		}, nil)
		mgr.On("Release", mock.Anything, "uuid-old").Return(errors.New("DB error"))

		err := ReleaseImmutableScanners(context.TODO(), nil)
		assert.EqualError(t, err, "releasing scanner Old: DB error")
	})
}

func TestRemoveImmutableScanners(t *testing.T) {

	t.Run("Should do nothing when list of names is empty", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		err := RemoveImmutableScanners(context.TODO(), []string{})
		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should return error when listing scanners fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"immutable": true,
				"name__in":  []string{"scanner"},
			},
		}).Return(nil, errors.New("DB error"))

		err := RemoveImmutableScanners(context.TODO(), []string{"scanner"})
		assert.EqualError(t, err, "listing scanners: DB error")
		mgr.AssertExpectations(t)
	})

	t.Run("Should delete multiple scanners", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		registrations := []*scanner.Registration{
			{
				Name: "scanner-1",
				UUID: "uuid-1",
				URL:  "http://scanner-1",
			},
			{
				Name: "scanner-2",
				UUID: "uuid-2",
				URL:  "http://scanner-2",
			}}

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"immutable": true,
				"name__in": []string{
					"scanner-1",
					"scanner-2",
				},
			},
		}).Return(registrations, nil)
		mgr.On("Delete", mock.Anything, "uuid-1").Return(nil)
		mgr.On("Delete", mock.Anything, "uuid-2").Return(nil)

		err := RemoveImmutableScanners(context.TODO(), []string{
			"scanner-1",
			"scanner-2",
		})
		assert.NoError(t, err)
		mgr.AssertExpectations(t)
	})

	t.Run("Should return error when deleting any scanner fails", func(t *testing.T) {
		mgr := &mocks.Manager{}
		scannerManager = mgr

		registrations := []*scanner.Registration{
			{
				Name: "scanner-1",
				UUID: "uuid-1",
				URL:  "http://scanner-1",
			},
			{
				Name: "scanner-2",
				UUID: "uuid-2",
				URL:  "http://scanner-2",
			}}

		mgr.On("List", mock.Anything, &q.Query{
			Keywords: map[string]any{
				"immutable": true,
				"name__in": []string{
					"scanner-1",
					"scanner-2",
				},
			},
		}).Return(registrations, nil)
		mgr.On("Delete", mock.Anything, "uuid-1").Return(nil)
		mgr.On("Delete", mock.Anything, "uuid-2").Return(errors.New("DB error"))

		err := RemoveImmutableScanners(context.TODO(), []string{
			"scanner-1",
			"scanner-2",
		})
		assert.EqualError(t, err, "deleting scanner: uuid-2: DB error")
		mgr.AssertExpectations(t)
	})

}
