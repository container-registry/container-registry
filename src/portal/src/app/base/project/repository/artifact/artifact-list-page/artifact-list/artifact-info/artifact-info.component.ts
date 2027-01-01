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
import { SessionService } from 'src/app/shared/services/session.service';
import { Component, OnInit, ViewChild } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { TranslateService } from '@ngx-translate/core';
import { RepositoryService } from 'ng-swagger-gen/services/repository.service';
import { ArtifactService } from 'ng-swagger-gen/services/artifact.service';
import { Artifact } from 'ng-swagger-gen/models/artifact';
import { of } from 'rxjs';
import { catchError, map, switchMap } from 'rxjs/operators';
import { ConfirmationMessage } from 'src/app/base/global-confirmation-dialog/confirmation-message';
import { ConfirmationAcknowledgement } from 'src/app/base/global-confirmation-dialog/confirmation-state-message';
import { Project } from 'src/app/base/project/project';
import { ConfirmationDialogComponent } from 'src/app/shared/components/confirmation-dialog/confirmation-dialog.component';
import {
    ConfirmationState,
    ConfirmationTargets,
} from 'src/app/shared/entities/shared.const';
import { ErrorHandler } from 'src/app/shared/units/error-handler/error-handler';
import { dbEncodeURIComponent } from 'src/app/shared/units/utils';
import { finalize } from 'rxjs/operators';
import {
    UserPermissionService,
    USERSTATICPERMISSION,
} from '../../../../../../../shared/services';

const OCI = 'org.opencontainers.image.';

export interface AnnotationOverview {
    title?: string;
    description?: string;
    version?: string;
    licenses?: string;
    vendor?: string;
    links: Array<{ key: string; url: string }>;
    from: string;
}

// Builds a repo overview from the OCI annotations and image labels of an artifact
export function overviewFromArtifact(artifact: Artifact): AnnotationOverview {
    const attrs = (artifact?.extra_attrs || {}) as any;
    const values: { [key: string]: string } = {
        ...(attrs.config?.Labels || {}),
        ...(artifact?.annotations || {}),
    };
    const get = (name: string) => values[OCI + name]?.trim() || undefined;
    const links = ['source', 'documentation', 'url']
        .map(key => ({ key, url: get(key) }))
        .filter(link => /^https?:\/\//.test(link.url || ''));
    const overview: AnnotationOverview = {
        title: get('title'),
        description: get('description'),
        version: get('version'),
        licenses: get('licenses'),
        vendor: get('vendor'),
        links,
        from: artifact?.tags?.[0]?.name || artifact?.digest?.slice(0, 15),
    };
    const hasContent =
        overview.title ||
        overview.description ||
        overview.version ||
        overview.licenses ||
        overview.vendor ||
        links.length;
    return hasContent ? overview : null;
}

@Component({
    selector: 'artifact-info',
    templateUrl: './artifact-info.component.html',
    styleUrls: ['./artifact-info.component.scss'],
})
export class ArtifactInfoComponent implements OnInit {
    projectName: string;
    projectId: number;
    repoName: string;
    hasEditPermission: boolean = false;
    onSaving: boolean = false;
    loading: boolean = false;
    editing: boolean = false;
    imageInfo: string;
    orgImageInfo: string;
    overview: AnnotationOverview;
    @ViewChild('confirmationDialog')
    confirmationDlg: ConfirmationDialogComponent;

    // write actions are hidden, not just disabled, for visitors browsing public projects without login
    get isAnonymous(): boolean {
        return !this.session.getCurrentUser();
    }

    constructor(
        private session: SessionService,
        private errorHandler: ErrorHandler,
        private repositoryService: RepositoryService,
        private artifactService: ArtifactService,
        private translate: TranslateService,
        private activatedRoute: ActivatedRoute,
        private permissionService: UserPermissionService
    ) {}

    ngOnInit(): void {
        this.repoName = this.activatedRoute.snapshot?.parent?.params['repo'];
        let resolverData = this.activatedRoute.snapshot?.parent?.parent?.data;
        if (resolverData) {
            this.projectName = (<Project>resolverData['projectResolver']).name;
            this.projectId = (<Project>(
                resolverData['projectResolver']
            )).project_id;
        }
        this.checkPermission();
        this.retrieve();
    }

    checkPermission() {
        this.permissionService
            .getPermission(
                this.projectId,
                USERSTATICPERMISSION.REPOSITORY.KEY,
                USERSTATICPERMISSION.REPOSITORY.VALUE.UPDATE
            )
            .subscribe(res => {
                this.hasEditPermission = res;
            });
    }

    retrieve() {
        let params: RepositoryService.GetRepositoryParams = {
            projectName: this.projectName,
            repositoryName: dbEncodeURIComponent(this.repoName),
        };
        this.loading = true;
        this.repositoryService
            .getRepository(params)
            .pipe(finalize(() => (this.loading = false)))
            .subscribe(
                response => {
                    this.orgImageInfo = response.description;
                    this.imageInfo = response.description;
                    if (!response.description) {
                        this.loadOverview();
                    }
                },
                error => this.errorHandler.error(error)
            );
    }

    refresh() {
        this.retrieve();
    }

    // newest artifact, or its first image when it is an index, as the source of the annotations
    loadOverview() {
        const repositoryName = dbEncodeURIComponent(this.repoName);
        this.artifactService
            .listArtifacts({
                projectName: this.projectName,
                repositoryName,
                withTag: true,
                sort: '-push_time',
                pageSize: 1,
            })
            .pipe(
                switchMap(list => {
                    const latest = list?.[0];
                    const child = latest?.references?.[0]?.child_digest;
                    if (!child) {
                        return of(latest);
                    }
                    return this.artifactService
                        .getArtifact({
                            projectName: this.projectName,
                            repositoryName,
                            reference: child,
                        })
                        .pipe(
                            map(image => ({
                                ...image,
                                annotations: {
                                    ...(image.annotations || {}),
                                    ...(latest.annotations || {}),
                                },
                                tags: latest.tags,
                            })),
                            // the index alone still gives an overview when its image cannot be read
                            catchError(() => of(latest))
                        );
                }),
                catchError(() => of(null))
            )
            .subscribe(artifact => {
                this.overview = artifact
                    ? overviewFromArtifact(artifact)
                    : null;
            });
    }

    hasChanges() {
        return this.imageInfo !== this.orgImageInfo;
    }

    reset(): void {
        this.imageInfo = this.orgImageInfo;
    }

    editInfo() {
        this.editing = true;
    }

    saveInfo() {
        if (!this.hasChanges()) {
            return;
        }
        this.onSaving = true;
        let params: RepositoryService.UpdateRepositoryParams = {
            repositoryName: dbEncodeURIComponent(this.repoName),
            repository: { description: this.imageInfo },
            projectName: this.projectName,
        };
        this.repositoryService.updateRepository(params).subscribe(
            () => {
                this.onSaving = false;
                this.translate
                    .get('CONFIG.SAVE_SUCCESS')
                    .subscribe((res: string) => {
                        this.errorHandler.info(res);
                    });
                this.editing = false;
                this.refresh();
            },
            error => {
                this.onSaving = false;
                this.errorHandler.error(error);
            }
        );
    }

    cancelInfo() {
        let msg = new ConfirmationMessage(
            'CONFIG.CONFIRM_TITLE',
            'CONFIG.CONFIRM_SUMMARY',
            '',
            {},
            ConfirmationTargets.CONFIG
        );
        this.confirmationDlg.open(msg);
    }

    confirmCancel(ack: ConfirmationAcknowledgement): void {
        this.editing = false;
        if (
            ack &&
            ack.source === ConfirmationTargets.CONFIG &&
            ack.state === ConfirmationState.CONFIRMED
        ) {
            this.reset();
        }
    }
}
