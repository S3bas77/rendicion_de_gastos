// src/shared/services/tokenManager.ts
import httpClient from '@/shared/services/httpClient';
import { SESSION_STORAGE_KEYS as SK } from '@/config/appConfig';

type InitOpts = {
  debug?: boolean;
  tag?: string;
  safetyWindowSec?: number;   // segundos de anticipación para refrescar
  firstCycleMin?: number;     // fallback 1er ciclo
  nextCyclesMin?: number;     // fallback ciclos siguientes
};

// =============== CONFIG & KEYS ===============
const REFRESH_ENDPOINT = '/admin/usuario/refresh';

const K = {
  TOKEN:        SK?.TOKEN    || 'app-token',
  REFRESH:                      'app-refresh-token',
  EXP:                          'app-token-expiry',       // usado por el scheduler
  REFRESH_EXP:                  'app-refresh-expiry',     // epoch del refresh
  TOKEN_TYPE:                   'app-token-type',         // 'Bearer'
  PROVIDER:     SK?.PROVIDER || 'app-provider',
};

const POLICY = {
  FIRST: 'app-policy-first-min',
  NEXT:  'app-policy-next-min',
  CYCLE: 'app-policy-cycle', // 'access' | 'refresh' (semántica / scheduling)
};

// Bandera persistida: desde el 2º ciclo (primer refresh hecho) usar REFRESH en negocio
const USE_REFRESH_FLAG = 'app-use-refresh-bearer';

// =============== ESTADO INTERNO ===============
let DEBUG = false;
let TAG = 'auth';
let SAFETY_WINDOW_SEC = 10;
let FIRST_CYCLE_MIN = 15;
let NEXT_CYCLES_MIN = 30;
let CYCLE: 'access' | 'refresh' = 'access';

let refreshTimer: number | null = null;
let isRefreshing = false;
let refreshPromise: Promise<string> | null = null;
let SUSPENDED = false;
let interceptorsInstalled = false;
let LAST_TOKEN_TYPE: string = 'Bearer';

// =============== LOG HELPERS ===============
function L(...args: any[]) {
  if (!DEBUG) return;
  const time = new Date().toISOString().split('T')[1]?.replace('Z', '');
  console.warn(`[${TAG}] ${time}`, ...args);
}
function tail(t?: string | null) {
  if (!t) return '(null)';
  return t.length > 10 ? t.slice(-10) : t;
}



// =============== HELPERS ===============
function resolveDebugFlag(opts?: InitOpts) {
  const win = (globalThis as any).__TOKEN_DEBUG ? true : false;
  const ls = localStorage.getItem('TOKEN_DEBUG') === '1';
  return !!(opts?.debug || win || ls);
}
function resolveSafetyWindow(opts?: InitOpts) {
  if (typeof opts?.safetyWindowSec === 'number' && opts.safetyWindowSec >= 0) return opts.safetyWindowSec;
  const win = Number((globalThis as any).__TOKEN_SAFETY);
  if (Number.isFinite(win) && win >= 0) return win;
  const ls = Number(localStorage.getItem('TOKEN_SAFETY'));
  if (Number.isFinite(ls) && ls >= 0) return ls;
  return SAFETY_WINDOW_SEC;
}

/** Base64URL safe decode para leer exp de un JWT */
function parseJwtExpSec(token: string): number | null {
  try {
    const parts = token?.split('.') || [];
    if (parts.length !== 3) return null;
    let payload = parts[1].replace(/-/g, '+').replace(/_/g, '/');
    payload = payload.padEnd(Math.ceil(payload.length / 4) * 4, '=');
    const json = JSON.parse(atob(payload));
    return typeof json.exp === 'number' ? json.exp : null;
  } catch {
    return null;
  }
}

function readStorage() {
  const token = localStorage.getItem(K.TOKEN) || null;
  const refresh = localStorage.getItem(K.REFRESH) || null;
  const expStr = localStorage.getItem(K.EXP) || '';
  const refreshExpStr = localStorage.getItem(K.REFRESH_EXP) || '';
  const tokenType = localStorage.getItem(K.TOKEN_TYPE) || 'Bearer';
  const exp = expStr ? Number(expStr) : null;
  const refreshExp = refreshExpStr ? Number(refreshExpStr) : null;
  const provider = localStorage.getItem(K.PROVIDER) || 'local';
  return { token, refresh, exp, refreshExp, tokenType, provider };
}

function clearStorageForAuth() {
  localStorage.removeItem(K.TOKEN);
  localStorage.removeItem(K.REFRESH);
  localStorage.removeItem(K.EXP);
  localStorage.removeItem(K.REFRESH_EXP);
  localStorage.removeItem(K.TOKEN_TYPE);
  localStorage.removeItem(USE_REFRESH_FLAG);
  setAuthHeader(null, null);
  L('clearStorageForAuth');
}

function setAuthHeader(token: string | null, tokenType?: string | null) {
  try {
    if (token && (tokenType || LAST_TOKEN_TYPE)) {
      LAST_TOKEN_TYPE = tokenType || LAST_TOKEN_TYPE || 'Bearer';
      (httpClient as any).defaults.headers.common['Authorization'] = `${LAST_TOKEN_TYPE} ${token}`;
      L('auth header set', LAST_TOKEN_TYPE, `(tail=${tail(token)})`);
    } else {
      delete (httpClient as any).defaults.headers.common['Authorization'];
      L('auth header cleared');
    }
  } catch (e) {
    console.error('[token] setAuthHeader error:', e);
  }
}

function shouldUseRefreshBearer(): boolean {
  return localStorage.getItem(USE_REFRESH_FLAG) === '1';
}

/** Decide de forma dura qué bearer mandar a negocio: flag => REFRESH; si no => ACCESS */
function chooseBearer(): { bearer: string | null; kind: 'ACCESS' | 'REFRESH'; tokenType: string } {
  const { token, refresh, tokenType } = readStorage();
  const useRefresh = shouldUseRefreshBearer();
  const bearer = useRefresh ? (refresh ?? token) : token;
  return {
    bearer: bearer || null,
    kind: useRefresh ? 'REFRESH' : 'ACCESS',
    tokenType: tokenType || 'Bearer',
  };
}

function writeStorage(
  token: string,
  refresh: string | null,
  expSec: number | null,              // ← scheduler usa esto
  tokenType?: string | null,
  refreshExpSec?: number | null
) {
  localStorage.setItem(K.TOKEN, token);
  if (refresh) localStorage.setItem(K.REFRESH, refresh);
  if (typeof expSec === 'number') localStorage.setItem(K.EXP, String(expSec));
  if (typeof tokenType === 'string' && tokenType) localStorage.setItem(K.TOKEN_TYPE, tokenType);
  if (typeof refreshExpSec === 'number') localStorage.setItem(K.REFRESH_EXP, String(refreshExpSec));

  // Ajusta el default Authorization según la bandera (cinta extra)
  const useRefresh = shouldUseRefreshBearer();
  const chosen = useRefresh ? (refresh ?? token) : token;
  setAuthHeader(chosen, tokenType || localStorage.getItem(K.TOKEN_TYPE) || 'Bearer');

  L('writeStorage', {
    hasToken: !!token,
    hasRefresh: !!refresh,
    expSec,
    tokenType: tokenType || localStorage.getItem(K.TOKEN_TYPE),
    refreshExpSec,
    defaultAuthUsing: useRefresh ? 'REFRESH' : 'ACCESS',
  });
}

// --- Política persistida (solo scheduling) ---
function readPolicyFromStorage() {
  const f = Number(localStorage.getItem(POLICY.FIRST));
  const n = Number(localStorage.getItem(POLICY.NEXT));
  const c = String(localStorage.getItem(POLICY.CYCLE) || '') as 'access' | 'refresh';
  return {
    first: Number.isFinite(f) ? f : null,
    next: Number.isFinite(n) ? n : null,
    cycle: c === 'access' || c === 'refresh' ? c : null,
  };
}
function writePolicyToStorage(first?: number | null, next?: number | null, cycle?: 'access' | 'refresh') {
  if (typeof first === 'number') localStorage.setItem(POLICY.FIRST, String(first));
  if (typeof next === 'number')  localStorage.setItem(POLICY.NEXT,  String(next));
  if (cycle) localStorage.setItem(POLICY.CYCLE, cycle);
}
function setCycle(c: 'access' | 'refresh') {
  CYCLE = c;
  writePolicyToStorage(undefined, undefined, c);
  L('cycle ->', c);
}

// =============== SCHEDULER ===============
// Agenda por K.EXP. Tras 1er refresh guardamos refreshExp (8m) aquí.
function scheduleProactiveRefresh() {
  if (SUSPENDED) { L('schedule skipped: suspended'); return; }
  if (refreshTimer) clearTimeout(refreshTimer);

  const { exp } = readStorage();
  const now = Math.floor(Date.now() / 1000);

  if (typeof exp === 'number' && Number.isFinite(exp)) {
    const delaySec = Math.max(0, exp - now - SAFETY_WINDOW_SEC);
    const ms = Math.max(0, delaySec * 1000);
    refreshTimer = window.setTimeout(() => {
      L('proactive refresh firing (by stored exp)', { exp, now, safety: SAFETY_WINDOW_SEC, cycle: CYCLE });
      refreshToken().catch((e) => L('proactive refresh skipped', e?.message || e));
    }, ms);
    L('proactive by stored exp in', `${delaySec}s`);
    return;
  }

  // Fallback por minutos
  const totalSec = (CYCLE === 'access' ? FIRST_CYCLE_MIN : NEXT_CYCLES_MIN) * 60;
  const delaySec = Math.max(0, totalSec - SAFETY_WINDOW_SEC);
  refreshTimer = window.setTimeout(() => {
    L('proactive refresh firing (by minutes)', { cycle: CYCLE, totalSec });
    refreshToken().catch((e) => L('proactive refresh skipped', e?.message || e));
  }, delaySec * 1000);
  L('proactive (minutes) in', `${delaySec}s`, `(cycle: ${CYCLE} total: ${totalSec}s)`);
}

// =============== REFRESH FLOWS ===============
async function refreshGoogleIdToken(): Promise<{ token: string; expSec: number | null }> {
  L('refreshGoogleIdToken start');
  const mod = await import('@/modules/auth/services/googleAuth');
  if (typeof (mod as any).refrescarToken !== 'function') throw new Error('Google refrescarToken no disponible');
  const token = await (mod as any).refrescarToken();
  if (!token) throw new Error('No se obtuvo nuevo id_token');
  const expSec = parseJwtExpSec(token);
  L('refreshGoogleIdToken success', { expSec });
  return { token, expSec };
}

// Logs seguros
function maskToken(t?: string | null) {
  if (!t) return '(null)';
  if (t.length <= 14) return t.replace(/.(?=.{4})/g, '•');
  return `${t.slice(0,8)}…${t.slice(-6)}`;
}

// Refresh local por fetch para no pisar headers ni interceptores
async function refreshLocalToken(): Promise<{
  token: string;
  refresh?: string | null;
  expSec: number | null;             // access exp
  tokenType?: string | null;
  refreshExpSec?: number | null;     // refresh exp
}> {
  const { refresh, tokenType: currentType } = readStorage();
  if (!refresh) throw new Error('No hay refresh_token');

  const baseURL = (httpClient as any)?.defaults?.baseURL || '';
  const url = `${baseURL || ''}${REFRESH_ENDPOINT}`;

  L('refreshLocalToken POST (fetch)', url, { authHeader: `${currentType || 'Bearer'} ${maskToken(refresh)}` });

  const res = await fetch(url, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `${currentType || 'Bearer'} ${refresh}`,
    },
    credentials: 'omit', // sin cookies → evita CORS con '*'
    body: JSON.stringify({ refresh_token: refresh }),
  });

  if (!res.ok) {
    let txt = '';
    try { txt = await res.text(); } catch {}
    L('refresh response not ok', res.status, txt?.slice(0,500));
    throw new Error(`Refresh no exitoso (${res.status})`);
  }

  const raw = await res.json().catch(() => ({} as any));
  const payload = raw?.data ?? raw;

  const newToken =
    payload?.access_token ?? payload?.token ?? payload?.jwt ?? payload?.accessToken ?? null;
  if (!newToken) throw new Error('Backend no devolvió nuevo token');

  const newRefresh =
    payload?.refresh_token ?? payload?.refreshToken ?? refresh;

  const tokenType =
    payload?.token_type ?? localStorage.getItem(K.TOKEN_TYPE) ?? 'Bearer';

  const nowSec = Math.floor(Date.now() / 1000);
  const expFromJwt = parseJwtExpSec(newToken);
  let expSec: number | null =
    (Number.isFinite(expFromJwt) ? (expFromJwt as number) : null) ??
    (typeof payload?.exp === 'number' ? payload.exp : null) ??
    (typeof payload?.expires_in === 'number' ? nowSec + Number(payload?.expires_in) : null);

  let refreshExpSec: number | null = null;
  if (typeof payload?.refresh_expires_in === 'number') {
    refreshExpSec = nowSec + Number(payload.refresh_expires_in);
  } else if (typeof newRefresh === 'string') {
    const dec = parseJwtExpSec(newRefresh);
    if (Number.isFinite(dec)) refreshExpSec = dec!;
  }

  L('refreshLocalToken success', {
    sentAuthWith: `Bearer ${maskToken(refresh)}`,
    storedNewRefresh: maskToken(newRefresh),
    accessExpSec: expSec,
    refreshExpSec
  });

  return { token: newToken, refresh: newRefresh, expSec, tokenType, refreshExpSec };
}

// ===== Header helpers a prueba de pisadas =====
function forceAuthOnConfig(config: any, bearerStr: string | null) {
  // Normaliza a AxiosHeaders si existe
  const H = (config.headers = (config.headers && (config.headers as any).set)
    ? config.headers
    : (typeof (window as any).AxiosHeaders !== 'undefined'
        ? (window as any).AxiosHeaders.from(config.headers || {})
        : (config.headers || {})));

  // 1) Borra variantes previas
  try {
    if (typeof (H as any).delete === 'function') {
      (H as any).delete('Authorization');
      (H as any).delete('authorization');
    } else {
      delete (H as any).Authorization;
      delete (H as any).authorization;
    }
  } catch {}

  // 2) Setea el header correcto
  if (bearerStr) {
    try {
      if (typeof (H as any).set === 'function') {
        (H as any).set('Authorization', bearerStr);
      } else {
        (H as any).Authorization = bearerStr;
      }
    } catch {
      (H as any).Authorization = bearerStr;
    }
  }

  // 3) Doble candado: alinear también el default del instance
  try {
    (httpClient as any).defaults = (httpClient as any).defaults || {};
    (httpClient as any).defaults.headers = (httpClient as any).defaults.headers || {};
    (httpClient as any).defaults.headers.common = (httpClient as any).defaults.headers.common || {};
    if (bearerStr) {
      (httpClient as any).defaults.headers.common['Authorization'] = bearerStr;
    } else {
      delete (httpClient as any).defaults.headers.common['Authorization'];
    }
  } catch {}

  return H;
}

function readFinalAuthFromHeaders(H: any): string | undefined {
  try {
    return typeof (H as any).get === 'function'
      ? (H as any).get('Authorization')
      : (H as any).Authorization;
  } catch {
    return (H as any).Authorization;
  }
}

// =============== CORE API ===============
export function refreshToken(): Promise<string> {
  if (SUSPENDED) return Promise.reject(new Error('suspended'));
  if (isRefreshing && refreshPromise) return refreshPromise;

  const { provider, refresh } = readStorage();
  if (provider !== 'google' && !refresh) return Promise.reject(new Error('no-refresh-token'));

  isRefreshing = true;

  const p = (async () => {
    L('refreshToken start', { provider });

    if (provider === 'google') {
      const { token, expSec } = await refreshGoogleIdToken();

      // 2º ciclo: fuerza usar REFRESH en negocio
      localStorage.setItem(USE_REFRESH_FLAG, '1');
      setCycle('refresh');

      writeStorage(token, null, expSec, 'Bearer', null);

      // Si hubiera refresh en storage, fija default a REFRESH (cinta extra)
      const { refresh: r2, tokenType } = readStorage();
      if (r2) setAuthHeader(r2, tokenType);

      scheduleProactiveRefresh();
      L('refreshToken done (google)');
      return token;
    } else {
      const { token, refresh, expSec, tokenType, refreshExpSec } = await refreshLocalToken();

      // 2º ciclo: fuerza usar REFRESH en negocio
      localStorage.setItem(USE_REFRESH_FLAG, '1');
      setCycle('refresh');

      // Usar refresh_expires_in (8m) como "exp" efectivo del scheduler
      const effectiveExpSec = (typeof refreshExpSec === 'number' && Number.isFinite(refreshExpSec))
        ? refreshExpSec
        : expSec;

      writeStorage(
        token,
        refresh ?? null,
        effectiveExpSec,                 // ← scheduler esperará ~8 min
        tokenType ?? undefined,
        refreshExpSec ?? undefined
      );

      // Cinta extra: setea default Authorization explícitamente al REFRESH
      if (refresh) setAuthHeader(refresh, tokenType || 'Bearer');

      scheduleProactiveRefresh();
      L('refreshToken done (local)', { effectiveExpSec, accessExpSec: expSec, refreshExpSec });
      return token;
    }
  })();

  refreshPromise = p;
  p.finally(() => { isRefreshing = false; refreshPromise = null; L('refreshToken settled (cleanup)'); });
  return p;
}

/**
 * Llamar inmediatamente tras login.
 * Primer ciclo: negocio usa ACCESS. (Flag se enciende recién tras el primer refresh)
 */
export function setTokenAfterLogin(opts: {
  token: string;
  refresh?: string | null;
  expSec?: number | null;             // epoch del access (si lo tienes)
  refreshExpSec?: number | null;      // epoch del refresh (se guarda, pero NO se usa para programar aún)
  provider?: 'local' | 'google';
  tokenType?: string;                 // 'Bearer'
}) {
  if (opts.provider) localStorage.setItem(K.PROVIDER, opts.provider);
  if (opts.tokenType) localStorage.setItem(K.TOKEN_TYPE, opts.tokenType);

  // 1er ciclo: aseguramos usar ACCESS en negocio
  localStorage.removeItem(USE_REFRESH_FLAG);
  setCycle('access');

  // **Clave**: en el primer ciclo programamos por el ACCESS (no por el refresh)
  // Si no viene expSec, intentamos decodificarlo del JWT
  let accessExpInit: number | null =
    typeof opts.expSec === 'number' && Number.isFinite(opts.expSec)
      ? opts.expSec
      : parseJwtExpSec(opts.token); // puede ser null si el token no tiene exp legible

  // Guardamos también el refreshExp para usarlo recién tras el primer refresh
  const refreshExpInit =
    typeof opts.refreshExpSec === 'number' && Number.isFinite(opts.refreshExpSec)
      ? opts.refreshExpSec
      : null;

  // K.EXP (usado por el scheduler) = **accessExpInit** en 1er ciclo
  writeStorage(
    opts.token,
    opts.refresh ?? null,
    accessExpInit,                    // ← programa por ACCESS
    opts.tokenType ?? undefined,
    refreshExpInit                    // ← solo se guarda, se usará en 2º ciclo
  );

  scheduleProactiveRefresh();
  L('setTokenAfterLogin', { accessExpInit, refreshExpInit });
}

// =============== INIT ===============
export function initTokenManager(opts?: InitOpts & { firstCycleMin?: number; nextCyclesMin?: number }) {
  DEBUG = resolveDebugFlag(opts);
  TAG = opts?.tag || 'auth';
  SAFETY_WINDOW_SEC = resolveSafetyWindow(opts);


  // Política: opts > storage > defaults (solo scheduling)
  const saved = readPolicyFromStorage();
  FIRST_CYCLE_MIN = (typeof opts?.firstCycleMin === 'number') ? Math.max(0, Math.floor(opts.firstCycleMin)) : (saved.first ?? FIRST_CYCLE_MIN);
  NEXT_CYCLES_MIN = (typeof opts?.nextCyclesMin === 'number') ? Math.max(0, Math.floor(opts.nextCyclesMin)) : (saved.next ?? NEXT_CYCLES_MIN);
  if (saved.cycle) CYCLE = saved.cycle;
  writePolicyToStorage(FIRST_CYCLE_MIN, NEXT_CYCLES_MIN, CYCLE);

  const { token, exp, provider } = readStorage();

  // Ajusta el default Authorization según la bandera dura
  const ch = chooseBearer();
  setAuthHeader(ch.bearer, ch.tokenType);

  if (exp) {
    const now = Math.floor(Date.now() / 1000);
    L('boot with token', { provider, hasToken: !!token, exp, delta: `${exp - now}s` });
  } else {
    L('boot without exp', { provider, hasToken: !!token });
  }

  scheduleProactiveRefresh();

  if (!interceptorsInstalled) {
    // ===== REQUEST =====
    httpClient.interceptors.request.use((config: any) => {
      const urlStr = String(config?.url || '');

      // No tocar la request del refresh (va por fetch con REFRESH)
      if ((config as any).__isRefreshRequest || /\/admin\/usuario\/refresh$/i.test(urlStr)) {
        L('request (refresh) — headers intactos', config.method?.toUpperCase(), config.url);
        return config;
      }

      const { bearer, tokenType, kind } = chooseBearer();
      const bearerStr = bearer ? `${tokenType || 'Bearer'} ${bearer}` : null;

      const H = forceAuthOnConfig(config, bearerStr);
      const finalAuth = readFinalAuthFromHeaders(H);
      const tailFinal = finalAuth ? String(finalAuth).split(' ').pop()?.slice(-10) : '(none)';

      L('request', config.method?.toUpperCase(), config.url, { using: kind, tail: tailFinal });
      return config;
    });

    // ===== RESPONSE =====
    httpClient.interceptors.response.use(
      (resp: any) => resp,
      async (error: any) => {
        const original = error?.config || {};
        const status = error?.response?.status;
        const isRefreshReq = original?.__isRefreshRequest === true;
        const urlStr = String(original?.url || '');
        const isAuthEndpoint = /\/admin\/usuario\/(login|refresh|change-password)/i.test(urlStr);

        L('response error', status, original.url, { isRefreshReq, SUSPENDED, isAuthEndpoint });

        if (isRefreshReq) {
          L('refresh endpoint failed; clearing auth');
          clearStorageForAuth();
          return Promise.reject(error);
        }
        if (SUSPENDED) return Promise.reject(error);

        // En negocio: ante 401, renueva y reintenta con la bandera dura (REFRESH tras el 1er refresh)
        if (status === 401 && !original.__isRetry && !isAuthEndpoint) {
          try {
            await refreshToken(); // rota tokens y enciende USE_REFRESH_FLAG
            const { bearer, tokenType, kind } = chooseBearer();
            const bearerStr = bearer ? `${tokenType || 'Bearer'} ${bearer}` : null;
            original.__isRetry = true;

            const H = forceAuthOnConfig(original, bearerStr);
            const finalAuth = readFinalAuthFromHeaders(H);
            const tailFinal = finalAuth ? String(finalAuth).split(' ').pop()?.slice(-10) : '(none)';

            L('retrying after refresh', original.url, { using: kind, tail: tailFinal });
            return httpClient(original);
          } catch {
            L('retry after refresh FAILED → clearing auth');
            clearStorageForAuth();
          }
        }
        return Promise.reject(error);
      }
    );

    interceptorsInstalled = true;
    L('interceptors installed');
  }
}

// =============== CONTROL / LIMPIEZA ===============
export function stopTokenManager() {
  if (refreshTimer) clearTimeout(refreshTimer);
  refreshTimer = null;
  isRefreshing = false;
  refreshPromise = null;
  L('stopTokenManager');
}

export function clearAuthCompletely() {
  stopTokenManager();
  clearStorageForAuth();
  localStorage.removeItem('app_last_activity');
  L('clearAuthCompletely');
}

export function setTokenManagerSuspended(v: boolean) {
  SUSPENDED = v;
  L('suspended =', v);
  if (v && refreshTimer) {
    clearTimeout(refreshTimer);
    refreshTimer = null;
  }
}
