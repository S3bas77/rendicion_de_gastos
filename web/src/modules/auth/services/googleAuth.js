import { googleOneTap, decodeCredential } from 'vue3-google-login';
import { SESSION_STORAGE_KEYS as SK } from '@/config/appConfig';
import { setTokenAfterLogin } from '@/shared/services/tokenManager'; // ⬅️ NUEVO

export async function login() {
    const response = await googleOneTap();
    const idToken = response?.credential;
    if (!idToken) throw new Error('No se recibió id_token de Google');

    const payload = decodeCredential(idToken); // { exp, ... }

    localStorage.setItem(SK.PROVIDER, 'google');
    localStorage.setItem(SK.TOKEN, idToken);

    const user = {
        email: payload.email,
        name: payload.name,
        given_name: payload.given_name,
        picture: payload.picture,
        sub: payload.sub
    };
    localStorage.setItem('app-user-info', JSON.stringify(user));
    if (user.name) localStorage.setItem('app-user-name', user.name);

    // ⬅️ NUEVO: notifica al Token Manager
    const expSec = typeof payload.exp === 'number' ? payload.exp : null;
    setTokenAfterLogin({ token: idToken, refresh: null, expSec, provider: 'google' });

    return user;
}

export function checkToken() {
    const token = localStorage.getItem(SK.TOKEN);
    if (!token) return false;
    try {
        const parts = token.split('.');
        if (parts.length !== 3) return true;
        const payload = JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
        if (typeof payload.exp === 'number') {
            const now = Math.floor(Date.now() / 1000);
            return payload.exp > now + 30;
        }
        return true;
    } catch {
        return true;
    }
}

/** ⬅️ NUEVO: reobtiene id_token de forma silenciosa (si se puede) */
export async function refrescarToken() {
    // Mejor esfuerzo: vuelve a ejecutar One Tap (puede mostrar mini prompt)
    const response = await googleOneTap({ cancel_on_tap_outside: false });
    const idToken = response?.credential || null;
    if (!idToken) return null;
    // actualiza storage/manager
    const payload = decodeCredential(idToken);
    localStorage.setItem(SK.TOKEN, idToken);
    const expSec = typeof payload.exp === 'number' ? payload.exp : null;
    setTokenAfterLogin({ token: idToken, refresh: null, expSec, provider: 'google' });
    return idToken;
}

export function logout() {
    if (window.google?.accounts?.id) {
        window.google.accounts.id.disableAutoSelect();
    }
    localStorage.removeItem(SK.TOKEN);
    localStorage.removeItem('app-user-info');
    localStorage.removeItem('app-user-name');
    localStorage.setItem(SK.PROVIDER, 'local');
}

export default { login, checkToken, refrescarToken, logout };
