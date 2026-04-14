import httpClient from '@/shared/services/httpClient';
import UsuarioGrupo from '../models/UsuarioGrupoModel';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        if (Array.isArray(data)) {
            return data.map((item) => new UsuarioGrupo(item));
        } else {
            return new UsuarioGrupo(data);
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
        const response = await httpClient.post('/admin/usuarioGrupo', data);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const getByIdUser = async (id) => {
    try {
        const response = await httpClient.get(`/admin/usuarioGrupos/usuario/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const deleteByUserID = async (id) => {
    try {
        const response = await httpClient.delete(`/admin/usuarioGrupos/usuario/${id}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getByIdUser,
    deleteByUserID
};
