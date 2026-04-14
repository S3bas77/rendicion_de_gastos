import httpClient from '@/shared/services/httpClient';
import { SESSION_STORAGE_KEYS as SK } from '@/config/appConfig';
import { setTokenAfterLogin } from '@/shared/services/tokenManager';

/** Base64URL → JSON seguro */
function decodeJwtPayload(jwt) {
  try {
    if (!jwt || typeof jwt !== 'string' || jwt.split('.').length !== 3) return null;
    const base64 = jwt.split('.')[1]
      .replace(/-/g, '+')
      .replace(/_/g, '/')
      .padEnd(Math.ceil((jwt.split('.')[1].length) / 4) * 4, '=');
    return JSON.parse(atob(base64));
  } catch {
    return null;
  }
}

async function loginWithCredentials(username, password) {
  const res = await httpClient.post('/admin/usuario/login', { username, password });
  const resp = res?.data ?? res;

  if (!resp || resp.success === false) {
    throw new Error(resp?.message || 'Error en login');
  }

  // Tu backend envuelve en { success, status, message, data: {...} }
  const payload = resp.data ?? {};

  // Tokens
  const token =
    payload.access_token ??
    payload.token ??
    payload.jwt ??
    null;

  if (!token) throw new Error('Token no recibido del backend');

  const refresh = payload.refresh_token ?? null;
  const tokenType = payload.token_type ?? 'Bearer';

  // Expiraciones → siempre guardamos epoch (segundos UNIX)
  const nowSec = Math.floor(Date.now() / 1000);
  const jwtPayload = decodeJwtPayload(token);
  const expFromJwt = Number.isFinite(jwtPayload?.exp) ? Number(jwtPayload.exp) : null;

  // Prioridad: exp del JWT > payload.exp absoluto > now + expires_in
  const accessExpEpoch =
    expFromJwt ??
    (Number.isFinite(payload?.exp) ? Number(payload.exp) : null) ??
    (Number.isFinite(payload?.expires_in) ? nowSec + Number(payload.expires_in) : null);

  const refreshExpEpoch =
    Number.isFinite(payload?.refresh_expires_in) ? nowSec + Number(payload.refresh_expires_in) : null;

  // Usuario (tu payload actual no lo envía; dejamos fallback vacío)
  let user =
    payload.usuario ??
    payload.user ??
    payload.usuarioDto ??
    payload.profile ??
    payload.usuarioResponse ??
    {};

  const mustChange = Boolean(
    payload.must_change_password ??
    user?.must_change_password ??
    user?.mustChangePassword ??
    user?.first_login ??
    (user?.last_password_changed_at ? false : null)
  ) || false;

  user = { ...user, must_change_password: mustChange };
  if (!user.name && !user.username && payload.username) user.username = payload.username;

  // Persistencia
  localStorage.setItem(SK.PROVIDER, 'local');
  localStorage.setItem(SK.TOKEN, token);
  localStorage.setItem('app-token-type', tokenType);

  if (refresh) localStorage.setItem('app-refresh-token', refresh);
  if (accessExpEpoch) localStorage.setItem('app-token-expiry', String(accessExpEpoch));
  if (refreshExpEpoch) localStorage.setItem('app-refresh-expiry', String(refreshExpEpoch));

  localStorage.setItem('app-user-info', JSON.stringify(user));
  if (user.name || user.username) {
    localStorage.setItem('app-user-name', user.name ?? user.username);
  }

  // Avisar al token manager (usa epoch segundos)
  setTokenAfterLogin({
    token,
    refresh,
    expSec: accessExpEpoch ?? null,         // ⬅️ exp del access token (epoch)
    refreshExpSec: refreshExpEpoch ?? null, // ⬅️ exp del refresh (epoch) si lo manejas
    provider: 'local',
    tokenType,
  });

  return { token, usuario: user };
}

function checkToken() {
  const token = localStorage.getItem(SK.TOKEN);
  return !!token; // el Token Manager se encarga del refresh/expiración
}

function refrescarToken() {
  // no-op: manejado por Token Manager
}

async function changePassword({ current, password, confirm }) {
  const { data } = await httpClient.post('/admin/usuario/change-password', { current, password, confirm });
  if (!data?.success) throw new Error(data?.message || 'No se pudo cambiar la contraseña');

  const user = JSON.parse(localStorage.getItem('app-user-info') || 'null') || {};
  user.must_change_password = false;
  user.last_password_changed_at = new Date().toISOString();
  localStorage.setItem('app-user-info', JSON.stringify(user));
  return true;
}

async function logout() {
  localStorage.removeItem(SK.TOKEN);
  localStorage.removeItem('app-token-type');
  localStorage.removeItem('app-refresh-token');
  localStorage.removeItem('app-token-expiry');
  localStorage.removeItem('app-refresh-expiry');
  localStorage.removeItem('app-user-info');

  // Si no usas Keycloak, igual redirige a tu página de salida
  window.location.href = import.meta.env.VITE_KEYCLOAK_LOGOUT_REDIRECT_URI || window.location.origin;
}

export { loginWithCredentials, checkToken, refrescarToken, changePassword, logout };
