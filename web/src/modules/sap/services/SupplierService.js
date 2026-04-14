import httpClient from '@/shared/services/httpClient';
import model from '../models/SupplierModel'; // Importa el modelo de proveedor

// Función para manejar la respuesta de la API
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
        const response = await httpClient.get('/masters/suppliers');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Función para obtener un proveedor por ID
export const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/suppliers/${id}`);
        return new model(response.data.data);
    } catch (error) {
        handleError(error);
    }
};

// Función para crear un proveedor
export const create = async (data) => {
    try {
        const response = await httpClient.post('/masters/suppliers', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Función para actualizar un proveedor
export const update = async (id, data) => {
    try {
        const response = await httpClient.put(`/masters/suppliers/${id}`, data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

// Función para eliminar un proveedor
export const deleteFinal = async (id) => {
    try {
        const response = await httpClient.delete(`/masters/suppliers/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const existsByNIT = async (nit) => {
    try {
        const cleanNit = String(nit ?? '').trim();
        if (!cleanNit) throw new Error('NIT vacío');

        const response = await httpClient.get(`/masters/suppliers/exists/${encodeURIComponent(cleanNit)}`);
        // Estructura esperada: { success: true, data: { exists: boolean } }
        const exists = response?.data?.data?.exists;
        if (typeof exists !== 'boolean') {
            throw new Error('Respuesta inválida del servidor (campo exists ausente)');
        }
        return exists;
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
    deleteFinal,
    existsByNIT
};
