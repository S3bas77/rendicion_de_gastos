// src/modules/gastos/services/gastos/GastoCategoriaServices.js
import httpClient from '@/shared/services/httpClient';
import GastoCategoria from '../models/GastoCategoriaModel';

const handleResponse = (response) => {
    if (response?.data?.success) {
        const data = response.data.data;
        if (Array.isArray(data)) return data.map((x) => new GastoCategoria(x));
        return new GastoCategoria(data);
    }
    throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

// Listado (puedes pasar { q, status, page, size, sort })
export const list = async (params = {}) => {
    try {
        const res = await httpClient.get('/gastos/gastoCategorias', { params });
        if (res?.data?.success) {
            const rows = Array.isArray(res.data.data) ? res.data.data.map((x) => new GastoCategoria(x)) : [];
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
        const res = await httpClient.post('/gastos/gastoCategoria', payload);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const update = async (id, payload) => {
    try {
        const res = await httpClient.put(`/gastos/gastoCategoria/${id}`, payload);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const remove = async (id) => {
    try {
        const res = await httpClient.delete(`/gastos/gastoCategoria/${id}`);
        return res.data; // { success, data: { id }, message }
    } catch (e) {
        handleError(e);
    }
};

export const getById = async (id) => {
    try {
        const res = await httpClient.get(`/gastos/gastoCategoria/${id}`);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const getByName = async (name) => {
    try {
        const res = await httpClient.get(`/gastos/gastoCategoria/name/${encodeURIComponent(name)}`);
        return handleResponse(res);
    } catch (e) {
        handleError(e);
    }
};

export const existsByName = async (name) => {
    try {
        const res = await httpClient.get(`/gastos/gastoCategoria/exists/${encodeURIComponent(name)}`);
        if (res?.data?.success) return Boolean(res.data.data?.exists);
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
    } catch (e) {
        handleError(e);
    }
};

export const getActive = async () => {
    try {
        const res = await httpClient.get('/gastos/gastoCategorias/activos');
        if (res?.data?.success) {
            const rows = Array.isArray(res.data.data) ? res.data.data.map((x) => new GastoCategoria(x)) : [];
            return rows;
        }
        throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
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
    getByName,
    existsByName,
    getActive
};
