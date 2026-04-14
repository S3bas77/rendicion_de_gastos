// src/modules/gastos/services/gastos/cuentaContableservices.js
import httpClient from '@/shared/services/httpClient';
import CuentaContable from '../models/CuentaContableModel';

const handleResponse = (response) => {
    if (response?.data?.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new CuentaContable(item));
        }
        return new CuentaContable(data);
    }
    throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    // Aquí puedes centralizar logs/toasts si lo usas
    throw error;
};

// Listado con filtros/paginación: { q, status, page, size, sort }
export const list = async (params = {}) => {
    try {
        const response = await httpClient.get('/gastos/cuentaContables', { params });
        // En list, el backend envía { data: [...], meta: {...} }
        if (response?.data?.success) {
            const rows = Array.isArray(response.data.data) ? response.data.data.map((x) => new CuentaContable(x)) : [];
            const meta = response.data.meta || {};
            return { rows, meta };
        }
        throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
    } catch (error) {
        handleError(error);
    }
};

export const create = async (payload) => {
    try {
        const response = await httpClient.post('/gastos/cuentaContable', payload);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, payload) => {
    try {
        const response = await httpClient.put(`/gastos/cuentaContable/${id}`, payload);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const remove = async (id) => {
    try {
        const response = await httpClient.delete(`/gastos/cuentaContable/${id}`);
        // delete suele devolver un objeto simple; retornamos el body completo
        return response.data;
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/gastos/cuentaContable/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getByCode = async (code) => {
    try {
        const response = await httpClient.get(`/gastos/cuentaContable/code/${encodeURIComponent(code)}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const existsByCode = async (code) => {
    try {
        const response = await httpClient.get(`/gastos/cuentaContable/exists/${encodeURIComponent(code)}`);
        // devuelve { success, data: { exists: true/false } }
        if (response?.data?.success) {
            return Boolean(response.data.data?.exists);
        }
        throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
    } catch (error) {
        handleError(error);
    }
};

export default {
    list,
    create,
    update,
    remove,
    getById,
    getByCode,
    existsByCode
};
