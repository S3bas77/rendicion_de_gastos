// src/modules/auth/services/authService.js
import * as localAuth from './localAuth.js';
import * as keycloakAuth from './keycloakAuth.js'; // opcional
import * as googleAuth from './googleAuth.js'; // opcional
import { SESSION_STORAGE_KEYS as SK } from '@/config/appConfig';

/** Deducción genérica de exp (segundos UNIX) desde un JWT (si lo es) */
function parseJwtExpSec(token) {
    try {
        const parts = (token || '').split('.');
        if (parts.length !== 3) return null;
        const payload = JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
        return typeof payload.exp === 'number' ? payload.exp : null;
    } catch {
        return null;
    }
}

/** Normaliza cualquier forma de respuesta a { token, refresh, expSec, user } */
function normalizeResult(maybe) {
    const storedExp = Number(localStorage.getItem('app-token-expiry') || '') || null;

    // token & refresh desde resultado o storage
    const token = maybe?.token ?? maybe?.access_token ?? maybe?.jwt ?? localStorage.getItem(SK.TOKEN) ?? null;

    const refresh = maybe?.refresh ?? maybe?.refresh_token ?? localStorage.getItem('app-refresh-token') ?? null;

    // user (mejor esfuerzo)
    const user = maybe?.usuario ?? maybe?.user ?? JSON.parse(localStorage.getItem('app-user-info') || 'null') ?? {};

    // expiración: exp | expires_in | expires_at | expSec | storage | JWT.exp
    let expSec =
        (typeof maybe?.expSec === 'number' ? maybe.expSec : null) ??
        (typeof maybe?.exp === 'number' ? maybe.exp : null) ??
        (typeof maybe?.expires_in === 'number' ? Math.floor(Date.now() / 1000) + Number(maybe.expires_in) : null);

    if (!expSec && maybe?.expires_at) {
        const t = Date.parse(maybe.expires_at);
        expSec = Number.isNaN(t) ? null : Math.floor(t / 1000);
    }
    if (!expSec) expSec = storedExp;
    if (!expSec && token) expSec = parseJwtExpSec(token);

    return { token, refresh, expSec, user };
}

/**
 * Login unificado por proveedor.
 * Devuelve SIEMPRE { token, refresh, expSec, user } para que el caller llame setTokenAfterLogin(...)
 */
export async function loginWithProvider(provider, payload = {}) {
    const p = provider || localStorage.getItem(SK.PROVIDER) || 'local';

    switch (p) {
        case 'local': {
            // normaliza las credenciales que vengan del form
            const username = payload.username ?? payload.user ?? payload.email ?? payload.login ?? null;
            const password = payload.password ?? payload.pass ?? payload.pwd ?? null;
            if (!username || !password) throw new Error('Faltan credenciales (usuario/contraseña).');

            // hace el login con tu módulo local
            const res = await localAuth.loginWithCredentials(username, password);

            // fuerza provider=local en storage (por si quedó algo previo)
            localStorage.setItem(SK.PROVIDER, 'local');

            // devuelve normalizado
            return normalizeResult(res);
        }


        case 'keycloak': {
            if (typeof keycloakAuth.login !== 'function') {
                throw new Error('keycloakAuth.login no implementado');
            }
            const res = await keycloakAuth.login();
            return normalizeResult(res);
        }


        case 'google': {
            if (typeof googleAuth.login !== 'function') {
                throw new Error('googleAuth.login no implementado');
            }
            // OJO: en tu flujo actual con useGoogleAuth, el intercambio con backend y el llamado a setTokenAfterLogin
            // lo haces fuera de aquí. Esto queda por compatibilidad si alguna parte de la app llama authService.loginWithProvider('google').
            const res = await googleAuth.login();
            return normalizeResult(res);
        }


        default:
            throw new Error(`Proveedor no soportado: ${p}`);
    }
}

/** Helpers compartidos (si los usa tu router/guards) */
export function checkToken(providerName) {
    const name = providerName || localStorage.getItem(SK.PROVIDER) || 'local';
    switch (name) {
        case 'keycloak': return keycloakAuth.checkToken?.();
        case 'google':   return googleAuth.checkToken?.();
        default:         return localAuth.checkToken?.();
    }
}

export function refrescarToken(providerName) {
    const name = providerName || localStorage.getItem(SK.PROVIDER) || 'local';
    switch (name) {
        case 'keycloak': return keycloakAuth.refrescarToken?.();
        case 'google':   return googleAuth.refrescarToken?.();
        default:         return localAuth.refrescarToken?.();
    }
}

export function logout(providerName) {
    const name = providerName || localStorage.getItem(SK.PROVIDER) || 'local';
    switch (name) {
        case 'keycloak': return keycloakAuth.logout?.();
        case 'google':   return googleAuth.logout?.();
        default:         return localAuth.logout?.();
    }
}

export async function changePassword(payload) {
    return await localAuth.changePassword(payload);
}

// Opcionales
export function initKey() {
    return keycloakAuth.initKey?.();
}
export function login() {
    // por compatibilidad con código existente
    const name = localStorage.getItem(SK.PROVIDER) || 'local';
    switch (name) {
        case 'keycloak': return keycloakAuth.login?.();
        case 'google':   return googleAuth.login?.();
        default:         return localAuth.login?.();
    }
}

export default {
    loginWithProvider,
    checkToken,
    refrescarToken,
    logout,
    changePassword,
    initKey,
    login
};
