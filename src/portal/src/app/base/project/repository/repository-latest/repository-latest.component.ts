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
import { Component, Input, OnChanges } from '@angular/core';
import { ArtifactService } from 'ng-swagger-gen/services/artifact.service';
import { Artifact } from 'ng-swagger-gen/models/artifact';
import { dbEncodeURIComponent } from '../../../../shared/units/utils';

// Loads the newest artifact of a repository; the card template renders it
@Component({
    selector: 'repository-latest',
    template: '',
})
export class RepositoryLatestComponent implements OnChanges {
    @Input() projectName: string;
    @Input() repoName: string;
    latest: Artifact;

    constructor(private artifactService: ArtifactService) {}

    // the grid reuses cards by position, so reload whenever the repository changes
    ngOnChanges(): void {
        this.latest = undefined;
        const repoName = this.repoName;
        this.artifactService
            .listArtifacts({
                projectName: this.projectName,
                repositoryName: dbEncodeURIComponent(this.repoName),
                withTag: true,
                sort: '-push_time',
                pageSize: 1,
            })
            .subscribe({
                next: list => {
                    // drop an answer that arrives after the card moved on
                    if (repoName === this.repoName) {
                        this.latest = list?.[0];
                    }
                },
                error: () => {
                    if (repoName === this.repoName) {
                        this.latest = null;
                    }
                },
            });
    }

    get label(): string {
        return (
            this.latest?.tags?.[0]?.name || this.latest?.digest?.slice(0, 15)
        );
    }
}
