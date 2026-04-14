import httpClient from '@/shared/services/httpClient';
import model from '../models/EmpleadoModel';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        // Si data es un array, mapea cada elemento; de lo contrario, retorna una instancia única
        if (Array.isArray(data)) {
            return data.map((item) => new model(item));
        } else {
            return new model(data);
        }
    } else {
        throw new Error(response.data.message || 'Error en la respuesta del servidor');
    }
};

const handleError = (error) => {
    console.error('API Error:', error);
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/masters/employees');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/employees/${id}`);
        return new model(response.data.data);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/employees', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/employees/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const deleteFinal = async (id, data) => {
    try {
        const response = await httpClient.delete(`/masters/employees/${id}`);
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

    update
};
