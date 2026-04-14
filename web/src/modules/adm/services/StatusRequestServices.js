import httpClient from '@/shared/services/httpClient';
import model from '@/modules/gastos/models/Solicitud';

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

const handleError = (error) => {
    throw error.response.data.message || 'Error al procesar la solicitud';
};

const create = async (variables, codeMod) => {
    try {
        const response = await httpClient.post(`/masters/status-requests`, variables, {
            headers: {
                'x-code': codeMod
            }
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
const update = async (variables,id) => {
    try {
        let body = variables ? variables : '';
        const response = await httpClient.put(`/masters/status-requests/${id}`, body);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
const getAll = async (page, pageSize, tipoSolicitud) => {
    try {
        const response = await httpClient.get(`/masters/status-requests`, {
            params: { page: page, pageSize: pageSize },
            headers: {
                'x-tipoSolicitud': tipoSolicitud
            }
        });
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
const getById = async (id) => {
    try {
        const response = await httpClient.get(`/masters/status-requests/${id}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getAll,
    getById,
    update
};
