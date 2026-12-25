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
import { ArtifactService } from 'ng-swagger-gen/services/artifact.service';
import { RepositoryLatestComponent } from './repository-latest.component';

describe('RepositoryLatestComponent', () => {
    let fixture: ComponentFixture<RepositoryLatestComponent>;
    let component: RepositoryLatestComponent;
    const artifactService = {
        listArtifacts: jasmine
            .createSpy('listArtifacts')
            .and.returnValue(
                of([{ digest: 'sha256:1234567890abcdef', tags: [] }])
            ),
    };

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            declarations: [RepositoryLatestComponent],
            providers: [
                { provide: ArtifactService, useValue: artifactService },
            ],
        }).compileComponents();
        fixture = TestBed.createComponent(RepositoryLatestComponent);
        component = fixture.componentInstance;
        component.projectName = 'demo';
        component.repoName = 'team/app';
        component.ngOnChanges();
    });

    it('should ask for the newest artifact only', () => {
        expect(artifactService.listArtifacts).toHaveBeenCalledWith(
            jasmine.objectContaining({
                projectName: 'demo',
                repositoryName: 'team%252Fapp',
                sort: '-push_time',
                pageSize: 1,
            })
        );
    });

    it('should label an untagged artifact by its short digest', () => {
        expect(component.label).toEqual('sha256:12345678');
        component.latest = { tags: [{ name: 'v1' }] };
        expect(component.label).toEqual('v1');
    });

    it('should reload when the card shows another repository', () => {
        artifactService.listArtifacts.calls.reset();
        component.repoName = 'other';
        component.ngOnChanges();
        expect(artifactService.listArtifacts).toHaveBeenCalledWith(
            jasmine.objectContaining({ repositoryName: 'other' })
        );
    });
});
