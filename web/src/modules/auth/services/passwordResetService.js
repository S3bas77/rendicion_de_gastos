// src/modules/auth/services/passwordResetService.js
import httpClient from '@/shared/services/httpClient';

function normalizeError(error) {
    const status = error?.response?.status;
    const data = error?.response?.data;
    const err = new Error(data?.message || error?.message || 'Error en la solicitud');
    err.status = status;
    err.details = Array.isArray(data?.error) ? data.error : [];
    return err;
}

// POST /admin/auth/password-reset/request  { email }
export async function requestPasswordReset(email) {
    try {
        const res = await httpClient.post('/admin/auth/password-reset/request', { email });
        // backend responde con success:true + message
        return res?.data;
    } catch (e) {
        throw normalizeError(e);
    }
}

// POST /admin/auth/password-reset/confirm  { token, password, confirm }
export async function confirmPasswordReset({ token, password, confirm }) {
    try {
        const res = await httpClient.post('/admin/auth/password-reset/confirm', {
            token,
            password,
            confirm
        });
        return res?.data;
    } catch (e) {
        throw normalizeError(e);
    }
}

export default { requestPasswordReset, confirmPasswordReset };
