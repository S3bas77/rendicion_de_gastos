import httpClient from '@/shared/services/httpClient';
import Proveedor from '../../adm/models/ProveedorModel';

const mapMany = (data) => (Array.isArray(data) ? data.map((i) => new Proveedor(i)) : []);
const mapOne = (data) => new Proveedor(data);

const handleResponse = (res, mapper) => {
    if (res?.data?.success) return mapper(res.data.data);
    throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (e) => {
    throw e;
};

// CRUD
export const list = async () => {
    try {
        const res = await httpClient.get('/gastos/proveedores');
        return handleResponse(res, mapMany);
    } catch (e) {
        handleError(e);
    }
};

export const create = async (payload) => {
    try {
        const res = await httpClient.post('/gastos/proveedores', payload);
        return handleResponse(res, mapOne);
    } catch (e) {
        handleError(e);
    }
};

export const getById = async (id) => {
    try {
        const res = await httpClient.get(`/gastos/proveedores/${id}`);
        return handleResponse(res, mapOne);
    } catch (e) {
        handleError(e);
    }
};

export const update = async (id, payload) => {
    try {
        const res = await httpClient.put(`/gastos/proveedores/${id}`, payload);
        return handleResponse(res, mapOne);
    } catch (e) {
        handleError(e);
    }
};

export const remove = async (id) => {
    try {
        const res = await httpClient.delete(`/gastos/proveedores/${id}`);
        return res.data; // { success, data, message }
    } catch (e) {
        handleError(e);
    }
};

// Extras
export const getByNIT = async (nit) => {
    try {
        const res = await httpClient.get(`/gastos/proveedores/nit/${encodeURIComponent(nit)}`);
        return handleResponse(res, mapOne);
    } catch (e) {
        handleError(e);
    }
};

export const existsByNIT = async (nit) => {
    try {
        const res = await httpClient.get(`/gastos/proveedores/exists/${encodeURIComponent(nit)}`);
        if (res?.data?.success) return Boolean(res.data.data?.exists);
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const searchByNombre = async (q) => {
    try {
        const res = await httpClient.get('/gastos/proveedores/search', { params: { q } });
        return handleResponse(res, mapMany);
    } catch (e) {
        handleError(e);
    }
};

export default {
    list,
    create,
    getById,
    update,
    remove,
    getByNIT,
    existsByNIT,
    searchByNombre
};
