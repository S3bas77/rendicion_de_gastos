// src/modules/gastos/services/gastos/GastoSubCategoriaServices.js
import httpClient from '@/shared/services/httpClient';
import GastoSubcategoria from '../models/GastoSubCategoriaModel';

const handleResponse = (response) => {
    if (response?.data?.success) {
        const data = response.data.data;
        if (Array.isArray(data)) return data.map((x) => new GastoSubcategoria(x));
        return new GastoSubcategoria(data);
    }
    throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

// Listado (puedes pasar { q, status, categoriaID, cuentaID, page, size, sort })
export const list = async (params = {}) => {
    try {
        const res = await httpClient.get('/gastos/gastoSubcategorias', { params });
        if (res?.data?.success) {
            const rows = Array.isArray(res.data.data) ? res.data.data.map((x) => new GastoSubcategoria(x)) : [];
            const meta = res.data.meta || {};
            return { rows, meta };
        }
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const create = async (payload) => {
    try {
        const res = await httpClient.post('/gastos/gastoSubcategoria', payload);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const update = async (id, payload) => {
    try {
        const res = await httpClient.put(`/gastos/gastoSubcategoria/${id}`, payload);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const remove = async (id) => {
    try {
        const res = await httpClient.delete(`/gastos/gastoSubcategoria/${id}`);
        return res.data; // { success, data: { id }, message }
    } catch (e) {
        handleError(e);
    }
};

export const getById = async (id) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategoria/${id}`);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

// ---- Extras alineados a tus endpoints ----

export const findByCategoriaID = async (categoriaID, params = {}) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategorias/categoria/${categoriaID}`, { params });
        if (res?.data?.success) {
            const rows = Array.isArray(res.data.data) ? res.data.data.map((x) => new GastoSubcategoria(x)) : [];
            const meta = res.data.meta || {};
            return { rows, meta };
        }
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const findByCuentaContableID = async (cuentaID, params = {}) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategorias/cuenta/${cuentaID}`, { params });
        if (res?.data?.success) {
            const rows = Array.isArray(res.data.data) ? res.data.data.map((x) => new GastoSubcategoria(x)) : [];
            const meta = res.data.meta || {};
            return { rows, meta };
        }
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const getActiveByCategoriaID = async (categoriaID) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategorias/categoria/${categoriaID}/activos`);
        if (res?.data?.success) {
            const rows = Array.isArray(res.data.data) ? res.data.data.map((x) => new GastoSubcategoria(x)) : [];
            return rows;
        }
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const getByNameInCategoria = async (categoriaID, name) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategoria/categoria/${categoriaID}/name/${encodeURIComponent(name)}`);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const existsByNameInCategoria = async (categoriaID, name) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategoria/categoria/${categoriaID}/exists/${encodeURIComponent(name)}`);
        if (res?.data?.success) return Boolean(res.data.data?.exists);
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const getByIdWithJoins = async (id) => {
    try {
        const res = await httpClient.get(`/gastos/gastoSubcategoria/${id}/with-joins`);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export default {
    list,
    create,
    update,
    remove,
    getById,
    // extras
    findByCategoriaID,
    findByCuentaContableID,
    getActiveByCategoriaID,
    getByNameInCategoria,
    existsByNameInCategoria,
    getByIdWithJoins
};
