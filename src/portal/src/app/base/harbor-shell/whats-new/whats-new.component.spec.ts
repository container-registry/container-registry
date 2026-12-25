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
import { ComponentFixture, TestBed } from '@angular/core/testing';
import {
    HttpClientTestingModule,
    HttpTestingController,
} from '@angular/common/http/testing';
import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { TranslateModule } from '@ngx-translate/core';
import { AppConfigService } from '../../../services/app-config.service';
import {
    docsUrl,
    releaseTag,
    SUMMARY_PATH,
    WhatsNewComponent,
} from './whats-new.component';

describe('WhatsNewComponent', () => {
    let fixture: ComponentFixture<WhatsNewComponent>;
    let component: WhatsNewComponent;
    let http: HttpTestingController;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [HttpClientTestingModule, TranslateModule.forRoot()],
            declarations: [WhatsNewComponent],
            providers: [
                {
                    provide: AppConfigService,
                    useValue: {
                        getConfig: () => ({
                            harbor_version: 'v2.16.2-1a2b3c4d',
                        }),
                    },
                },
            ],
            schemas: [CUSTOM_ELEMENTS_SCHEMA],
        }).compileComponents();
        fixture = TestBed.createComponent(WhatsNewComponent);
        component = fixture.componentInstance;
        http = TestBed.inject(HttpTestingController);
    });

    afterEach(() => http.verify());

    it('maps the running version to its release tag', () => {
        expect(releaseTag('v2.16.2-1a2b3c4d')).toBe('v2.16.2');
        expect(releaseTag('2.17.0-beta.20261201-1a2b3c4d')).toBe(
            'v2.17.0-beta.20261201'
        );
        expect(releaseTag('v2.15.0')).toBe('v2.15.0');
        expect(releaseTag('v2.16.2-')).toBe('v2.16.2');
        expect(releaseTag('dev-unknown')).toBe('');
        expect(component.releaseUrl).toBe(
            'https://github.com/container-registry/container-registry/releases/tag/v2.16.2'
        );
    });

    it('links the docs of the running minor version', () => {
        expect(docsUrl('v2.16.2-1a2b3c4d')).toBe(
            'https://container-registry.com/docs/2.16/'
        );
        expect(docsUrl('unknown')).toBe('https://container-registry.com/docs/');
    });

    it('loads the bundled summary once', () => {
        component.open();
        http.expectOne(
            req => req.url === SUMMARY_PATH && req.params.get('v') !== null
        ).flush('\n### Highlights\n');
        expect(component.summary).toBe('### Highlights');
        component.open();
        http.expectNone(SUMMARY_PATH);
    });

    it('treats an empty file as no summary', () => {
        component.open();
        http.expectOne(req => req.url === SUMMARY_PATH).flush('\n');
        expect(component.loaded).toBeTrue();
        expect(component.summary).toBe('');
    });
});
