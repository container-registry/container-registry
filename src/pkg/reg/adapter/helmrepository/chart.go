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
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"helm.sh/helm/v4/pkg/chart/loader/archive"
	chart "helm.sh/helm/v4/pkg/chart/v2"
	"helm.sh/helm/v4/pkg/chart/v2/loader"

	"github.com/goharbor/harbor/src/lib/spool"
)

// readMetadata returns the chart metadata "helm push" takes as config. The
// whole archive is read, but only the files that hold metadata are kept.
func readMetadata(ctx context.Context, r io.Reader) (*chart.Metadata, error) {
	work := spool.NewWork(ctx, archive.MaxDecompressedChartSize)
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("the chart is no gzip archive: %w", err)
	}
	defer zr.Close()
	var files []*archive.BufferedFile
	tr := tar.NewReader(work.Reader(zr))
	for {
		hd, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		_, name, _ := strings.Cut(strings.ReplaceAll(hd.Name, `\`, "/"), "/")
		name = path.Clean(name)
		if hd.Typeflag != tar.TypeReg || name != "Chart.yaml" && name != "requirements.yaml" {
			continue
		}
		if len(files) == maxMetadataFiles {
			return nil, errors.New("the chart holds its metadata several times")
		}
		data, err := spool.ReadLimited(tr, maxPieceBytes)
		// Helm writes aliases out, so with them 2 KB become gigabytes
		if err == nil {
			err = spool.CheckYAML(data, spool.YAMLLimit{Bytes: maxPieceBytes, Values: maxPieceValues})
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		files = append(files, &archive.BufferedFile{Name: name, Data: []byte(strings.TrimPrefix(string(data), "\ufeff"))})
	}
	c, err := loader.LoadFiles(files)
	if err != nil {
		return nil, err
	}
	return c.Metadata, nil
}

const maxMetadataFiles = 4
