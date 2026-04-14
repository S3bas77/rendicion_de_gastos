// src/modules/reports/services/evolutionService.js
import httpClient from '@/shared/services/httpClient';

// --- Normaliza éxito (sin mapear a modelos) ---
function normalizeSuccess(res) {
  const payload = res?.data;
  if (!payload || payload.success === false) {
    const m = payload?.message || 'Error en la respuesta del servidor';
    const err = new Error(m);
    err.status = res?.status || 500;
    throw err;
  }
  // Tu API devuelve { success, message, data }
  return payload.data ?? payload;
}

// --- Normaliza error (status + fields mapeados) ---
function normalizeError(error) {
  const status = error?.response?.status;
  const data = error?.response?.data;
  const err = new Error(data?.message || error?.message || 'Error en la respuesta del servidor');
  err.status = status || 500;
  err.details = Array.isArray(data?.errors) ? data.errors : (Array.isArray(data?.error) ? data.error : []);
  return err;
}

// Helper: mapea 'AÑO' -> 'YEAR' (tu backend usa YEAR)
function mapRangeToAPI(range) {
  const r = String(range || '').toUpperCase().trim();
  if (r === 'AÑO') return 'YEAR';
  if (r === 'ANIO') return 'YEAR';
  if (['1M', '3M', '6M', 'YEAR'].includes(r)) return r;
  return 'YEAR';
}

/**
 * Obtiene la serie evolutiva de gastos (labels/values).
 * Backend: GET /reportes/analytics/evolution  (tu httpClient suele tener base /api/v1)
 * @param {Object} params
 * @param {string} [params.range='YEAR']  '1M' | '3M' | '6M' | 'AÑO' | 'YEAR'
 * @param {string} [params.tz='America/La_Paz']  zona IANA
 * @returns {Promise<{range:string, labels:string[], values:number[]}>}
 */
export async function getEvolution(params = {}) {
  const range = mapRangeToAPI(params.range || 'YEAR');
  const tz = params.tz || 'America/La_Paz';
  const action_event = params.action_event || 'Registro RG en Sistema contable SAP';

  try {
      const res = await httpClient.get('/reportes/analytics/evolution', {
          params: { range, tz, action_event }
      });
      return normalizeSuccess(res); // { range, labels, values }
  } catch (e) {
      throw normalizeError(e);
  }
}

export default {
  getEvolution,
};
