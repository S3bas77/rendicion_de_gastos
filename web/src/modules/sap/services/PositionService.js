import httpClient from '@/shared/services/httpClient';
import model from '../models/PositionModel';
const user = JSON.parse(localStorage.getItem('app-user-info'))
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

const handleError = (error) => {
    console.error('API Error:', error);
    throw error;
};

export const getAll = async () => {
    try {
        const response = await httpClient.get('/masters/positions');
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};


export default {
    getAll
};
