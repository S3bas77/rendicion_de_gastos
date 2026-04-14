import httpClient from '@/shared/services/httpClient';
const handleResponse = (response) => {
    const status = response.status;
    if (status >= 200 && status < 300) {
        const res = response.data;
        if (res.success) {
            // console.log('Respuesta exitosa:', res.message);
            return res.data; // Retornar los datos exitosos
        } else {
            // Si success es false, lanzamos un error
            throw new Error(res.message || 'La operación no fue exitosa.');
        }
    } else {
        throw new Error(`Error HTTP ${status}`);
    }
};

const handleError = (error) => {
    if (error.response) {
        const { status, data } = error.response;

        // Verificar si 'data.error' contiene detalles específicos de los campos
        if (data.error && data.error.length > 0) {
            // Crear un mensaje de error detallado que concatene todos los mensajes de error de los campos
            let fieldErrors = data.error.map((err) => `Error  ${err.field || 'desconocido'}: ${err.message}`).join(', ');

            // Añadir los errores de los campos al mensaje de error
            const errorMessage = `${data.message || 'Solicitud inválida'}. Detalles: ${fieldErrors}`;

            // Lanzar el error con los detalles del campo
            throw new Error(errorMessage);
        }
        switch (status) {
            case 400:
                throw new Error(data.message || 'Solicitud inválida');


            case 401:
                throw new Error('No autorizado');


            case 403:
                throw new Error('Acceso denegado');


            case 404:
                throw new Error('Recurso no encontrado');


            case 409:
                throw new Error(data.message);


            case 500:
                throw new Error('Error interno del servidor');


            default:
                throw new Error(data.message || `Error HTTP ${status}`);
        }
    } else if (error.request) {
        throw new Error('No se recibió respuesta del servidor');
    } else {
        throw new Error('Error al procesar la solicitud');
    }
};

export const startRequest = async (data, user, flow_state, groupId) => {
    try {
        // Si `data` es una promesa, debes esperar su resolución antes de continuar

        //  console.log('Resolved data:', data);  // Ver el objeto resuelto de `data`
          let traceId = crypto.randomUUID();
        const payload = {
            ...data,
            vpApiBackend: import.meta.env.VITE_API_BACKEND ?? '' // ← nuevo atributo
        };
        const response = await httpClient.post(`/admin/process/request/start`, payload, {
            headers: {
                'x-userkie': user,
                'x-correlationKey': data.correlationkey,
                'x-flow-state': flow_state,
                'x-groupId': groupId,
                'x-trace-id': traceId
            }
        });
        return handleResponse(response);
    } catch (error) {
        console.log('Error en startRequest:', error);

        handleError(error);
    }
};

export const getPendingEventByRequestNumber = async (requestNumber) => {
    try {
        const response = await httpClient.get(`/admin/expenseRequestEvent/pending/${requestNumber}`, {
            headers: {
                accept: 'application/json'
            }
        });
        return handleResponse(response); // Si hay pendiente devuelve el objeto, sino null
    } catch (error) {
        console.log('Error en getPendingEventByRequestNumber:', error);
        handleError(error);
    }
};

export const updateStatusRequest = async (id, action, comments, user) => {
    try {
        let body = {
            ...(comments.obs !== undefined &&
                comments.obs !== null && {
                    vpcomments: comments.obs
                }),
            ...(comments.is_reembolso !== undefined &&
                comments.is_reembolso !== null &&
                comments.is_reembolso !== '' && {
                    vpSaldoReembolso: comments.is_reembolso
                })
        };
        const response = await httpClient.put(`/admin/process/tasks/update/${id}/${action}`, body, {
            headers: {
                'x-userkie': user,
                'x-groupId': 4
            }
        });

        return handleResponse(response);
    } catch (error) {
        console.log('Error en startRequest:', error);

        handleError(error);
    }
};
export const updateStatusRequestObserved = async (id, action, comments, user) => {
    try {
        let body = {};
        let traceId = crypto.randomUUID();
        const response = await httpClient.put(`/admin/process/tasks/update/${id}/${action}/observed`, body, {
            headers: {
                'x-userkie': user,
                'x-groupId': 4,
                'x-trace-id': traceId
            }
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};
export const rejectedReport = async (id) => {
    try {
        let traceId = crypto.randomUUID();
        const response = await httpClient.put(`/admin/process/solicitudes/report/reject/${id}`, {
            headers: {
                'x-trace-id': traceId
            }
        });
        return handleResponse(response);
    } catch (error) {
        handleError(error);
    }
};

export const addComentarioToSolicitud = async (id, comentario) => {
    try {
        // Cuerpo de la solicitud
        let body = {
            comentario: comentario
        };

        // Hacemos la solicitud PUT con los parámetros correspondientes
        const response = await httpClient.put(
            `admin/process/solicitudes/${id}/evento/comentario`, // La URL con el id dinámico
            body, // El cuerpo con el comentario
            {
                headers: {
                    accept: 'application/json',
                    'Content-Type': 'application/json'
                }
            }
        );

        // Manejo de la respuesta
        return handleResponse(response);
    } catch (error) {
        console.log('Error en addComentarioToSolicitud:', error);
        handleError(error);
    }
};

// Al final del archivo
export const validateClientAmount = async (clienteId, empleadoId, monto) => {
    try {
        const payload = { cliente_id: clienteId, empleado_id: empleadoId, monto };
        const response = await httpClient.post(`/admin/process/validate-client`, payload, {
            headers: {
                accept: 'application/json',
                'Content-Type': 'application/json'
            }
        });
        return handleResponse(response);
    } catch (error) {
        console.log('Error en validateClientAmount:', error);
        handleError(error);
    }
};
