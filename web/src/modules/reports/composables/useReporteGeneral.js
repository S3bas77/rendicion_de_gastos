// src/modules/reports/composables/useReporteGeneral.js
import { ref, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { ReporteGeneralRepository } from '../repositories/ReporteGeneralRepository';
import utils from '@/utils/utils';
import {
    str,
    num,
    nToNumber,
    formatDMYHM,
    formatDMYHMfiltro,
    formatMonto,
    formatExportDate,
    getFlowStateDisplay,
    DEFAULT_JBPM_STATES,
    normalizeDate,
    getEmpleadoCodigo,
    getEmpleadoNombre,
    getBeneficiarioCodigo,
    getBeneficiarioNombre,
    getClienteCodigo,
    getClienteNombre,
    getProyectoCodigo,
    getProyectoNombre,
    getContactoClienteGasto,
    getFechaDesembolso,
    getMontoDesembolsado,
    getNumeroRendicion,
    getFechaRendicion
} from './useReporteUtilidades';

import { useReporteFiltros } from './useReporteFiltros';
import { useReporteDialogos } from './useReporteDialogos';
import { useReporteExportacion } from './useReporteExportacion';

export function useReporteGeneral() {
    const router = useRouter();

    // ========= Filtro por tareas (histórico de eventos) =========
    const TASKS_PRESET = ['Validar Rendicion de Gastos y Documentos'];

    const filtrarPorTareas = ref(true);
    const taskNames = ref([...TASKS_PRESET]);
    const onlyCompletedTasks = ref(true);
    const tareasModo = ref('events');

    function setTaskNames(tasks = []) {
        const lista = Array.isArray(tasks) ? tasks.map((t) => String(t || '').trim()).filter(Boolean) : [];
        taskNames.value = lista.length ? lista : [];
    }
    function toggleTaskFilter(enabled = true) {
        filtrarPorTareas.value = !!enabled;
    }
    function setOnlyCompleted(enabled = true) {
        onlyCompletedTasks.value = !!enabled;
    }

    function buildTasksFilterParams() {
        if (!filtrarPorTareas.value) return {};
        const lista = Array.isArray(taskNames.value) ? taskNames.value.map((t) => String(t || '').trim()).filter(Boolean) : [];
        if (!lista.length) return {};
        const out = {
            events_task_name__in: lista.join(','),
            include: ['ExpenseRequestEvents']
        };
        if (onlyCompletedTasks.value) out.events_action_event = 'completed';
        return out;
    }

    // ========= Tabla / paginación =========
    const processList = ref([]);
    const loading = ref(false);
    const rows = ref(5);
    const first = ref(0);
    const totalRecords = ref(0);
    const sortField = ref('id');
    const sortOrder = ref(-1);

    // ========= Filtros UI =========
    const filtros = useReporteFiltros({
        onApply: () => {
            first.value = 0;
            loadPage();
        },
        onClear: () => {
            first.value = 0;
            loadPage();
        }
    });

    // ========= Totales (desde backend) =========
    function getTotals(row) {
        const t = row?.totals || {};
        return {
            rendido: Number(t.rendido ?? 0),
            saldoARendir: Number(t.saldo_a_rendir ?? 0),
            devuelto: Number(t.devuelto ?? 0),
            aReembolsar: Number(t.a_reembolsar ?? 0),
            reembolsoPagado: !!t.reembolso_pagado,
            devolucionPagada: !!t.devolucion_pagada
        };
    }

    // ========= Diálogos =========
    const dialogos = useReporteDialogos();

    // ========= Estados desde reglas de asignación =========
    async function loadEstadosFromRules() {
        try {
            const rules = await ReporteGeneralRepository.getAssignmentRules();
            const estados = [];
            const seen = new Set();

            for (const r of rules) {
                const flowState = String(r?.flow_state ?? '').trim();
                if (!flowState || seen.has(flowState)) continue;
                seen.add(flowState);

                estados.push({
                    code: flowState,
                    label: flowState,
                    id: r.id ?? null,
                    jbpm_state: r.jbpm_instance_state ?? null
                });
            }

            if (!Array.isArray(filtros.options.estadosSolicitud)) {
                filtros.options.estadosSolicitud = [];
            }
            filtros.options.estadosSolicitud = estados;
        } catch (e) {
            console.error('[ReporteGeneral] Error cargando estados desde reglas', e);
        }
    }

    // ========= Params backend =========
    function buildParams() {
        const paging = {
            page: Math.floor((first.value ?? 0) / (rows.value ?? 10)) + 1,
            page_size: rows.value ?? 10,
            sortBy: sortField.value ?? 'id',
            sortDesc: (sortOrder.value ?? -1) === -1
        };
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

        // include_totals=true para que el backend calcule y devuelva los totales
        const params = { ...paging, mode: 'report', tz, include_detail: false, flat_detail: true, include_totals: true };

        if (filtros.filtersUi.tipoSolicitud) params.expense_type = filtros.filtersUi.tipoSolicitud;

        // Siempre aplicamos el filtro de estados JBPM por defecto
        params.jbpm_instance_state = DEFAULT_JBPM_STATES;

        // Si hay estado seleccionado en el filtro, enviamos flow_state para filtrar er.flow_state
        if (filtros.filtersUi.estado !== null && filtros.filtersUi.estado !== undefined) {
            const opt = filtros.options.estadosSolicitud.find((o) => o.code === filtros.filtersUi.estado);
            const flowState = opt?.flow_state || opt?.label || opt?.code;
            if (flowState && String(flowState).trim() !== '') {
                params.flow_state = String(flowState).trim();
            }
        }

        if (Array.isArray(filtros.filtersUi.dateRange) && filtros.filtersUi.dateRange[0] && filtros.filtersUi.dateRange[1]) {
            params.fi = normalizeDate(filtros.filtersUi.dateRange[0]);
            params.ff = normalizeDate(filtros.filtersUi.dateRange[1]);
        }
        if (filtros.filtersUi.empleadoSel) {
            const sel = filtros.filtersUi.empleadoSel;
            const id = sel?.id ?? sel?.employee_id ?? null;
            if (id != null && String(id).trim() !== '') params.employee_id = String(id).trim();
        }
        if (filtros.filtersUi.beneficiarioSel) {
            params.business_partners_id = String(
                filtros.filtersUi.beneficiarioSel.sap_code ?? filtros.filtersUi.beneficiarioSel.id ?? ''
            ).trim();
        }
        const g = filtros.filters.value?.global?.value?.trim();
        if (g) params.q = g;

        // Param de tareas
        const tParams = buildTasksFilterParams();

        // Merge seguro de include
        if (tParams.include) {
            const baseInc = Array.isArray(params.include) ? params.include : params.include ? [params.include] : [];
            const addInc = Array.isArray(tParams.include) ? tParams.include : [tParams.include];
            params.include = Array.from(new Set([...baseInc, ...addInc]));
            delete tParams.include;
        }

        Object.assign(params, tParams);

        console.debug('[ReporteGeneral] params enviados:', params);
        return params;
    }

    // ========= Carga paginada =========
    async function loadPage() {
        loading.value = true;
        try {
            const params = buildParams();
            const { data, totalRecords: total, pageSize, page } = await ReporteGeneralRepository.getSolicitudesPaginated(params);
            processList.value = data;
            totalRecords.value = total;
            rows.value = pageSize;
            first.value = (page - 1) * pageSize;
        } catch (e) {
            console.error('Error cargando reporte', e);
        } finally {
            loading.value = false;
        }
    }
    function onLazy(e) {
        first.value = e.first ?? first.value ?? 0;
        rows.value = e.rows ?? rows.value ?? 10;
        sortField.value = e.sortField ?? sortField.value ?? 'id';
        sortOrder.value = e.sortOrder ?? sortOrder.value ?? -1;
        loadPage();
    }

    // ========= Exportaciones =========
    async function fetchAllRowsForExport(maxPageSize = 1000) {
        const base = buildParams();
        const acc = [];
        let page = 1;
        let total = 0;
        do {
            const params = { ...base, page, page_size: maxPageSize };
            const { data, totalRecords: t } = await ReporteGeneralRepository.getSolicitudesPaginated(params);
            total = t ?? total;
            if (Array.isArray(data) && data.length) acc.push(...data);
            if (!Array.isArray(data) || data.length === 0 || (total && acc.length >= total)) break;
            page += 1;
        } while (true);
        return acc;
    }

    function mapRowExportExcel(r = {}, tipoReporte = 'general') {
        const c = getTotals(r);

        // Solo incluir 'usuarioProceso' en el reporte de solicitud de rendición

        if (tipoReporte != 'general') {
            return {
                'Nº Solicitud Fondo': r.request_number ?? '',
                'Fecha Sol. Fondo': formatExportDate(r.register_date),
                Sociedad: r.business_unit.company_name,
                'Usuario que Procesó': r.usuario_owner.username, // Solo se agrega en solicitudRendicion
                'Código Empleado Sol.': getEmpleadoCodigo(r),
                'Nombre Empleado Sol.': getEmpleadoNombre(r),
                'Código Beneficiario': getBeneficiarioCodigo(r),
                'Nombre Beneficiario': getBeneficiarioNombre(r),
                'Monto Solicitado': num(r.amount ?? 0),
                'Código Cliente': getClienteCodigo(r),
                'Nombre Cliente': getClienteNombre(r),
                'Código Proyecto': getProyectoCodigo(r),
                'Nombre Proyecto': getProyectoNombre(r),
                'Contacto Cliente Gasto': getContactoClienteGasto(r),
                'Concepto del Gasto': utils.solicitudValue(r) ?? '',
                'Descripción del Gasto': r.description ?? '',
                'Fecha Desembolso': formatExportDate(getFechaDesembolso(r)),
                'Monto Desembolsado': num(getMontoDesembolsado(r) ?? 0),
                'Número Rendición': getNumeroRendicion(r),
                'Fecha Rendición': formatExportDate(getFechaRendicion(r)),
                'Monto Rendido': num(c.rendido ?? 0),
                'Monto Saldo a Rendir': num(c.saldoARendir ?? 0),
                'Monto Devuelto': num(c.devuelto ?? 0),
                'Monto a Reembolsar': num(c.aReembolsar ?? 0),
                'Estado Solicitud': getFlowStateDisplay(r)
            };
        }
        return {
            'Nº Solicitud Fondo': r.request_number ?? '',
            'Fecha Sol. Fondo': formatExportDate(r.register_date),
            Sociedad: r.business_unit.company_name,
            'Código Empleado Sol.': getEmpleadoCodigo(r),
            'Nombre Empleado Sol.': getEmpleadoNombre(r),
            'Código Beneficiario': getBeneficiarioCodigo(r),
            'Nombre Beneficiario': getBeneficiarioNombre(r),
            'Monto Solicitado': num(r.amount ?? 0),
            'Código Cliente': getClienteCodigo(r),
            'Nombre Cliente': getClienteNombre(r),
            'Código Proyecto': getProyectoCodigo(r),
            'Nombre Proyecto': getProyectoNombre(r),
            'Contacto Cliente Gasto': getContactoClienteGasto(r),
            'Concepto del Gasto': utils.solicitudValue(r) ?? '',
            'Descripción del Gasto': r.description ?? '',
            'Fecha Desembolso': formatExportDate(getFechaDesembolso(r)),
            'Monto Desembolsado': num(getMontoDesembolsado(r) ?? 0),
            'Número Rendición': getNumeroRendicion(r),
            'Fecha Rendición': formatExportDate(getFechaRendicion(r)),
            'Monto Rendido': num(c.rendido ?? 0),
            'Monto Saldo a Rendir': num(c.saldoARendir ?? 0),
            'Monto Devuelto': num(c.devuelto ?? 0),
            'Monto a Reembolsar': num(c.aReembolsar ?? 0),
            'Estado Solicitud': getFlowStateDisplay(r)
        };
    }

    function mapRowExport(r = {}) {
        const c = getTotals(r);
        return {
            'Nº Solicitud Fondo': r.request_number ?? '',
            'Fecha Sol. Fondo': formatExportDate(r.register_date),
            Empleado: getEmpleadoNombre(r),
            Beneficiario: getBeneficiarioNombre(r),
            'Monto Solicitado (Bs)': num(r.amount ?? 0),
            'Monto Devuelto (Bs)': num(c.devuelto ?? 0),
            'Estado Solicitud': getFlowStateDisplay(r)
        };
    }

    const { exportExcel, exportPDF } = useReporteExportacion({
        fetchAllRowsForExport,
        mapRowExportExcel: (r) => mapRowExportExcel(r),
        mapRowExport: (r) => mapRowExport(r)
    });

    // ========= Navegación =========
    function viewRequest(data) {
        router.push({
            name: 'rendicion-gasto-cliente',
            params: { tipo: 'gasto-cliente', id: data.id },
            query: { parentTipo: 'general', action: 'view-only' }
        });
    }

    // ========= Chips filtros activos =========
    const tipoSolicitudLabel = computed(() => {
        const opt = filtros.tipoSolicitudGasto.find((o) => o.code === filtros.filtersUi.tipoSolicitud);
        return opt ? `Tipo: ${opt.name}` : '';
    });
    const estadoLabel = computed(() => {
        const opt = filtros.options.estadosSolicitud.find((o) => o.code === filtros.filtersUi.estado);
        return opt ? `Estado: ${opt.label}` : '';
    });
    const filtrosActivosTexto = computed(() => {
        const parts = [];
        if (filtros.filtersUi.dateRange && filtros.filtersUi.dateRange[0] && filtros.filtersUi.dateRange[1]) {
            parts.push(
                `Fecha: ${formatDMYHMfiltro(filtros.filtersUi.dateRange[0])} a ${formatDMYHMfiltro(filtros.filtersUi.dateRange[1])}`
            );
        }
        if (filtros.filtersUi.tipoSolicitud) parts.push(tipoSolicitudLabel.value.replace('Tipo: ', ''));
        if (filtros.filtersUi.estado !== null && filtros.filtersUi.estado !== undefined)
            parts.push(estadoLabel.value.replace('Estado: ', ''));
        if (filtros.filtersUi.empleadoSel)
            parts.push(`Sol.: ${filtros.filtersUi.empleadoSel.name || filtros.filtersUi.empleadoSel.sap_code}`);
        if (filtros.filtersUi.beneficiarioSel)
            parts.push(`Ben.: ${filtros.filtersUi.beneficiarioSel.name || filtros.filtersUi.beneficiarioSel.sap_code}`);
        if (filtros.globalSearch.value) parts.push(`Buscar: "${filtros.globalSearch.value}"`);
        if (filtrarPorTareas.value && taskNames.value.length) {
            parts.push(`Tareas completadas: ${taskNames.value.join(', ')}`);
        }
        return parts.length ? parts.join(' · ') : '';
    });

    // ========= Init =========
    onMounted(async () => {
        const today = new Date();
        filtros.filtersUi.dateRange = [today, today];
        filtros.activePreset.value = 'hoy';

        // Cargar estados desde reglas de asignación
        await loadEstadosFromRules();

        // Primera carga del reporte
        await loadPage();
    });

    return {
        // tabla
        processList,
        loading,
        rows,
        first,
        totalRecords,
        sortField,
        sortOrder,
        onLazy,
        loadPage,

        // filtros
        ...filtros,

        // totales (backend)
        getTotals,

        // formatos y mapeadores
        formatDMYHM,
        formatDMYHMfiltro,
        formatMonto,
        getEmpleadoCodigo,
        getEmpleadoNombre,
        getBeneficiarioCodigo,
        getBeneficiarioNombre,
        getClienteCodigo,
        getClienteNombre,
        getProyectoCodigo,
        getProyectoNombre,
        getContactoClienteGasto,
        getFechaDesembolso,
        getMontoDesembolsado,
        getNumeroRendicion,
        getFechaRendicion,
        getFlowStateDisplay,

        // exportaciones
        exportExcel,
        exportPDF,

        // navegación
        viewRequest,

        // diálogos
        ...dialogos,

        // chips
        filtrosActivosTexto,

        // tareas: API para la vista
        filtrarPorTareas,
        taskNames,
        onlyCompletedTasks,
        tareasModo,
        setTaskNames,
        toggleTaskFilter,
        setOnlyCompleted
    };
}
