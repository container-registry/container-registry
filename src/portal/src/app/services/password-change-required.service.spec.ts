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
});
