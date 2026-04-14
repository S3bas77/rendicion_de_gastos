import httpClient from '@/shared/services/httpClient';
import model from '../models/BusinessPartnerModel';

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
        const response = await httpClient.get('/masters/business-partners');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const getViewBusinessParnerts = async () => {
    try {
        const response = await httpClient.get('/admin/views/business-partners');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getViewBusinessParnertsPaginated = async (extraParams = {}, extraHeaders = {}) => {
    try {
        // Construimos los parámetros y encabezados con los valores por defecto y los extras proporcionados
        const response = await httpClient.get('/admin/views/business-partners/paginado', {
            params: extraParams,
            headers: extraHeaders
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getParametrosById = async (id) => {
    try {
        const response = await httpClient.get(`/parametros/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    getAll,
    getParametrosById,
    getViewBusinessParnerts,
    getViewBusinessParnertsPaginated
};
