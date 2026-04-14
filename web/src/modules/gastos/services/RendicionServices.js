// src/modules/gastos/services/RendicionServices.js
import httpClient from '@/shared/services/httpClient';
import RendicionCabecera from '../models/RendicionCabeceraModel';
import RendicionDetalle from '../models/RendicionDetalleModel';

// ----- Helpers -----
const mapToCabecera = (data) => (Array.isArray(data) ? data.map((i) => new RendicionCabecera(i)) : new RendicionCabecera(data));
const mapToDetalle = (data) => (Array.isArray(data) ? data.map((i) => new RendicionDetalle(i)) : new RendicionDetalle(data));

const handleResponse = (response, mapper) => {
    if (response?.data?.success) {
        const data = response.data.data;
        return mapper ? mapper(data) : data;
    }
    throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

// ==============================
//      CABECERA (rendiciones)
// ==============================

// GET /gastos/rendiciones
export const listCabeceras = async (params = {}) => {
    try {
        const res = await httpClient.get('/gastos/rendiciones', { params });
        return handleResponse(res, (data) => mapToCabecera(Array.isArray(data) ? data : []));
    } catch (e) {
        handleError(e);
    }
};

// POST /gastos/rendiciones
export const createCabecera = async (payload) => {
    try {
        const res = await httpClient.post('/gastos/rendiciones', payload);
        return handleResponse(res, mapToCabecera);
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/{id}
export const getCabeceraById = async (id) => {
    try {
        const res = await httpClient.get(`/gastos/rendiciones/${id}`);
        return handleResponse(res, mapToCabecera);
    } catch (e) {
        handleError(e);
    }
};

// PUT /gastos/rendiciones/{id}
export const updateCabecera = async (id, payload) => {
    try {
        const res = await httpClient.put(`/gastos/rendiciones/${id}`, payload);
        return handleResponse(res, mapToCabecera);
    } catch (e) {
        handleError(e);
    }
};

// DELETE /gastos/rendiciones/{id}
export const deleteCabecera = async (id) => {
    try {
        const res = await httpClient.delete(`/gastos/rendiciones/${id}`);
        return res.data;
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/request/{request_number}
export const getCabeceraByRequestNumber = async (requestNumber) => {
    try {
        const res = await httpClient.get(`/gastos/rendiciones/request/${encodeURIComponent(requestNumber)}`);
        return handleResponse(res, mapToCabecera);
    } catch (e) {
        handleError(e);
    }
};

export const ensureCabeceraForRequest = async (requestNumber, defaults = {}) => {
    try {
        // 1) Intentar obtener
        const found = await getCabeceraByRequestNumber(requestNumber);
        return found; // ya mapeado a RendicionCabecera
    } catch (e) {
        const status = e?.response?.status || e?.status;
        if (status !== 404) throw e;

        // 2) Si no existe -> crear con los campos exactos que necesitas
        const nowISO = new Date().toISOString();
        const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
        const username = user?.username || 'system';

        // transformar 1-GG25-S-1000002 -> 1-GG25-R-1000002
        const rendicionNumber = String(requestNumber || '').replace(/-S-(\d+)$/i, '-R-$1');

        const payload = {
            date_created: nowISO,
            date_updated: nowISO,
            register_date: nowISO,
            estado_rendicion: 'EDITING',
            rendicion_number: rendicionNumber,
            request_number: requestNumber,
            status: 'A',
            user_created: username,
            user_updated: username,
            // si tu backend requiere algunos extras, los mezclas aquí:
            ...defaults
        };

        const created = await createCabecera(payload);
        return created; // mapeado a RendicionCabecera
    }
};

// ==============================
//          DETALLE
// ==============================

// GET /gastos/rendiciones/detalle
export const listDetalles = async (params = {}) => {
    try {
        const res = await httpClient.get('/gastos/rendiciones/detalle', { params });
        return handleResponse(res, (data) => mapToDetalle(Array.isArray(data) ? data : []));
    } catch (e) {
        handleError(e);
    }
};

// POST /gastos/rendiciones/detalle
export const createDetalle = async (payload) => {
    try {
        const res = await httpClient.post('/gastos/rendiciones/detalle', payload);
        return handleResponse(res, mapToDetalle);
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/detalle/{id}
export const getDetalleById = async (id) => {
    try {
        const res = await httpClient.get(`/gastos/rendiciones/detalle/${id}`);
        return handleResponse(res, mapToDetalle);
    } catch (e) {
        handleError(e);
    }
};

// PUT /gastos/rendiciones/detalle/{id}
export const updateDetalle = async (id, payload) => {
    try {
        const res = await httpClient.put(`/gastos/rendiciones/detalle/${id}`, payload);
        return handleResponse(res, mapToDetalle);
    } catch (e) {
        handleError(e);
    }
};

// DELETE /gastos/rendiciones/detalle/{id}
export const deleteDetalle = async (id) => {
    try {
        const res = await httpClient.delete(`/gastos/rendiciones/detalle/${id}`);
        return res.data;
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/{cabecera_id}/detalles
export const getDetallesByCabeceraId = async (cabeceraId) => {
    try {
        const res = await httpClient.get(`/gastos/rendiciones/${cabeceraId}/detalles`);
        return handleResponse(res, (data) => mapToDetalle(Array.isArray(data) ? data : []));
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/detalle/by-user?user_created=...
export const listDetallesByUserCreated = async (userCreated) => {
    if (!userCreated || String(userCreated).trim().length === 0) {
        throw new Error("El parámetro 'userCreated' es requerido");
    }
    try {
        const res = await httpClient.get('/gastos/rendiciones/detalle/by-user', {
            params: { user_created: userCreated }
        });
        return handleResponse(res, (data) => mapToDetalle(Array.isArray(data) ? data : []));
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/detalle/by-parent?parent_tipo=...
export const listDetallesByParent = async (parentTipo) => {
    if (!parentTipo || String(parentTipo).trim().length === 0) {
        throw new Error("El parámetro 'parentTipo' es requerido");
    }
    try {
        const res = await httpClient.get('/gastos/rendiciones/detalle/by-parent', {
            params: { parent_tipo: parentTipo }
        });
        return handleResponse(res, (data) => mapToDetalle(Array.isArray(data) ? data : []));
    } catch (e) {
        handleError(e);
    }
};

// GET /gastos/rendiciones/detalle/by-user-parent?user_created=...&parent_tipo=...
export const listDetallesByUserAndParent = async (userCreated, parentTipo) => {
    if (!userCreated || String(userCreated).trim().length === 0) {
        throw new Error("El parámetro 'userCreated' es requerido");
    }
    if (!parentTipo || String(parentTipo).trim().length === 0) {
        throw new Error("El parámetro 'parentTipo' es requerido");
    }
    try {
        const res = await httpClient.get('/gastos/rendiciones/detalle/by-user-parent', {
            params: { user_created: userCreated, parent_tipo: parentTipo }
        });
        return handleResponse(res, (data) => mapToDetalle(Array.isArray(data) ? data : []));
    } catch (e) {
        handleError(e);
    }
};

// ==============================
//  UPDATE SMART (solo frontend)
// ==============================

const toISO = (v) => {
    if (!v) return v;
    const d = v instanceof Date ? v : new Date(v);
    return isNaN(d.getTime()) ? v : d.toISOString();
};

// 🔒 Campos que siempre se protegen: se toman del GET y se ignoran si vienen en patch
const PROTECTED_KEYS = [
    'status',
    'user_created',
    'date_created',
    'respaldo_importe',
    'respaldo_observacion',
    'proveedor_id',
    'respaldo_tipo',
    'respaldo_fecha',
    'respaldo_completo',
    'respaldo_numero_factura',
    'respaldo_numero_recibo',
    'respaldo_numero_transaccion',
    'respaldo_razon_social',
    'respaldo_nit',
    'respaldo_codigo_alfanumerico'
];

// Set base de claves que se envían por defecto en el PUT (evita adjuntos, amount, etc.)
const ALLOWED_BASE_KEYS = [
    'id',
    'date_created',
    'proveedor_id',
    'respaldo_concepto',
    'respaldo_fecha',
    'respaldo_importe',
    'respaldo_numero_factura',
    'respaldo_numero_recibo',
    'respaldo_razon_social',
    'respaldo_observacion',
    'respaldo_numero_transaccion',
    'respaldo_tipo',
    'respaldo_nit',
    'status',
    'user_created',
    'gasto_subcategoria_id',
    'rendicion_cabecera_id',
    'impuesto',
    'doc_fisico',
    'parent_tipo',
    'code_project',
    'code_area',
    'code_region',
    'code_center_cost',
    'cuenta_destino',
    'posicion_principal'
];

const uniq = (arr) => [...new Set(arr)];
const pick = (obj, keys) =>
    keys.reduce((acc, k) => (Object.prototype.hasOwnProperty.call(obj, k) ? ((acc[k] = obj[k]), acc) : acc), {});
const omit = (obj, keys) => Object.keys(obj).reduce((acc, k) => (keys.includes(k) ? acc : ((acc[k] = obj[k]), acc)), {});

/**
 * UPDATE “smart” 100% frontend:
 * - GET -> aplicar protección -> merge -> pick -> PUT
 *
 * @param {number|string} id
 * @param {object} patch  Cambios solicitados (usa nombres del backend)
 * @param {object} opts
 *   - extendKeys?: string[]           Agrega claves adicionales a enviar (p.ej. 'gasto_subcategoria_id')
 *   - includeKeys?: string[]          Reemplaza completamente el set permitido si lo pasas
 *   - strictRejectProtected?: boolean Si true, lanza error si patch intenta tocar PROTECTED_KEYS
 *   - omitKeys?: string[]             Claves extra a remover del payload final
 */
export async function updateDetalleSmart(id, patch = {}, opts = {}) {
    const currentRaw = await getDetalleById(id);
    const current = { ...(currentRaw?.toJSON ? currentRaw.toJSON() : currentRaw) };

    // 1) Rechazo opcional si intentan tocar protegidos
    if (opts.strictRejectProtected) {
        const touched = Object.keys(patch).filter((k) => PROTECTED_KEYS.includes(k));
        if (touched.length) {
            throw new Error(`Intento de modificar campos protegidos: ${touched.join(', ')}`);
        }
    }

    // 2) Forzar valores protegidos desde el GET
    const protectedFromCurrent = pick(current, PROTECTED_KEYS);
    const safePatch = omit(patch, PROTECTED_KEYS);

    // 3) Merge
    let merged = { ...current, ...safePatch, ...protectedFromCurrent };

    // 4) Normalizaciones
    if (merged.respaldo_fecha) merged.respaldo_fecha = toISO(merged.respaldo_fecha);

    // 5) Determinar claves a enviar
    let allowed = Array.isArray(opts.includeKeys) && opts.includeKeys.length ? opts.includeKeys.slice() : ALLOWED_BASE_KEYS.slice();

    if (Array.isArray(opts.extendKeys) && opts.extendKeys.length) {
        allowed = uniq([...allowed, ...opts.extendKeys]);
    }

    // 6) Construir payload exacto y limpiar extras de solo-lectura
    let payload = pick(merged, allowed);
    const omitFinal = new Set(['created_at', 'updated_at', '__v', ...(opts.omitKeys || [])]);
    Object.keys(payload).forEach((k) => {
        if (omitFinal.has(k)) delete payload[k];
    });

    // 7) PUT final
    try {
        const res = await updateDetalle(id, payload);
        return res?.data?.data ?? res?.data ?? payload;
    } catch (e) {
        throw e.response.data.message || "Error al actualizar el detalle de rendición.";
    }
}

async function postJournalEntryToSAP(solicitudId, userId, extraParams = {}) {
    if (!solicitudId) {
        throw new Error('Falta el id de la solicitud para generar el asiento en SAP.');
    }
    let traceId = crypto.randomUUID();
    const resp = await httpClient.post('/sap/journal-entry', null, {
        params: { id: Number(solicitudId), ...extraParams },
        headers: {
            ...(traceId && { 'x-trace-id': traceId }),
            ...(userId && { 'x-user-id': userId })
        }
    });

    const ok = resp?.data?.success ?? resp?.status === 200;
    if (!ok) {
        const msg = resp?.data?.message || 'No se pudo generar el asiento contable.';
        throw new Error(msg);
    }
    return resp?.data;
}

export default {
    // Cabecera
    listCabeceras,
    createCabecera,
    getCabeceraById,
    updateCabecera,
    deleteCabecera,
    postJournalEntryToSAP,
    getCabeceraByRequestNumber,
    ensureCabeceraForRequest,
    // Detalle
    listDetalles,
    createDetalle,
    getDetalleById,
    updateDetalle,
    deleteDetalle,
    getDetallesByCabeceraId,
    listDetallesByUserCreated,
    listDetallesByParent, // 👈 nuevo
    listDetallesByUserAndParent, // 👈 nuevo
    // Smart
    updateDetalleSmart
};
