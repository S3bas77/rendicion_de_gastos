import httpClient from '@/shared/services/httpClient';
import model from '../models/BusinessUnitModel';

const handleResponse = (response, options = {}) => {
    const { mapToModel = true } = options;

    // Si no hay response o data
    if (!response) {
        throw new Error('Sin respuesta del servidor');
    }

    // Caso 204 No Content típico en DELETE
    if (response.status === 204) {
        return true;
    }

    const payload = response.data;

    if (!payload) {
        throw new Error('Respuesta vacía del servidor');
    }

    // Si el backend usa { success, message, data }
    if (typeof payload.success !== 'undefined') {
        if (!payload.success) {
            throw new Error(payload.message || 'Error en la respuesta del servidor');
        }

        // Respuesta exitosa
        const data = payload.data;

        // Para casos como DELETE donde no hay data o no queremos mapear
        if (!mapToModel) {
            // Si no hay data, igual devolvemos true para indicar éxito
            return typeof data !== 'undefined' ? data : true;
        }

        // Mapeo normal a modelo
        if (Array.isArray(data)) {
            return data.map((item) => new model(item));
        } else if (data) {
            return new model(data);
        } else {
            // success true pero sin data; devolvemos true o null según prefieras
            return true;
        }
    }

    // Si el backend NO usa "success", intentamos algo más genérico
    throw new Error(payload.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    // Procesar un poco mejor el error de Axios si viene del backend
    if (error.response && error.response.data) {
        const backendMsg = error.response.data.message || error.message || 'Error en la respuesta del servidor';
        console.error('API Error response:', error.response.data);
        throw new Error(backendMsg);
    }

    console.error('API Error:', error);
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/masters/business-units');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/business-units/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/business-units', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/business-units/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/business-units/${id}`);
        // OJO: aquí desactivamos el mapeo a modelo
        return handleResponse(response, { mapToModel: false });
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
