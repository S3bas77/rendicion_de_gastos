import httpClient from '@/shared/services/httpClient';
import Model from '../models/ParametroModel';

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

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/admin/parametro/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
const handleError = (error) => {
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/admin/parametros');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/admin/parametros', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/admin/parametro/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id, data) => {
    try {
        const response = await httpClient.delete(`/admin/parametros/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const getByGroup = async (group) => {
    try {
        const response = await httpClient.get(`/admin/parametros/grupo/${group}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const getByCode = async (code) => {
    try {
        const response = await httpClient.get(`/admin/parametros/codigo/${code}`);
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
    deleteFinal,
    getByGroup,
    getByCode
};
