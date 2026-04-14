import httpClient from '@/shared/services/httpClient';
import model from '../models/ProjectModel';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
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

export const getAll = async (status) => {
    try {
        const response = await httpClient.get('/masters/projects', {
            params: status ? { status } : {}
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getBySapCodeClient = async (sapCode) => {
    try {
        const response = await httpClient.get(`/masters/projects/ucliencode/${sapCode}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getAdministrative = async () => {
    try {
        const response = await httpClient.get('/masters/projects/administrative');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    getAll,
    getBySapCodeClient,
    getAdministrative
};
