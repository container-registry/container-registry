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
import { SimpleChange } from '@angular/core';
import {
    ArtifactCommonPropertiesComponent,
    configRows,
} from './artifact-common-properties.component';
import { ClarityModule } from '@clr/angular';
import { BrowserAnimationsModule } from '@angular/platform-browser/animations';
import {
    TranslateFakeLoader,
    TranslateLoader,
    TranslateModule,
    TranslateService,
} from '@ngx-translate/core';
import { ExtraAttrs } from '../../../../../../../ng-swagger-gen/models/extra-attrs';

describe('ArtifactCommonPropertiesComponent', () => {
    let component: ArtifactCommonPropertiesComponent;
    let fixture: ComponentFixture<ArtifactCommonPropertiesComponent>;
    const mockedExtraAttrs: ExtraAttrs = {
        architecture: 'amd64',
        author: '',
        created: '2019-11-11T09:42:44.892055836Z',
        os: 'linux',
    };

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [
                ClarityModule,
                BrowserAnimationsModule,
                TranslateModule.forRoot({
                    loader: {
                        provide: TranslateLoader,
                        useClass: TranslateFakeLoader,
                    },
                }),
            ],
            declarations: [ArtifactCommonPropertiesComponent],
            providers: [TranslateService],
        }).compileComponents();
    });

    beforeEach(() => {
        fixture = TestBed.createComponent(ArtifactCommonPropertiesComponent);
        component = fixture.componentInstance;
        component.artifactDetails = {};
        component.artifactDetails.extra_attrs = mockedExtraAttrs;
        fixture.detectChanges();
    });

    it('should create', () => {
        expect(component).toBeTruthy();
    });
    it('should render all properties', async () => {
        component.commonProperties = mockedExtraAttrs;
        fixture.detectChanges();
        await fixture.whenStable();
        const contentRows =
            fixture.nativeElement.getElementsByTagName('clr-stack-content');
        expect(contentRows.length).toEqual(4);
    });

    it('should list image config fields as separate rows', async () => {
        component.artifactDetails = {
            extra_attrs: {
                os: 'linux',
                config: {
                    Cmd: ['nginx', '-g', 'daemon off;'],
                    Env: ['PATH=/bin', 'A=1'],
                    ExposedPorts: { '8080/tcp': {} },
                    Labels: { maintainer: 'me' },
                    User: '101',
                    Volumes: null,
                },
            },
        };
        component.ngOnChanges({
            artifactDetails: new SimpleChange(undefined, {}, true),
        });
        fixture.detectChanges();
        await fixture.whenStable();
        expect(component.commonProperties['config']).toBeUndefined();
        expect(component.configProperties).toEqual([
            { key: 'User', value: '101' },
            { key: 'Cmd', value: 'nginx -g daemon off;' },
            { key: 'Env', value: 'PATH=/bin\nA=1' },
            { key: 'ExposedPorts', value: '8080/tcp' },
            { key: 'Labels', value: 'maintainer=me' },
        ]);
        expect(
            fixture.nativeElement.querySelector('.config-block').textContent
        ).toContain('nginx -g daemon off;');
    });

    it('configRows should keep unknown fields after the known ones', () => {
        expect(configRows({ ArgsEscaped: true, WorkingDir: '/' })).toEqual([
            { key: 'WorkingDir', value: '/' },
            { key: 'ArgsEscaped', value: 'true' },
        ]);
    });

    it('configRows should show the settings of a Healthcheck', () => {
        expect(
            configRows({
                Healthcheck: { Test: ['CMD', 'true'], Interval: 30 },
            })
        ).toEqual([
            { key: 'Healthcheck', value: 'Test=CMD true\nInterval=30' },
        ]);
    });

    it('should drop the config rows of a previous artifact', () => {
        component.artifactDetails = { extra_attrs: { config: { User: '1' } } };
        component.ngOnChanges({
            artifactDetails: new SimpleChange(undefined, {}, true),
        });
        expect(component.configProperties.length).toEqual(1);
        component.artifactDetails = { extra_attrs: { os: 'linux' } };
        component.ngOnChanges({
            artifactDetails: new SimpleChange({}, {}, false),
        });
        expect(component.configProperties).toEqual([]);
    });
});
