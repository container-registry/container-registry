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
import { of } from 'rxjs';
import {
    ArtifactInfoComponent,
    overviewFromArtifact,
} from './artifact-info.component';
import { ArtifactService } from 'ng-swagger-gen/services/artifact.service';
import { SharedTestingModule } from 'src/app/shared/shared.module';
import { RepositoryService } from 'ng-swagger-gen/services/repository.service';
import { UserPermissionService } from '../../../../../../../shared/services';
import { SessionService } from 'src/app/shared/services/session.service';

describe('ArtifactInfoComponent', () => {
    let compRepo: ArtifactInfoComponent;
    let fixture: ComponentFixture<ArtifactInfoComponent>;
    let FakedRepositoryService = {
        updateRepository: () => of(null),
        getRepository: () => of({ description: '' }),
    };
    let signedInUser: any = { username: 'admin' };
    const fakeSession = { getCurrentUser: () => signedInUser };
    const index = {
        digest: 'sha256:index',
        annotations: { 'org.opencontainers.image.title': 'nginx-index' },
        tags: [{ name: '1.0' }],
        references: [{ child_digest: 'sha256:child' }],
    };
    const child = {
        digest: 'sha256:child',
        extra_attrs: {
            config: {
                Labels: {
                    'org.opencontainers.image.title': 'nginx',
                    'org.opencontainers.image.description': 'Web server',
                    'org.opencontainers.image.source':
                        'https://github.com/nginx/nginx',
                    'org.opencontainers.image.url': 'javascript:alert(1)',
                },
            },
        },
    };
    const fakedArtifactService = {
        listArtifacts: () => of([index]),
        getArtifact: () => of(child),
    };
    const fakedUserPermissionService = {
        getPermission() {
            return of(true);
        },
    };
    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [SharedTestingModule],
            declarations: [ArtifactInfoComponent],
            providers: [
                { provide: SessionService, useValue: fakeSession },
                {
                    provide: RepositoryService,
                    useValue: FakedRepositoryService,
                },
                {
                    provide: ArtifactService,
                    useValue: fakedArtifactService,
                },
                {
                    provide: UserPermissionService,
                    useValue: fakedUserPermissionService,
                },
            ],
        }).compileComponents();
    });

    beforeEach(() => {
        fixture = TestBed.createComponent(ArtifactInfoComponent);
        compRepo = fixture.componentInstance;
        fixture.detectChanges();
    });
    it('should create', () => {
        expect(compRepo).toBeTruthy();
    });

    it('should check permission', async () => {
        await fixture.whenStable();
        expect(compRepo.hasEditPermission).toBeTruthy();
    });

    it('should hide Edit and the add hint from anonymous visitors', async () => {
        await fixture.whenStable();
        spyOn(fakedArtifactService, 'listArtifacts').and.returnValue(of([]));
        signedInUser = null;
        compRepo.refresh();
        fixture.detectChanges();
        expect(
            fixture.nativeElement.querySelector('#info-edit-button')
        ).toBeNull();
        expect(fixture.nativeElement.textContent).toContain(
            'REPOSITORY.NO_INFO_READONLY'
        );
        signedInUser = { username: 'admin' };
    });

    it('should build an overview from the image annotations when there is no description', async () => {
        await fixture.whenStable();
        fixture.detectChanges();
        expect(compRepo.overview.title).toEqual('nginx-index');
        expect(compRepo.overview.from).toEqual('1.0');
        expect(compRepo.overview.links).toEqual([
            { key: 'source', url: 'https://github.com/nginx/nginx' },
        ]);
        const el: HTMLElement =
            fixture.nativeElement.querySelector('.overview');
        expect(el.textContent).toContain('Web server');
        expect(fixture.nativeElement.querySelector('.no-info-div')).toBeNull();
    });

    it('should not build an overview without useful annotations', () => {
        expect(overviewFromArtifact({ annotations: { a: 'b' } })).toBeNull();
        expect(
            overviewFromArtifact({
                annotations: { 'org.opencontainers.image.version': '1.2' },
            }).version
        ).toEqual('1.2');
    });
});
