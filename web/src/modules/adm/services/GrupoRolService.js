import httpClient from '@/shared/services/httpClient';
import GrupoRol from '../models/GrupoRolModel';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new GrupoRol(item));
        } else {
            return new GrupoRol(data);
        }
    } else {
        throw new Error(response.data.message || 'Error en la respuesta del servidor');
    }
};

const handleError = (error) => {
    throw error;
};

export const create = async (data) => {
    try {
        const response = await httpClient.post('/admin/grupoRol', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getByIdGrupo = async (id) => {
    try {
        const response = await httpClient.get(`/admin/grupoRol/grupo/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const deleteByGrupoID = async (id) => {
    try {
        const response = await httpClient.delete(`/admin/grupoRol/grupo/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getByIdGrupo,
    deleteByGrupoID
};
