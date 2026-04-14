import httpClient from '@/shared/services/httpClient'; // Asegúrate de tener un cliente HTTP configurado

import model from '@/modules/gastos/models/Disbursements';
// Función para manejar la respuesta de la API
const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        return Array.isArray(data) ? data : new model(data);
    }
    throw new Error(response.data.message || 'Error en la respuesta del servidor');
};

// Función para manejar los errores
const handleError = (error) => {
    throw error.response.data.message || 'Error al procesar la solicitud';
};

// Obtener desembolsos con paginación y filtros
const getAllPaginated = async (params = {}, headers = {}) => {
    try {
        const response = await httpClient.get('/masters/disbursements/pagined', {
            params: params,
            headers: headers
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Obtener un desembolso por ID
const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/disbursements/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Crear un nuevo desembolso
const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/disbursements', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Actualizar un desembolso existente
const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/disbursements/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Eliminar un desembolso por ID
const deleteById = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/disbursements/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    getAllPaginated,
    getById,
    create,
    update,
    deleteById
};
