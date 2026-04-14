// src/modules/gastos/services/AttachmentsService.ts
import httpClient from '@/shared/services/httpClient';

type PresignUploadOut = {
  upload_url: string;
  object_key: string;
  expires_sec: number;
  headers?: Record<string, string>;
};

type PresignGetOut = {
  download_url: string;
  expires_sec: number;
};

type ConfirmPayload = {
  object_key: string;
  file_name: string;
  content_type: string;
  size: number;
  request_type: string;            // <-- obligatorio (SolicitudGasto, SolicitudRendicion, etc.)
  checksum_sha256?: string | null; // opcional
};

const handleOk = <T>(resp: any): T => resp?.data as T;
const handleErr = (e: any) => {
  throw e;
};

async function list(solicitudId: number, requestType?: string) {
  try {
    const params = requestType ? { requestType } : undefined;
    const resp = await httpClient.get(`/solicitudes/${solicitudId}/attachments`, { params });
    return handleOk<any[]>(resp);
  } catch (e) {
    handleErr(e);
  }
}

/**
 * Genera URL firmada para subir a MinIO.
 * Ahora requiere el tipo de solicitud (requestType) para que el backend arme:
 * solicitudes/<request_type>/<solicitud_id>/<uuid>.<ext>
 */
async function presignUpload(
  solicitudId: number,
  fileName: string,
  contentType: string,
  size: number,
  requestType: string // <-- NUEVO arg
) {
  try {
    if (!requestType) {
      throw new Error('requestType es obligatorio (p.ej. "SolicitudGasto").');
    }
    const resp = await httpClient.post(`/solicitudes/${solicitudId}/attachments/presign-upload`, {
      file_name: fileName,
      content_type: contentType || 'application/octet-stream',
      size,
      request_type: requestType, // <-- NUEVO campo
    });
    return handleOk<PresignUploadOut>(resp);
  } catch (e) {
    handleErr(e);
  }
}

/**
 * Confirma en BD el adjunto subido.
 * Debe incluir el mismo request_type usado en el presign.
 */
async function confirm(solicitudId: number, payload: ConfirmPayload) {
  try {
    if (!payload?.request_type) {
      throw new Error('request_type es obligatorio en el confirm.');
    }
    const resp = await httpClient.post(`/solicitudes/${solicitudId}/attachments`, payload);
    return handleOk<{ id: number }>(resp); // { id }
  } catch (e) {
    handleErr(e);
  }
}

async function presignGet(solicitudId: number, attachmentId: number) {
  try {
    const resp = await httpClient.post(
      `/solicitudes/${solicitudId}/attachments/${attachmentId}/presign-get`
    );
    return handleOk<PresignGetOut>(resp);
  } catch (e) {
    handleErr(e);
  }
}

async function remove(solicitudId: number, attachmentId: number) {
  try {
    await httpClient.delete(`/solicitudes/${solicitudId}/attachments/${attachmentId}`);
  } catch (e) {
    handleErr(e);
  }
}

/**
 * PUT directo a MinIO: NO usa httpClient (no debe enviar tu Authorization),
 * solo la URL firmada + headers que devolvió el backend.
 * Si el backend te pasó "Content-Type" en headers, tendrá prioridad.
 */
async function putToMinio(uploadUrl: string, file: File, headers?: Record<string, string>) {
  const res = await fetch(uploadUrl, {
    method: 'PUT',
    body: file,
    headers: {
      'Content-Type': file.type || 'application/octet-stream',
      ...(headers || {}), // lo que venga de backend sobrescribe lo anterior
    },
  });
  if (!res.ok) {
    throw new Error(`Error subiendo a MinIO: ${res.status}`);
  }
}

export default {
  list,
  presignUpload,
  confirm,
  presignGet,
  remove,
  putToMinio,
};
