import httpClient from './httpClient';
import model from '@/modules/jbpm/models/Solicitud';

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

const create = async (variables, codeMod) => {
    try {
        const response = await httpClient.post(`/admin/solicitudes`, variables, {
            headers: {
                'x-code': codeMod
            }
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
const update = async (variables) => {
    try {
        let body = variables ? variables : '';
        const response = await httpClient.put(`/admin/solicitud`, body);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
const getAll = async (page, pageSize, tipoSolicitud) => {
    try {
        const response = await httpClient.get(`/admin/solicitudes`, {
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
        const response = await httpClient.get(`/admin/solicitud/${id}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

const getByRequestNumber = async (id) => {
    try {
        const response = await httpClient.get(`/admin/solicitud/${id}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getAll,
    getById,
    update,
    getById,
    getByRequestNumber
};
