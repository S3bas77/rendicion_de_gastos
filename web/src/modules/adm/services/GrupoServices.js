// src/modules/adm/services/grupoServices.js
import httpClient from '@/shared/services/httpClient';
import Model from '../models/GrupoModel';

const handleResponse = (response) => {
    if (response?.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new Model(item));
        } else {
            return new Model(data);
        }
    }
    throw new Error(response?.data?.message || 'Error en la respuesta del servidor');
};

const handleExistsResponse = (response) => {
    // Acepta { exists: boolean } o boolean directo
    if (typeof response?.data === 'boolean') return response.data;
    if (response?.data && typeof response.data.exists === 'boolean') return response.data.exists;
    // Fallback defensivo
    return !!response?.data?.exists;
};

const handleError = (error) => {
    // Dejar pasar el error tal cual para que el caller maneje 409, etc.
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/admin/grupos');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/admin/grupo/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/admin/grupo', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/admin/grupo/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/admin/grupo/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

/**
 * Chequea si existe un grupo por nombre (case-insensitive en el backend).
 * GET /admin/grupo/exists?nombre=...&excludeId=...
 * Debe responder { exists: boolean } o booleano.
 */
export const existsByNombre = async (nombre, excludeId) => {
    try {
        const params = { nombre: nombre?.trim() };
        if (excludeId !== undefined && excludeId !== null) params.excludeId = excludeId;
        const response = await httpClient.get('/admin/grupo/exists', { params });
        return handleExistsResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    getAll,
    getById,
    create,
    update,
    deleteFinal,
    existsByNombre
};
