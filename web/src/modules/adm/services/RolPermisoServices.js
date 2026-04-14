import httpClient from '@/shared/services/httpClient';
import RolPermisoModel from '../models/RolPermisoModel';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new RolPermisoModel(item));
        } else {
            return new RolPermisoModel(data);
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
        const response = await httpClient.post('/admin/rolPermiso', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getByIdRol = async (id) => {
    try {
        const response = await httpClient.get(`/admin/rolPermiso/rol/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const deleteByRolID = async (id) => {
    try {
        const response = await httpClient.delete(`/admin/rolPermiso/rol/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getByIdRol,
    deleteByRolID
};
