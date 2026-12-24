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
import { HttpHeaders, HttpResponse } from '@angular/common/http';
import { of } from 'rxjs';
import { RegistryService } from 'ng-swagger-gen/services';
import {
    ProjectDefaultService,
    ProjectService,
    SystemInfoService,
    UserPermissionService,
} from '../../../../shared/services';
import { MessageHandlerService } from '../../../../shared/services/message-handler.service';
import { SessionService } from '../../../../shared/services/session.service';
import { SharedTestingModule } from '../../../../shared/shared.module';
import { ErrorHandler } from '../../../../shared/units/error-handler';
import { Project } from './project';
import {
    ProjectPolicy,
    ProjectPolicyConfigComponent,
} from './project-policy-config.component';

describe('proxy cache duration fields', () => {
    let fixture: ComponentFixture<ProjectPolicyConfigComponent>;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [SharedTestingModule],
            declarations: [ProjectPolicyConfigComponent],
            providers: [
                { provide: ErrorHandler, useClass: MessageHandlerService },
                {
                    provide: ProjectService,
                    useValue: {
                        getProject: () =>
                            of({
                                registry_id: 3,
                                metadata: { public: 'true' },
                            }),
                        getProjectSummary: () => of({ registry: { id: 3 } }),
                    },
                },
                {
                    provide: SystemInfoService,
                    useValue: {
                        getSystemInfo: () => of({ with_trivy: true }),
                        getSystemAllowlist: () => of({ items: [] }),
                    },
                },
                {
                    provide: SessionService,
                    useValue: {
                        getCurrentUser: () => ({ has_admin_role: true }),
                    },
                },
                {
                    provide: RegistryService,
                    useValue: {
                        listRegistriesResponse: () =>
                            of(
                                new HttpResponse({
                                    headers: new HttpHeaders({
                                        'X-Total-Count': '1',
                                    }),
                                    body: [{ id: 3 }],
                                })
                            ),
                    },
                },
                {
                    provide: UserPermissionService,
                    useValue: { getPermission: () => of(true) },
                },
            ],
        }).compileComponents();
        fixture = TestBed.createComponent(ProjectPolicyConfigComponent);
        fixture.componentInstance.projectId = 1;
        fixture.componentInstance.isProxyCacheProject = true;
        fixture.detectChanges();
        await fixture.whenStable();
        fixture.detectChanges();
    });

    for (const [id, bad, good] of [
        ['proxy_cache_refresh_duration', '-2', '0'],
        ['proxy_cache_miss_duration', '4', '5'],
    ]) {
        it(`flags an invalid ${id} and blocks saving`, () => {
            const input: HTMLInputElement = fixture.nativeElement.querySelector(
                `#${id}`
            );
            const type = (value: string) => {
                input.value = value;
                input.dispatchEvent(new Event('input'));
                fixture.detectChanges();
            };
            const save: HTMLButtonElement =
                fixture.nativeElement.querySelector('button.btn-primary');
            type(bad);
            expect(input.parentElement.classList).toContain('clr-error');
            expect(save.disabled).toBeTrue();
            type(good);
            expect(input.parentElement.classList).not.toContain('clr-error');
            expect(save.disabled).toBeFalse();
        });

        it(`shows ${id} as off when the project has no value`, () => {
            const input: HTMLInputElement = fixture.nativeElement.querySelector(
                `#${id}`
            );
            expect(input.value).toBe('0');
        });
    }
});

describe('proxy cache duration metadata', () => {
    function savedMetadata(proxyCache: boolean, unset = false) {
        TestBed.configureTestingModule({
            imports: [HttpClientTestingModule],
            providers: [ProjectDefaultService],
        });
        const policy = new ProjectPolicy();
        if (unset) {
            policy.initByProject({ registry_id: 3, metadata: {} } as Project);
        } else {
            policy.ProxyCacheRefreshDuration = -1;
            policy.ProxyCacheMissDuration = 5;
        }
        policy.ProxyCacheEnabled = proxyCache;
        TestBed.inject(ProjectDefaultService)
            .updateProjectPolicy(1, policy, 'true', { items: [] })
            .subscribe();
        return TestBed.inject(HttpTestingController).expectOne(
            r => r.method === 'PUT'
        ).request.body.metadata;
    }

    it('is saved for a proxy cache project', () => {
        const metadata = savedMetadata(true);
        expect(metadata.proxy_cache_refresh_duration).toBe('-1');
        expect(metadata.proxy_cache_miss_duration).toBe('5');
    });

    it('stays off when a project without durations is saved', () => {
        const metadata = savedMetadata(true, true);
        expect(metadata.proxy_cache_refresh_duration).toBe('0');
        expect(metadata.proxy_cache_miss_duration).toBe('0');
    });

    it('is left out for other projects', () => {
        const metadata = savedMetadata(false);
        expect(metadata.proxy_cache_refresh_duration).toBeUndefined();
        expect(metadata.proxy_cache_miss_duration).toBeUndefined();
    });
});
