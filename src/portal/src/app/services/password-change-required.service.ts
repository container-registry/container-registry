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
import { Injectable } from '@angular/core';
import { BehaviorSubject } from 'rxjs';

export const PASSWORD_CHANGE_REQUIRED_CODE = 'PASSWORD_CHANGE_REQUIRED';
// The server only asks for a change while the admin still has this password.
export const DEFAULT_ADMIN_PASSWORD = 'Harbor12345';

@Injectable({
    providedIn: 'root',
})
export class PasswordChangeRequiredService {
    readonly required$ = new BehaviorSubject<boolean>(false);

    check(error: any): void {
        let body = error?.error;
        if (typeof body === 'string') {
            try {
                body = JSON.parse(body);
            } catch {
                return;
            }
        }
        if (
            error?.status === 403 &&
            Array.isArray(body?.errors) &&
            body.errors.some(e => e?.code === PASSWORD_CHANGE_REQUIRED_CODE)
        ) {
            this.required$.next(true);
        }
    }

    reset(): void {
        this.required$.next(false);
    }
}
