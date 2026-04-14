import httpClient from '@/shared/services/httpClient';
import model from '../models/CustomerModel';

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

// Listar clientes con un filtro opcional de estado
export const getAll = async (status) => {
    try {
        const response = await httpClient.get('/masters/customers', {
            params: status ? { status } : {}
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Obtener un cliente por su ID
export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/customers/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Crear un nuevo cliente
export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/customers', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Actualizar un cliente existente
export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/customers/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Eliminar un cliente
export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/customers/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Obtener parámetros de un cliente por su ID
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
    getById,
    create,
    update,
    deleteFinal,
    getParametrosById
};
