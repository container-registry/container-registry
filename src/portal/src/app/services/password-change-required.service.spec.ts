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
import { PasswordChangeRequiredService } from './password-change-required.service';

describe('PasswordChangeRequiredService', () => {
    const required = {
        errors: [{ code: 'PASSWORD_CHANGE_REQUIRED', message: 'x' }],
    };

    it('flags a 403 carrying PASSWORD_CHANGE_REQUIRED', () => {
        const service = new PasswordChangeRequiredService();
        service.check({ status: 403, error: required });
        expect(service.required$.value).toBeTrue();
    });

    it('reads the error from a text body', () => {
        const service = new PasswordChangeRequiredService();
        service.check({ status: 403, error: JSON.stringify(required) });
        expect(service.required$.value).toBeTrue();
    });

    it('ignores other errors', () => {
        const service = new PasswordChangeRequiredService();
        service.check({ status: 401, error: required });
        service.check({
            status: 403,
            error: { errors: [{ code: 'FORBIDDEN' }] },
        });
        service.check({ status: 403, error: 'CSRF token invalid' });
        expect(service.required$.value).toBeFalse();
    });

    it('ignores a 403 whose errors is not an array', () => {
        const service = new PasswordChangeRequiredService();
        expect(() =>
            service.check({ status: 403, error: { errors: 'denied' } })
        ).not.toThrow();
        expect(service.required$.value).toBeFalse();
    });
});
