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
import { Component, Input, OnChanges, SimpleChanges } from '@angular/core';
import { DatePipe } from '@angular/common';
import { Artifact } from '../../../../../../../ng-swagger-gen/models/artifact';

enum Types {
    CREATED = 'created',
    TYPE = 'type',
    MEDIA_TYPE = 'media_type',
    MANIFEST_MEDIA_TYPE = 'manifest_media_type',
    DIGEST = 'digest',
    SIZE = 'size',
    PUSH_TIME = 'push_time',
    PULL_TIME = 'pull_time',
    CONFIG = 'config',
}

const CONFIG_ORDER = [
    'User',
    'WorkingDir',
    'Entrypoint',
    'Cmd',
    'Env',
    'ExposedPorts',
    'Volumes',
    'StopSignal',
    'Labels',
];

function isEmptyObject(value: any): boolean {
    return (
        value !== null &&
        typeof value === 'object' &&
        !Array.isArray(value) &&
        !Object.keys(value).length
    );
}

function cellText(value: any): string {
    if (Array.isArray(value)) {
        return value.join(' ');
    }
    return typeof value === 'object' ? JSON.stringify(value) : `${value}`;
}

// Turns an OCI image config into one readable row per field.
export function configRows(
    config: { [key: string]: any } = {}
): Array<{ key: string; value: string }> {
    const rank = (key: string) =>
        CONFIG_ORDER.includes(key) ? CONFIG_ORDER.indexOf(key) : 99;
    return Object.keys(config)
        .filter(key => config[key] !== null && config[key] !== '')
        .sort((a, b) => rank(a) - rank(b))
        .map(key => {
            const value = config[key];
            if (Array.isArray(value)) {
                const sep = key === 'Env' ? '\n' : ' ';
                return { key, value: value.join(sep) };
            }
            if (typeof value === 'object') {
                // ExposedPorts and Volumes map names to {}, so only the names carry meaning
                const lines = Object.keys(value).map(k =>
                    isEmptyObject(value[k]) ? k : `${k}=${cellText(value[k])}`
                );
                return { key, value: lines.join('\n') };
            }
            return { key, value: `${value}` };
        });
}

@Component({
    selector: 'artifact-common-properties',
    templateUrl: './artifact-common-properties.component.html',
    styleUrls: ['./artifact-common-properties.component.scss'],
})
export class ArtifactCommonPropertiesComponent implements OnChanges {
    @Input() artifactDetails: Artifact;
    commonProperties: { [key: string]: any } = {};
    configProperties: Array<{ key: string; value: string }> = [];

    constructor() {}

    ngOnChanges(changes: SimpleChanges) {
        if (changes && changes['artifactDetails']) {
            this.configProperties = [];
            if (this.artifactDetails) {
                Object.assign(
                    this.commonProperties,
                    this.artifactDetails.extra_attrs,
                    this.artifactDetails.annotations
                );
                for (let name in this.commonProperties) {
                    if (this.commonProperties.hasOwnProperty(name)) {
                        if (
                            name === Types.CONFIG &&
                            this.commonProperties[name] &&
                            typeof this.commonProperties[name] === 'object'
                        ) {
                            this.configProperties = configRows(
                                this.commonProperties[name]
                            );
                            delete this.commonProperties[name];
                            continue;
                        }
                        if (typeof this.commonProperties[name] === 'object') {
                            if (this.commonProperties[name] === null) {
                                this.commonProperties[name] = '';
                            } else {
                                this.commonProperties[name] = JSON.stringify(
                                    this.commonProperties[name]
                                );
                            }
                        }
                        if (name === Types.CREATED) {
                            this.commonProperties[name] = new DatePipe(
                                'en-us'
                            ).transform(this.commonProperties[name], 'short');
                        }
                    }
                }
            }
        }
    }

    hasCommonProperties(): boolean {
        return JSON.stringify(this.commonProperties) !== '{}';
    }
}
