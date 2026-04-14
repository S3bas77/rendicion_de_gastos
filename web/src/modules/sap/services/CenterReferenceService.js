// src/modules/masters/services/CenterReferenceService.js
import httpClient from '@/shared/services/httpClient';

const handleResponse = (response) => {
    if (!response) {
        throw new Error('Sin respuesta del servidor');
    }

    // DELETE típico: 204 No Content
    if (response.status === 204) {
        return true;
    }

    const payload = response.data;

    if (!payload) {
        throw new Error('Respuesta vacía del servidor');
    }

    // Convención { success, message, data }
    if (typeof payload.success !== 'undefined') {
        if (!payload.success) {
            throw new Error(payload.message || 'Error en la respuesta del servidor');
        }

        const data = payload.data;

        // Listado
        if (Array.isArray(data)) {
            return data;
        }

        // Un solo registro
        if (data) {
            return data;
        }

        // success = true pero sin data (DELETE, etc.)
        return true;
    }

    // Si el backend no trae success, usamos message o genérico
    throw new Error(payload.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    if (error.response && error.response.data) {
        const backend = error.response.data;
        console.error('API Error response:', backend);
        const msg = backend.message || error.message || 'Error en la respuesta del servidor';
        throw new Error(msg);
    }

    console.error('API Error:', error);
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/masters/reference-centers');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/reference-centers/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/reference-centers', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/reference-centers/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/reference-centers/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    getAll,
    getById,
    create,
    update,
    deleteFinal
};
