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
	"net/http"
	"net/url"

	"github.com/ProtonMail/go-crypto/openpgp/clearsign"
	"github.com/opencontainers/go-digest"

	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/spool"
)

// provenance returns the .prov file next to a chart, or nil if there is none
// that signs these bytes. A passing failure is an error: a manifest without the
// file would have another digest. Checking the signature is up to the client.
func (a *adapter) provenance(ctx context.Context, chart *url.URL, content digest.Digest) ([]byte, error) {
	target := *chart
	target.Path += ".prov"
	if chart.RawPath != "" {
		target.RawPath = chart.RawPath + ".prov"
	}
	resp, err := a.client.get(ctx, &target, nil)
	var status *statusError
	if errors.As(err, &status) && status.status >= 400 && status.status < 500 &&
		status.status != http.StatusTooManyRequests && status.status != http.StatusRequestTimeout {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := spool.ReadLimited(resp.Body, maxPieceBytes)
	if err != nil && !errors.Is(err, spool.ErrTooLarge) {
		return nil, err
	}
	block, _ := clearsign.Decode(raw)
	if block == nil || !bytes.Contains(block.Plaintext, []byte(content.String())) {
		log.Warningf("%s is left out: it does not sign the chart", withoutQuery(&target))
		return nil, nil
	}
	return raw, nil
}
