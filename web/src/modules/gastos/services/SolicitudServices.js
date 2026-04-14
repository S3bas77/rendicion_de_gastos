import httpClient from '@/shared/services/httpClient';
import model from '@/modules/gastos/models/Solicitud';
import axios from 'axios';
import qs from 'qs';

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
const update = async (variables, id) => {
    try {
        let body = variables ? variables : '';
        const response = await httpClient.put(`/admin/solicitudes/${id}`, body);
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

const serializeParams = (paramsObj = {}) => {
    const usp = new URLSearchParams();
    for (const [key, val] of Object.entries(paramsObj)) {
        if (val === undefined || val === null || val === '') continue;

        if (Array.isArray(val)) {
            // Repite la misma key para cada valor (backend-friendly)
            val.forEach((v) => usp.append(key, String(v)));
        } else if (typeof val === 'boolean') {
            usp.append(key, val ? 'true' : 'false');
        } else {
            usp.append(key, String(val));
        }
    }
    return usp.toString();
};

async function getAllPaginated(params) {
    const res = await httpClient.get('/admin/solicitudes/all', {
        params,
        paramsSerializer: { serialize: serializeParams }
    });
    // Ajusta al shape de tu backend
    const payload = res?.data?.data ?? res?.data ?? {};
    return {
        data: payload?.data ?? payload?.items ?? [],
        page: payload?.page ?? params?.page ?? 1,
        pageSize: payload?.page_size ?? payload?.pageSize ?? params?.page_size ?? 10,
        totalRecords: payload?.total ?? payload?.totalRecords ?? 0
    };
}

const getByGroup = async (page, pageSize, tipoSolicitud) => {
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

const getFilteredSolicitudes = async (queryParams) => {
    try {
        const response = await httpClient.get(`/admin/solicitudes/all`, {
            params: queryParams
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

const getById = async (id) => {
    try {
        const response = await httpClient.get(`/admin/solicitudes/${id}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
export const getByOwner = async (page, pageSize, tipoSolicitud, owner) => {
    try {
        const response = await httpClient.get(`/admin/solicitudes/owner`, {
            params: { page: page, pageSize: pageSize },
            headers: {
                'x-tipoSolicitud': tipoSolicitud,
                'x-owner': owner
            }
        });
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
export const getByAsigned = async (page, pageSize, tipoSolicitud, userName, requestStatusId) => {
    try {
        const response = await httpClient.get(`/admin/solicitudes/asigned`, {
            params: { page: page, pageSize: pageSize },
            headers: {
                'x-tipoSolicitud': tipoSolicitud,
                'x-user-asigned': userName,
                'x-status-id': requestStatusId // Assuming 1 is the status ID for 'asigned'
            }
        });
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
const getByRequestNumber = async (requestNumber) => {
    try {
        const response = await httpClient.get(`/admin/solicitudes/requestNumber/${requestNumber}`);
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

// Nueva función para actualizaciones parciales
const updatePartial = async (id, dataTask) => {
    try {
        // Enviar una solicitud PUT con los datos para actualizar parcialmente
        const response = await httpClient.put(`/admin/solicitudes/map/${id}`, dataTask);
        return response.data.data; // Retorna los datos actualizados
    } catch (error) {
        handleError(error); // Maneja cualquier error
    }
};

const image = async (containerId, instanceId) => {
    try {
        const url = `/admin/process/${encodeURIComponent(containerId)}/instances/${encodeURIComponent(instanceId)}/image`;
        const response = await httpClient.get(url);

        // Tu backend responde: { success, status, message, data: { dataUri, contentType, containerId, instanceId } }
        const payload = response?.data?.data ?? {};

        return {
            dataUri: payload?.dataUri ?? '',
            contentType: payload?.contentType ?? '',
            containerId: payload?.containerId ?? containerId,
            instanceId: payload?.instanceId ?? instanceId
        };
    } catch (error) {
        throw error?.response?.data?.message || 'Error al procesar la solicitud';
    }
};
const reasign = async (solicitudId, bodyRequest) => {
    try {
        const response = await httpClient.put(`/admin/process/solicitudes/${solicitudId}/reasignar`, bodyRequest);
        if (response.data.status == 200) {
            const responseNotification = await httpClient.get(`/admin/send-task-email/${solicitudId}/tipo/message`);
            if (response.data.status !== 200) {
                throw new Error('La notificación no pudo ser enviada');
            }
            return response.data.message + '. ' + responseNotification.data.message;
        } else {
            throw new Error('Error al reasignar la solicitud');
        }
    } catch (error) {
        handleError(error);
    }
};

// Actualizar plazo_dias y register_date_presentation_mb del evento actual
const updateEventPresentation = async (eventId, { plazoDias, registerDatePresentationMB }) => {
    try {
        const payload = {
            plazo_dias: plazoDias != null ? String(plazoDias) : null,
            register_date_presentation_mb: registerDatePresentationMB || null
        };

        const response = await httpClient.put(`/admin/expenseRequestEvent/${eventId}/presentation`, payload);

        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};
const deleteRequest = async (id) => {
    try {
        console.log(id);
        let traceId = crypto.randomUUID();
        console.log(traceId);

        const response = await httpClient.delete(`/admin/solicitudes/delete/${id}`, {
            headers: {
                'x-trace-id': traceId
            }
        });
        return response.data.data;
    } catch (error) {
        handleError(error);
    }
};

export default {
    create,
    getAll,
    getFilteredSolicitudes,
    getById,
    update,
    getByOwner,
    getByAsigned,
    getByRequestNumber,
    getAllPaginated,
    updatePartial,
    image,
    reasign,
    updateEventPresentation,
    deleteRequest
};
