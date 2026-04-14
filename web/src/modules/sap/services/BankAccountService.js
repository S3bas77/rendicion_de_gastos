import httpClient from '@/shared/services/httpClient';

import model from '../models/BankAccountsModel';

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

// Función para manejar los errores
const handleError = (error) => {
    console.error('API Error:', error);
    throw error;
};

// Función para obtener todos los proveedores
export const getAll = async () => {
    try {
        const response = await httpClient.get('/masters/bank-accounts');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Función para obtener un proveedor por ID
export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/bank-accounts/${id}`);
        return new model(response.data.data);
    } catch (error) {
        handleError(error);
    }
};

// Función para crear un proveedor
export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/bank-accounts', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Función para actualizar un proveedor
export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/bank-accounts/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Función para eliminar un proveedor
export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/bank-accounts/${id}`);
        return response?.status === 204 || response?.status === 200;
    } catch (error) {
        handleError(error);
    }
};

// Exportamos las funciones
export default {
    getAll,
    getById,
    create,
    update,
    deleteFinal
};
