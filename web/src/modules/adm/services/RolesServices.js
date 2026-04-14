import httpClient from '@/shared/services/httpClient';
import Model from '../models/RolModel';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new Model(item));
        } else {
            return new Model(data);
        }
    }
    throw new Error(response.data.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/admin/roles');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/admin/rol/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/admin/rol', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/admin/rol/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id, data) => {
    try {
        const response = await httpClient.delete(`/admin/rol/${id}`);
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
