import httpClient from '@/shared/services/httpClient';
import KpiAprobacionItem from '../models/KpiAprobacionItem';

const endpoint = '/gastos/kpis/resumen';

export const DEFAULT_FLOW_STATES = [
  'Revision y aprobacion Direccion',
  'Revision y Aprobacion - Ant Corp',
  'Revision y Aprobacion - Ant Reem',
];

const handleError = (error) => { throw error; };

/** Normaliza respuesta a tu modelo */
const normalize = (dataArray = []) => {
  const rows = Array.isArray(dataArray) ? dataArray.map(x => new KpiAprobacionItem(x)) : [];

  const isCliente  = (t) => ['reembolsable','gastocliente'].includes(String(t||'').toLowerCase().replace(/\s+/g,''));
  const isInterno  = (t) => ['noreembolsable','gastointerno','no reembolsable'].includes(String(t||'').toLowerCase().replace(/\s+/g,''));

  const cliente = rows.find(r => isCliente(r.expenseType ?? r.expense_type)) || new KpiAprobacionItem({});
  const interno = rows.find(r => isInterno(r.expenseType ?? r.expense_type)) || new KpiAprobacionItem({});

  const pct = rows.find(r => !Number.isNaN(r.cumplimientoAprobacionPct))?.cumplimientoAprobacionPct
           ?? rows.find(r => !Number.isNaN(r.cumplimiento_aprobacion_pct))?.cumplimiento_aprobacion_pct
           ?? 0;

  return { rows, cliente, interno, cumplimientoGlobal: Number(pct) || 0 };
};

/**
 * Obtiene el KPI de aprobación por tipo.
 * - Envía `flow_states` como **CSV en un solo parámetro**.
 * - Si no le pasan `flowStates`, usa `DEFAULT_FLOW_STATES` para que siempre viaje.
 */
export const getAprobacion = async (params = {}) => {
  try {
    const usuarioId  = params?.usuarioId ?? null;
    const flowStates = (Array.isArray(params?.flowStates) && params.flowStates.length)
      ? params.flowStates
      : DEFAULT_FLOW_STATES; // 👈 fallback

    // construye la query: CSV en un único param
    const q = {};
    if (usuarioId != null) q.usuario_id = usuarioId;
    q.flow_states = flowStates.map(s => s.trim()).join(', '); // 👈 CSV con espacios

    // (opcional) log local para verificar qué se manda
    // console.log('GET', endpoint, q);

    const res = await httpClient.get(endpoint, { params: q });
    if (res?.data?.success) {
      return normalize(res.data.data);
    }
    throw new Error(res?.data?.message || 'Error en la respuesta del servidor');
  } catch (e) {
    handleError(e);
  }
};

export default { getAprobacion };
