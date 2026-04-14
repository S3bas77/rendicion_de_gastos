// src/modules/reports/composables/useReporteFiltros.js
import { reactive, ref } from 'vue';
import Globals from '@/utils/globales';
import { ReporteGeneralRepository } from '../repositories/ReporteGeneralRepository';
import { mapEmpleado, mapBP } from './useReporteUtilidades';

export function useReporteFiltros({ onApply, onClear }) {
    const options = reactive({
        estadosSolicitud: [0, 1, 2, 3, 4, 5].map((v) => ({ label: Globals.getEstadoNombre(v), code: v }))
    });
    const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;

    const filtersUi = reactive({
        dateRange: null,
        tipoSolicitud: null,
        estado: null,
        empleadoSel: null,
        beneficiarioSel: null
    });

    const filters = ref({});
    const globalSearch = ref('');
    let tSearch = null;

    function onGlobalSearchInput() {
        clearTimeout(tSearch);
        tSearch = setTimeout(() => {
            if (!filters.value.global) filters.value.global = { value: '', matchMode: 'contains' };
            filters.value.global.value = (globalSearch.value || '').trim();
            onApply && onApply();
        }, 350);
    }
    function clearGlobalSearch() {
        globalSearch.value = '';
        onGlobalSearchInput();
    }

    const activePreset = ref('');
    function isPreset(k) {
        return activePreset.value === k;
    }
    function applyPreset(key) {
        const today = new Date();
        const start = new Date(today);
        const end = new Date(today);
        if (key === 'semana') {
            const day = today.getDay();
            const diff = (day + 6) % 7;
            start.setDate(today.getDate() - diff);
        } else if (key === 'mes') {
            start.setDate(1);
            end.setMonth(today.getMonth() + 1, 0);
        } else if (key === 'ultimos30') {
            start.setDate(today.getDate() - 29);
        }
        filtersUi.dateRange = [start, end];
        activePreset.value = key;
        onApply && onApply();
    }

    function limpiarFiltrosUi() {
        filtersUi.dateRange = null;
        filtersUi.tipoSolicitud = null;
        filtersUi.estado = null;
        filtersUi.empleadoSel = null;
        filtersUi.beneficiarioSel = null;
        activePreset.value = '';
        onClear && onClear();
    }
    function aplicarFiltrosUi() {
        onApply && onApply();
    }

    // Sugerencias Empleado/Beneficiario
    const empleadoSugs = ref([]);
    const beneficiarioSugs = ref([]);
    const allEmpleados = ref([]);
    const allBeneficiarios = ref([]);
    const empleadosLoaded = ref(false);
    const beneficiariosLoaded = ref(false);

    async function ensureAllEmpleados() {
        if (empleadosLoaded.value) return;
        const raw = await ReporteGeneralRepository.getAllEmpleados();
        const byKey = new Map();
        for (const item of raw.map(mapEmpleado)) {
            const key = String(item.id ?? item.sap_code ?? '');
            if (key && !byKey.has(key)) byKey.set(key, item);
        }
        allEmpleados.value = Array.from(byKey.values());
        empleadosLoaded.value = true;
    }
    async function ensureAllBeneficiarios() {
        if (beneficiariosLoaded.value) return;
        const { employees, suppliers } = await ReporteGeneralRepository.getAllBeneficiarios();
        const byKey = new Map();
        for (const it of employees.map(mapBP).concat(suppliers.map(mapBP))) {
            const key = String(it.sap_code ?? it.id ?? '');
            if (key && !byKey.has(key)) byKey.set(key, it);
        }
        allBeneficiarios.value = Array.from(byKey.values());
        beneficiariosLoaded.value = true;
    }

    async function onDropdownEmpleado() {
        await ensureAllEmpleados();
        empleadoSugs.value = allEmpleados.value.slice(0, 30);
    }
    async function onCompleteEmpleado(e) {
        const q = (e?.query ?? '').toLowerCase().trim();
        await ensureAllEmpleados();
        if (!q) {
            empleadoSugs.value = allEmpleados.value.slice(0, 30);
            return;
        }
        empleadoSugs.value = allEmpleados.value
            .filter(
                (x) =>
                    (x.name ?? '').toLowerCase().includes(q) ||
                    String(x.sap_code ?? '')
                        .toLowerCase()
                        .includes(q)
            )
            .slice(0, 50);
    }
    function onClearEmpleadoFiltro() {
        filtersUi.empleadoSel = null;
    }

    async function onDropdownBeneficiario() {
        await ensureAllBeneficiarios();
        beneficiarioSugs.value = allBeneficiarios.value.slice(0, 30);
    }
    async function onCompleteBeneficiario(e) {
        const q = (e?.query ?? '').toLowerCase().trim();
        await ensureAllBeneficiarios();
        if (!q) {
            beneficiarioSugs.value = allBeneficiarios.value.slice(0, 30);
            return;
        }
        beneficiarioSugs.value = allBeneficiarios.value
            .filter(
                (x) =>
                    (x.name ?? '').toLowerCase().includes(q) ||
                    String(x.sap_code ?? '')
                        .toLowerCase()
                        .includes(q)
            )
            .slice(0, 50);
    }
    function onClearBeneficiarioFiltro() {
        filtersUi.beneficiarioSel = null;
    }

    return {
        options,
        tipoSolicitudGasto,
        filtersUi,
        filters,
        globalSearch,
        onGlobalSearchInput,
        clearGlobalSearch,
        activePreset,
        isPreset,
        applyPreset,
        limpiarFiltrosUi,
        aplicarFiltrosUi,
        empleadoSugs,
        beneficiarioSugs,
        onDropdownEmpleado,
        onCompleteEmpleado,
        onClearEmpleadoFiltro,
        onDropdownBeneficiario,
        onCompleteBeneficiario,
        onClearBeneficiarioFiltro
    };
}
