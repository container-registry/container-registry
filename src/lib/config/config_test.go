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

package config

import (
	"context"
	"testing"
)

func TestLoadAndUploadWithoutConfigManager(t *testing.T) {
	old := DefaultCfgManager
	t.Cleanup(func() { DefaultCfgManager = old })
	DefaultCfgManager = "missing-manager-for-test"

	if mgr := DefaultMgr(); mgr != nil {
		t.Fatalf("expected nil config manager, got %T", mgr)
	}
	if err := Load(context.Background()); err == nil {
		t.Fatal("expected Load to return an error when the config manager is nil")
	}
	if err := Upload(map[string]any{}); err == nil {
		t.Fatal("expected Upload to return an error when the config manager is nil")
	}
}
