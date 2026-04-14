import httpClient from '@/shared/services/httpClient'; // Asegúrate de tener un cliente HTTP configurado
import model from '@/modules/gastos/models/EstadoSubflujo';

// Función para manejar la respuesta de la API
const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new model(item));
        } else {
            return new model(data);
        }
    }
    throw new Error(response.data.message || 'Error en la respuesta del servidor');
};

// Función para manejar los errores
const handleError = (error) => {
    throw error.response.data.message || 'Error al procesar la solicitud';
};

// Crear estado de subflujo
const create = async (variables) => {
    try {
        const response = await httpClient.post('/masters/subflowstates', variables);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Obtener todos los estados de subflujo con paginación
const getAllPaginated = async (extraParams = {}, extraHeaders = {}) => {
    try {
        const response = await httpClient.get('/masters/subflowstates/pagined', {
            params: extraParams, // Pasar los parámetros como `params`
            headers: extraHeaders // Pasar los encabezados como `headers`
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Obtener estado de subflujo por ID
const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/subflowstates/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Actualizar estado de subflujo por ID
const update = async (variables, id) => {
    try {
        const response = await httpClient.put(`/masters/subflowstates/${id}`, variables);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Eliminar estado de subflujo por ID
const deleteById = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/subflowstates/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getAllPaginated,
    getById,
    update,
    deleteById
};
