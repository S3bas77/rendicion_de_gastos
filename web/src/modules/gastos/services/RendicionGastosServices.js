import httpClient from '@/shared/services/httpClient';
import Model from '@/modules/gastos/models/RendicionCabeceraModel'; // Asegúrate que el modelo exista

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new Model(item));
        } else {
            return new Model(data);
        }
    }
    throw new Error(response.data.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error;
};

const create = async (variables, codeMod) => {
    try {
        const response = await httpClient.post(`/gastos/rendicion`, variables, {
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
        const response = await httpClient.put(`/gastos/rendicion`, variables);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

const getAll = async (page, pageSize, tipoRendicion) => {
    try {
        const response = await httpClient.get(`/gastos/rendiciones`, {
            params: { page, pageSize },
            headers: {
                'x-tipoRendicion': tipoRendicion
            }
        });
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

const getById = async (id) => {
    try {
        const response = await httpClient.get(`/gastos/rendicion/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

const getByIdSolicitud = async (id) => {
    try {
        const response = await httpClient.get(`/gastos/rendicion/solicitud/${id}`);
        return handleResponse(response);
    } catch (error) {
        if (error.response && error.response.status === 404) {
            return null;
        }
        // Para otros errores sí relanzamos
        throw error;
    }
};

export default {
    create,
    update,
    getAll,
    getById,
    getByIdSolicitud
};
