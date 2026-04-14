import httpClient from '@/shared/services/httpClient';
import Regional from '../models/RegionalModel';

const handleResponse = (response) => {
    if (!response) {
        throw new Error('Sin respuesta del servidor');
    }

    // Caso típico de DELETE: 204 No Content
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

        if (Array.isArray(data)) {
            return data.map((item) => new Regional(item));
        }

        if (data) {
            return new Regional(data);
        }

        // success = true pero sin data (típico en DELETE)
        return true;
    }

    // Si no viene "success", intentamos usar message o genérico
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
        const response = await httpClient.get('/masters/regionales');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/regional/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/regional', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/regional/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/regional/${id}`);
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
