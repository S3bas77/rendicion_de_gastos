import httpClient from '@/shared/services/httpClient';
import model from '@/modules/gastos/models/Solicitud';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new Model(item));
        } else {
            return new model(data);
        }
    }
    throw new Error(response.data.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

const create = async (request) => {
    try {
        const response = await httpClient.post(`/admin/requesting/client/`, request);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

const getByClientProjectId = async (id) => {
    try {
        const response = await httpClient.get(`/admin/requesting/client/${id}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
const remove = async (id) => {
    try {
        const response = await httpClient.delete(`/admin/requesting/client/${id}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getByClientProjectId,
    remove
};
