// src/composables/useGoogleAuth.js
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import httpClient from '@/shared/services/httpClient';
import { SESSION_STORAGE_KEYS as SK } from '@/config/appConfig';
import { setTokenAfterLogin, setTokenManagerSuspended } from '@/shared/services/tokenManager';

function loadGoogleSDK() {
    return new Promise((res, rej) => {
        if (window.google?.accounts?.oauth2) return res();
        const s = document.createElement('script');
        s.src = 'https://accounts.google.com/gsi/client';
        s.async = true;
        s.defer = true;
        s.onload = () => res();
        s.onerror = (e) => rej(e);
        document.head.appendChild(s);
    });
}

function parseJwtExpSec(token) {
    try {
        const parts = token.split('.');
        if (parts.length !== 3) return null;
        const payload = JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
        return typeof payload.exp === 'number' ? payload.exp : null;
    } catch {
        return null;
    }
}

export function useGoogleAuth() {
    const isLoading = ref(false);
    const router = useRouter();
    const toast = useToast();

    async function signIn() {
        isLoading.value = true;
        try {
            await loadGoogleSDK();
        } catch {
            isLoading.value = false;
            return false;
        }

        let resolvePopup;
        const popupPromise = new Promise((r) => (resolvePopup = r));

        const callback = async (resp) => {
            if (resp?.error) {
                toast.add({ severity: 'warn', summary: 'Google', detail: 'Login cancelado', life: 2500 });
                resolvePopup(false);
                return;
            }
            try {
                const googleAccessToken = resp?.access_token;
                if (!googleAccessToken) throw new Error('Sin access_token de Google');

                // Intercambia el token de Google por TU token
                const ex = await httpClient.post(
                    '/admin/auth/google',
                    { access_token: googleAccessToken },
                    { headers: { 'X-Skip-Auth': true } }
                );

                const raw = ex?.data ?? ex;
                const data = raw?.data ?? raw;

                const appJWT = data?.access_token ?? data?.token ?? data?.jwt ?? data?.accessToken ?? null;
                const refresh = data?.refresh_token ?? data?.refreshToken ?? null;

                if (!appJWT) throw new Error('Backend no devolvió access token');

                // exp del backend o del JWT
                let expSec = null;
                if (typeof data?.exp === 'number') expSec = data.exp;
                else if (typeof data?.expires_in === 'number') expSec = Math.floor(Date.now() / 1000) + Number(data.expires_in);
                else if (data?.expires_at) {
                    const t = Date.parse(data.expires_at);
                    expSec = Number.isNaN(t) ? null : Math.floor(t / 1000);
                }
                if (!expSec) expSec = parseJwtExpSec(appJWT);

                // Perfil (opcional)
                const user = data?.usuario ?? data?.user ?? {};
                localStorage.setItem('app-user-info', JSON.stringify(user || {}));
                const displayName = user?.nombre_completo ?? user?.username ?? user?.name;
                if (displayName) localStorage.setItem('app-user-name', displayName);

                // ⚠️ CLAVE: usar provider LOCAL para que el manager vaya a /admin/usuario/refresh
                localStorage.setItem(SK.PROVIDER, 'local');
                localStorage.setItem(SK.TOKEN, appJWT);
                if (refresh) localStorage.setItem('app-refresh-token', refresh);
                if (expSec) localStorage.setItem('app-token-expiry', String(expSec));

                // Reactiva el manager y agenda el refresh proactivo
                setTokenManagerSuspended(false);
                setTokenAfterLogin({ token: appJWT, refresh, expSec, provider: 'local' });

                // (Opcional) guarda el access de Google en otra clave si lo necesitas
                localStorage.setItem('app-google-oauth-access', googleAccessToken);

                resolvePopup(true);
            } catch (e) {
                const status = e?.response?.status;
                if (status === 404) {
                    toast.add({ severity: 'error', summary: 'Acceso', detail: 'Usuario no registrado', life: 3500 });
                } else if (status === 403) {
                    toast.add({ severity: 'error', summary: 'Acceso', detail: 'Usuario inactivo', life: 3500 });
                } else if (status === 401) {
                    toast.add({ severity: 'error', summary: 'Google', detail: 'Token de Google inválido', life: 3500 });
                } else {
                    toast.add({ severity: 'error', summary: 'Google', detail: 'Error en login', life: 3500 });
                }
                resolvePopup(false);
            } finally {
                isLoading.value = false;
            }
        };

        const client = google.accounts.oauth2.initTokenClient({
            client_id: import.meta.env.VITE_GOOGLE_CLIENT_ID,
            scope: 'openid email profile',
            ux_mode: 'popup',
            callback
        });

        client.requestAccessToken();
        const ok = await popupPromise;
        return ok;
    }

    return { signIn, isLoading };
}
