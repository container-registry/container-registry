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
        fixture.detectChanges();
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
});
