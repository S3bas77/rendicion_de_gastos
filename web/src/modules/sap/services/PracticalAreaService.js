import httpClient from '@/shared/services/httpClient';
import model from '../models/PratticalAreaModel';

const user = JSON.parse(localStorage.getItem('app-user-info')); // por si luego lo usas

const handleResponse = (response) => {
    if (!response) {
        throw new Error('Sin respuesta del servidor');
    }

    // Caso DELETE típico: 204 No Content
    if (response.status === 204) {
        return true;
    }

    const payload = response.data;

    // Si no hay body
    if (!payload) {
        throw new Error('Respuesta vacía del servidor');
    }

    // Si el backend usa la convención { success, message, data }
    if (typeof payload.success !== 'undefined') {
        if (!payload.success) {
            throw new Error(payload.message || 'Error en la respuesta del servidor');
        }

        const data = payload.data;

        // Si es array → listado
        if (Array.isArray(data)) {
            return data.map((item) => new model(item));
        }

        // Si hay objeto → un solo registro
        if (data) {
            return new model(data);
        }

        // success = true pero no hay data (típico en DELETE)
        return true;
    }

    // Si no hay campo success, intentamos mensaje genérico
    throw new Error(payload.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    // Intentar sacar mensaje del backend si viene en error.response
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
        const response = await httpClient.get('/masters/practical-areas');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/practical-areas/${id}`);
        // Aquí puedes reutilizar handleResponse si quieres unificar,
        // pero si el backend siempre manda { success, data }, esto también es válido:
        return new model(response.data.data);
    } catch (error) {
        handleError(error);
    }
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/practical-areas', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/practical-areas/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/practical-areas/${id}`);
        // Ahora handleResponse sabe manejar 204 o success sin data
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
