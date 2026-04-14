import httpClient from '@/shared/services/httpClient';

const endpoint = '/gastos/kpis/rendicion-resumen';

const normalize = (x = {}) => ({
    kpiPct: Number(x.kpi_pct ?? x.kpiPct ?? 0),
    kpiClientePct: Number(x.kpi_cliente_pct ?? x.kpiClientePct ?? 0),
    montoPendiente: Number(x.monto_pendiente ?? x.kpi_monto_pendiente ?? x.montoPendiente ?? 0),
    reembolsoPendiente: Number(x.reembolso_pendiente ?? x.kpi_reembolso_pendiente ?? x.reembolsoPendiente ?? 0),

    reembolsoPendienteOwner: Number(x.kpi_reembolso_pendiente_owner ?? x.reembolso_pendiente_owner ?? x.reembolsoPendienteOwner ?? 0),

    pendientes: Number(x.pendientes ?? 0),
    enPlazo: Number(x.en_plazo ?? x.enPlazo ?? 0),
    vencidos: Number(x.vencidos ?? 0),
    rechazados: Number(x.rechazados ?? 0),

    cntReembolsoPendiente: Number(x.cnt_reembolso_pendiente ?? x.cntReembolsoPendiente ?? 0),
    maxVencidaRequestNumber: x.max_vencida_request_number ?? x.maxVencidaRequestNumber ?? '',
    maxVencidaTaskName: x.max_vencida_task_name ?? x.maxVencidaTaskName ?? '',
    maxVencidaDeadline: x.max_vencida_deadline ?? x.maxVencidaDeadline ?? null,
    maxVencidaDias: Number(x.max_vencida_dias ?? x.maxVencidaDias ?? 0)
});

async function getResumen(params = {}) {
    const q = {};
    if (params.usuarioId != null) q.usuario_id = params.usuarioId;
    if (params.hoy) q.hoy = params.hoy;
    if (params.desde) q.desde = params.desde;
    if (params.hasta) q.hasta = params.hasta;

    // Solo afecta contadores; backend mantiene KPIs en "Registro de Gastos"
    if (Array.isArray(params.taskNames) && params.taskNames.length) {
        q.task_names = params.taskNames.join(',');
    }

    const res = await httpClient.get(endpoint, { params: q });
    if (res?.data?.success) {
        return normalize(res.data.data);
    }
    throw new Error(res?.data?.message || 'Error de servidor en KPI rendición');
}

export default { getResumen };
