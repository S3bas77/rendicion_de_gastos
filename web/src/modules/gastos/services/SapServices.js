import httpClient from '@/shared/services/httpClient';

const handleResponse = (response) => {
    if (response.data && response.data.success) {
        return response.data.data;
    }
    throw new Error(response.data?.message || 'Error en la respuesta del servidor');
};

const handleError = (error) => {
    throw error?.response?.data?.message || error.message || 'Error al procesar la solicitud';
};

/**
 * Procesa el pago a un proveedor mediante SAP.
 * @param {number} id - ID del desembolso
 * @returns {Promise<any>}
 */
const vendorPayment = async (id, userId) => {
    try {
        let traceId = crypto.randomUUID();
        const response = await httpClient.post(`/sap/sap/vendor-payment?id=${id}`, null, {
            headers: {
                ...(traceId && { 'x-trace-id': traceId }),
                ...(userId && { 'x-user-id': userId })
            }
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export default {
    vendorPayment
};
