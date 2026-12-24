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
import { Component } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { AppConfigService } from '../../../services/app-config.service';

export const RELEASES_URL =
    'https://github.com/container-registry/container-registry/releases';
export const DOCS_URL = 'https://container-registry.com/docs/';
// Filled by the release process, shipped with the portal image; v busts the cache after an upgrade.
export const SUMMARY_PATH = 'whats-new.md';

// harbor_version is "<release>-<8 char commit>", e.g. v2.16.2-1a2b3c4d.
export function releaseTag(harborVersion: string): string {
    const match = /^v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)-[0-9a-f]{8}$/.exec(
        harborVersion || ''
    );
    return match ? `v${match[1]}` : '';
}

export function docsUrl(harborVersion: string): string {
    const match = /^v?(\d+\.\d+)\./.exec(harborVersion || '');
    return match ? `${DOCS_URL}${match[1]}/` : DOCS_URL;
}

@Component({
    selector: 'whats-new',
    templateUrl: 'whats-new.component.html',
    styleUrls: ['whats-new.component.scss'],
})
export class WhatsNewComponent {
    opened = false;
    loaded = false;
    summary = '';

    constructor(
        private http: HttpClient,
        private appConfigService: AppConfigService
    ) {}

    get version(): string {
        return this.appConfigService.getConfig()?.harbor_version || '';
    }

    get releaseUrl(): string {
        const tag = releaseTag(this.version);
        return tag ? `${RELEASES_URL}/tag/${tag}` : RELEASES_URL;
    }

    open(): void {
        this.opened = true;
        if (this.loaded) {
            return;
        }
        this.http
            .get(SUMMARY_PATH, {
                params: { v: this.version },
                responseType: 'text',
            })
            .subscribe({
                next: text => {
                    this.summary = text.replace(/<!--[\s\S]*?-->/g, '').trim();
                    this.loaded = true;
                },
                error: () => (this.loaded = true),
            });
    }
}
