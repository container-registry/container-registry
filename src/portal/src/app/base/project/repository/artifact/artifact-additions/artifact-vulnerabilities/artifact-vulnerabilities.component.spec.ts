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
    ArtifactVulnerabilitiesComponent,
    describeCvss3Vector,
} from './artifact-vulnerabilities.component';
import { NO_ERRORS_SCHEMA } from '@angular/core';
import { ClarityModule } from '@clr/angular';
import { AdditionsService } from '../additions.service';
import { of } from 'rxjs';
import {
    TranslateFakeLoader,
    TranslateLoader,
    TranslateModule,
} from '@ngx-translate/core';
import { BrowserAnimationsModule } from '@angular/platform-browser/animations';
import {
    ProjectService,
    ScanningResultService,
    SystemInfoService,
    UserPermissionService,
    VulnerabilityItem,
} from '../../../../../../shared/services';
import { AdditionLink } from '../../../../../../../../ng-swagger-gen/models/addition-link';
import { ErrorHandler } from '../../../../../../shared/units/error-handler';
import { SessionService } from '../../../../../../shared/services/session.service';
import { SessionUser } from '../../../../../../shared/entities/session-user';
import { delay } from 'rxjs/operators';
import { HttpClientTestingModule } from '@angular/common/http/testing';
import { ResultBarChartComponent } from '../../vulnerability-scanning/result-bar-chart.component';
import { VULNERABILITY_SCAN_STATUS } from '../../../../../../shared/units/utils';
import { HarborDatetimePipe } from '../../../../../../shared/pipes/harbor-datetime.pipe';

describe('ArtifactVulnerabilitiesComponent', () => {
    let component: ArtifactVulnerabilitiesComponent;
    let fixture: ComponentFixture<ArtifactVulnerabilitiesComponent>;
    const mockedVulnerabilities: VulnerabilityItem[] = [
        {
            id: '123',
            severity: 'low',
            status: 'fixed',
            package: 'test',
            version: '1.0',
            links: ['testLink'],
            fix_version: '1.1.1',
            description: 'just a test',
        },
        {
            id: '456',
            severity: 'high',
            status: 'fixed',
            package: 'test',
            version: '1.0',
            links: ['testLink'],
            fix_version: '1.1.1',
            description: 'just a test',
        },
    ];
    let scanOverview = {};
    scanOverview['keyForTest'] = {};
    scanOverview['keyForTest'].vulnerabilities = mockedVulnerabilities;
    const mockedLink: AdditionLink = {
        absolute: false,
        href: '/test',
    };
    const fakedAdditionsService = {
        getDetailByLink() {
            return of(scanOverview);
        },
    };
    const fakedUserPermissionService = {
        hasProjectPermissions() {
            return of(true);
        },
    };
    const fakedScanningResultService = {
        getProjectScanner() {
            return of(true);
        },
    };
    const mockedUser: SessionUser = {
        user_id: 1,
        username: 'admin',
        email: 'harbor@vmware.com',
        realname: 'admin',
        has_admin_role: true,
        comment: 'no comment',
    };
    const fakedSessionService = {
        getCurrentUser() {
            return mockedUser;
        },
    };
    const fakedProjectService = {
        getProject() {
            return of({
                name: 'test',
                metadata: {
                    reuse_sys_cve_allowlist: 'false',
                },
                cve_allowlist: {
                    items: [{ cve_id: '123' }],
                },
            }).pipe(delay(0));
        },
    };
    beforeEach(() => {
        TestBed.configureTestingModule({
            imports: [
                BrowserAnimationsModule,
                HttpClientTestingModule,
                ClarityModule,
                TranslateModule.forRoot({
                    loader: {
                        provide: TranslateLoader,
                        useClass: TranslateFakeLoader,
                    },
                }),
            ],
            declarations: [
                ArtifactVulnerabilitiesComponent,
                ResultBarChartComponent,
                HarborDatetimePipe,
            ],
            providers: [
                ErrorHandler,
                SystemInfoService,
                { provide: AdditionsService, useValue: fakedAdditionsService },
                {
                    provide: UserPermissionService,
                    useValue: fakedUserPermissionService,
                },
                {
                    provide: ScanningResultService,
                    useValue: fakedScanningResultService,
                },
                { provide: SessionService, useValue: fakedSessionService },
                { provide: ProjectService, useValue: fakedProjectService },
            ],
            schemas: [NO_ERRORS_SCHEMA],
        }).compileComponents();
    });

    beforeEach(() => {
        fixture = TestBed.createComponent(ArtifactVulnerabilitiesComponent);
        component = fixture.componentInstance;
        component.hasScanningPermission = true;
        component.hasEnabledScanner = true;
        component.vulnerabilitiesLink = mockedLink;
        component.ngOnInit();
        fixture.detectChanges();
    });

    it('should create', () => {
        expect(component).toBeTruthy();
    });
    it('should get vulnerability list and render', async () => {
        fixture.detectChanges();
        await fixture.whenStable();
        const rows = fixture.nativeElement.getElementsByTagName('clr-dg-row');
        expect(rows.length).toEqual(2);
    });
    it("should show column 'Listed In CVE Allowlist'", async () => {
        fixture.autoDetectChanges(true);
        await fixture.whenStable();
        const cols = fixture.nativeElement.querySelectorAll('clr-dg-column');
        expect(cols).toBeTruthy();
        expect(cols.length).toEqual(8);
        const firstRow = fixture.nativeElement.querySelector('clr-dg-row');
        const cells = firstRow.querySelectorAll('clr-dg-cell');
        expect(cells[cells.length - 1].innerText).toEqual('TAG_RETENTION.YES');
    });

    it('scan button should show the right text', async () => {
        fixture.autoDetectChanges(true);
        const scanBtn: HTMLButtonElement =
            fixture.nativeElement.querySelector('#scan-btn');
        expect(scanBtn.innerText).toContain('VULNERABILITY.SCAN_NOW');
    });

    it('should export the vulnerability list as CSV', async () => {
        fixture.detectChanges();
        await fixture.whenStable();
        component.repoName = 'library/nginx';
        component.digest = 'sha256:abc';
        let blob: Blob;
        let filename: string;
        spyOn(window.URL, 'createObjectURL').and.callFake((b: Blob) => {
            blob = b;
            return 'blob:test';
        });
        spyOn(HTMLAnchorElement.prototype, 'click').and.callFake(function () {
            filename = this.download;
        });
        fixture.nativeElement.querySelector('#export-csv-btn').click();
        expect(filename).toEqual(
            'library_nginx@sha256_abc-vulnerabilities.csv'
        );
        const lines = (await blob.text()).split('\r\n');
        expect(lines.length).toEqual(3);
        expect(lines[1]).toEqual(
            '"123","low","","fixed","test","1.0","1.1.1","testLink"'
        );
    });

    it('should summarize the scan and filter rows by severity and fix', async () => {
        fixture.detectChanges();
        await fixture.whenStable();
        fixture.detectChanges();
        const summary: HTMLElement =
            fixture.nativeElement.querySelector('.vul-summary');
        expect(summary.textContent).toContain('VULNERABILITY.SCANNED_AT');
        expect(summary.textContent).toContain('VULNERABILITY.FIX_SUMMARY');
        expect(summary.querySelectorAll('input').length).toEqual(3);
        expect(component.fixableCount).toEqual(2);
        expect(component.severityCounts).toEqual([
            { severity: 'low', count: 1 },
            { severity: 'high', count: 1 },
        ]);
        component.toggleSeverity('high');
        expect(component.visibleResults.map(v => v.id)).toEqual(['123']);
        fixture.detectChanges();
        expect(
            fixture.nativeElement.querySelectorAll('clr-dg-row').length
        ).toEqual(1);
        component.toggleSeverity('high');
        const noFix = mockedVulnerabilities[0].id;
        component.scanningResults = component.scanningResults.map(v =>
            v.id === noFix ? { ...v, fix_version: '' } : v
        );
        component.toggleOnlyFixable();
        expect(component.visibleResults.map(v => v.id)).toEqual(['456']);
    });

    it('should explain when the filters hide every row', async () => {
        fixture.detectChanges();
        await fixture.whenStable();
        component.toggleSeverity('high');
        component.toggleSeverity('low');
        fixture.detectChanges();
        expect(
            fixture.nativeElement.querySelector('clr-dg-placeholder')
                .textContent
        ).toContain('VULNERABILITY.NO_FILTER_MATCH');
    });

    it('should keep the summary for a scan without findings', async () => {
        const additionsService = TestBed.inject(AdditionsService);
        spyOn(additionsService, 'getDetailByLink').and.returnValue(
            of({
                keyForTest: {
                    scanner: { name: 'Trivy', version: '1' },
                    vulnerabilities: [],
                },
            }) as any
        );
        component.refresh();
        fixture.detectChanges();
        await fixture.whenStable();
        fixture.detectChanges();
        expect(component.scanningResults).toEqual([]);
        expect(
            fixture.nativeElement.querySelector('.vul-summary')
        ).toBeTruthy();
        expect(fixture.nativeElement.querySelector('.vul-filters')).toBeFalsy();
    });

    it('should show one CVSS score and spell out the vector', () => {
        const item: VulnerabilityItem = {
            id: 'CVE-1',
            severity: 'High',
            status: 'fixed',
            package: 'p',
            version: '1',
            fix_version: '2',
            links: [],
            vendor_attributes: {
                CVSS: {
                    bitnami: {},
                    nvd: { V3Score: 9.8, V3Vector: 'CVSS:3.1/AV:N/AC:L' },
                    redhat: { V3Score: 8.1, V3Vector: 'CVSS:3.1/AV:L' },
                },
            },
        };
        expect(component.cvssScore(item)).toEqual(9.8);
        expect(component.cvssSources(item)).toEqual('nvd: 9.8, redhat: 8.1');
        expect(component.cvssVector(item)).toEqual('CVSS:3.1/AV:N/AC:L');
        item.preferred_cvss = { score_v3: 7.5, vector_v3: 'CVSS:3.1/AV:P' };
        expect(component.cvssScore(item)).toEqual(7.5);
        expect(component.cvssVector(item)).toEqual('CVSS:3.1/AV:P');
        item.preferred_cvss = { score_v3: 0, vector_v3: '' };
        expect(component.cvssScore(item)).toEqual(0);
        expect(
            describeCvss3Vector(
                'CVSS:3.1/AV:N/AC:L/PR:N/UI:R/S:U/C:H/I:L/A:N/X:Y'
            )
        ).toEqual([
            'Attack vector: Network',
            'Attack complexity: Low',
            'Privileges required: None',
            'User interaction: Required',
            'Scope: Unchanged',
            'Confidentiality: High',
            'Integrity: Low',
            'Availability: None',
        ]);
        expect(
            describeCvss3Vector('toString:x/constructor:y/AV:toString')
        ).toEqual([]);
    });

    async function getPlaceholderText(
        scanStatus: string,
        addition: object
    ): Promise<string> {
        spyOn(fakedAdditionsService, 'getDetailByLink').and.returnValue(
            of(addition)
        );
        component.scanningResults = [];
        component.visibleResults = [];
        component.artifact = {
            scan_overview: { keyForTest: { scan_status: scanStatus } },
        };
        component.refresh();
        fixture.detectChanges();
        await fixture.whenStable();
        fixture.detectChanges();
        return fixture.nativeElement
            .querySelector('clr-dg-placeholder')
            .innerText.trim();
    }

    it('should say that the scan failed when there is no result', async () => {
        expect(
            await getPlaceholderText(VULNERABILITY_SCAN_STATUS.ERROR, {})
        ).toEqual('VULNERABILITY.STATE.SCAN_FAILED');
    });

    it('should say that the scan was stopped when there is no result', async () => {
        expect(
            await getPlaceholderText(VULNERABILITY_SCAN_STATUS.STOPPED, {})
        ).toEqual('VULNERABILITY.STATE.SCAN_STOPPED');
    });

    it('should say that nothing was found after a successful scan', async () => {
        expect(
            await getPlaceholderText(VULNERABILITY_SCAN_STATUS.SUCCESS, {
                keyForTest: { vulnerabilities: [] },
            })
        ).toEqual('VULNERABILITY.CHART.TOOLTIPS_TITLE_ZERO');
    });
});
