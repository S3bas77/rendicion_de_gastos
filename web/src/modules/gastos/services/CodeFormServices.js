import httpClient from '@/shared/services/httpClient';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        const data = response.data.data;
        return data;
    } else {
        throw new Error(response.data.message || 'Error en la respuesta del servidor');
    }
};

const handleError = (error) => {
    console.error('API Error:', error);
    throw error;
};

export const getSequence = async (formType) => {
    try {
        const response = await httpClient.get(`/admin/code/${formType}`);
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
