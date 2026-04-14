import httpClient from '@/shared/services/httpClient';
import Usuario from '../models/UsuarioModel';

// --- Normaliza éxito ---
function normalizeSuccess(res) {
    const payload = res?.data;
    if (!payload || payload.success === false) {
        const m = payload?.message || 'Error en la respuesta del servidor';
        const err = new Error(m);
        err.status = res?.status || 500;
        throw err;
    }
    const data = payload.data ?? payload;
    if (Array.isArray(data)) return data.map((x) => new Usuario(x));
    return new Usuario(data);
}

// --- Normaliza error (status + fields mapeados) ---
function normalizeError(error) {
    const status = error?.response?.status;
    const data = error?.response?.data;
    const err = new Error(data?.message || error?.message || 'Error en la respuesta del servidor');
    err.status = status;
    err.details = Array.isArray(data?.error) ? data.error : [];
    return err;
}

export const getAll = async () => {
    try {
        const res = await httpClient.get('/admin/usuarios');
        return normalizeSuccess(res);
    } catch (e) {
        throw normalizeError(e);
    }
};

export const getById = async (id) => {
    try {
        const res = await httpClient.get(`/admin/usuario/${id}`);
        return normalizeSuccess(res);
    } catch (e) {
        throw normalizeError(e);
    }
};

// NUEVO: obtener usuario por correo
export const getByEmail = async (email) => {
    const encoded = encodeURIComponent(
        String(email || '')
            .trim()
            .toLowerCase()
    );
    try {
        const res = await httpClient.get(`/admin/usuario/email/${encoded}`);
        // si existe, normalizamos igual que getById
        return normalizeSuccess(res);
    } catch (e) {
        // si el backend devuelve 404 cuando no existe, lo convertimos a null
        if (e?.response?.status === 404) {
            return null;
        }
        throw normalizeError(e);
    }
};

export const create = async (data) => {
    try {
        const res = await httpClient.post('/admin/usuario', sanitizeUserInput(data));
        return normalizeSuccess(res);
    } catch (e) {
        throw normalizeError(e);
    }
};

export const update = async (id, data) => {
    try {
        const res = await httpClient.put(`/admin/usuario/${id}`, sanitizeUserInput(data));
        return normalizeSuccess(res);
    } catch (e) {
        throw normalizeError(e);
    }
};

function sanitizeUserInput(data) {
    const out = { ...data };

    if (out.username) out.username = String(out.username).trim().toLowerCase();
    if (out.correo) out.correo = String(out.correo).trim().toLowerCase();
    if (out.nombre_completo) out.nombre_completo = String(out.nombre_completo).trim();

    delete out.pass;
    delete out.password;
    delete out.grupos;
    delete out.full_name;

    if (out.business_unit_id != null) {
        out.business_unit_id = Number(out.business_unit_id) || null;
    }

    return out;
}

export const deleteFinal = async (id) => {
    try {
        const res = await httpClient.delete(`/admin/usuario/${id}`);
        return normalizeSuccess(res);
    } catch (e) {
        throw normalizeError(e);
    }
};

async function findBySapCode(sapCode) {
    const code = String(sapCode || '').trim();
    if (!code) return null;

    try {
        const res = await httpClient.get('/admin/usuario/search', {
            params: { sap_codigo_empleado: code }
        });
        // El backend retorna { success, message, data }
        return res?.data?.data ?? res?.data ?? null;
    } catch (err) {
        // Si no existe, el backend responde 404 → devolvemos null
        const status = err?.response?.status;
        if (status === 404) return null;
        // Otros errores sí los propagamos
        throw err;
    }
}

async function existsBySapCode(sapCode, excludeId) {
    const params = { sap_codigo_empleado: String(sapCode || '').trim() };
    if (excludeId) params.exclude_id = excludeId; // solo si hay número

    const res = await httpClient.get('/admin/usuario/exists', { params });
    const data = res?.data?.data ?? res?.data;
    return Boolean(data?.exists);
}
async function usersGroup(groupId,businessUnitId) {
    try {
        const res = await httpClient.get(`/admin/usuario/group/${groupId}/business-unit/${businessUnitId}`);
        return normalizeSuccess(res);
    } catch (e) {
        throw normalizeError(e);
    }
}

export default {
    getAll,
    getById,
    getByEmail, // <- aquí lo exponemos
    create,
    update,
    deleteFinal,
    findBySapCode,
    existsBySapCode,
    usersGroup
};
