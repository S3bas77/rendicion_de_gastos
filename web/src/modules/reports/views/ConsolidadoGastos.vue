<!-- src/modules/expense/pages/ReporteCabecera.vue -->
<template>
    <div class="w-full">
        <Toast />

        <!-- HEADER / TÍTULO -->
        <div class="flex items-center justify-between mb-3 border-b border-surface-200 pb-3">
            <div>
                <h1 class="text-xl font-bold text-surface-700 tracking-tight mb-0.5">Reporte De Gastos Consolidados</h1>
            </div>

            <div class="flex items-center gap-2 sticky-actions">
                <span class="hidden md:inline text-xs text-surface-500 mr-2">Exportar</span>
                <Button
                    label="Excel"
                    icon="pi pi-file-excel"
                    severity="success"
                    outlined
                    class="!rounded-xl"
                    @click="exportExcel"
                    :disabled="loading"
                />
                <Button
                    label="PDF"
                    icon="pi pi-file-pdf"
                    severity="danger"
                    outlined
                    class="!rounded-xl"
                    @click="exportPDF"
                    :disabled="loading"
                />
            </div>
        </div>

        <!-- FILTROS -->
        <div class="card !rounded-2xl !shadow-sm border border-surface-200 bg-surface-50 sticky-filters">
            <div class="flex flex-col lg:flex-row lg:items-center gap-3">
                <!-- Buscador global -->
                <div class="flex-1 min-w-[260px]">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Buscar en todo</label>
                    <div class="flex gap-2">
                        <span class="p-input-icon-left flex-1">
                            <InputText
                                v-model="globalSearch"
                                class="w-full"
                                placeholder="Número, título, empleado, cliente, proyecto..."
                                @input="onGlobalSearchInput"
                            />
                        </span>
                        <Button
                            v-if="globalSearch"
                            icon="pi pi-times"
                            severity="secondary"
                            text
                            @click="clearGlobalSearch"
                            v-tooltip="'Limpiar búsqueda'"
                        />
                    </div>
                </div>

                <!-- Presets rápidos -->
                <div class="flex flex-wrap gap-2">
                    <span class="text-xs text-surface-500 self-center">Rápidos:</span>
                    <Button size="small" text :outlined="!isPreset('hoy')" @click="applyPreset('hoy')">Hoy</Button>
                    <Button size="small" text :outlined="!isPreset('semana')" @click="applyPreset('semana')">Semana</Button>
                    <Button size="small" text :outlined="!isPreset('mes')" @click="applyPreset('mes')">Mes</Button>
                    <Button size="small" text :outlined="!isPreset('ultimos30')" @click="applyPreset('ultimos30')">Últimos 30</Button>
                </div>

                <!-- Acciones filtros -->
                <div class="lg:ml-auto flex gap-2">
                    <Button
                        label="Limpiar"
                        icon="pi pi-filter-slash"
                        severity="secondary"
                        class="!rounded-xl"
                        @click="limpiarFiltrosUi"
                    />
                    <Button label="Aplicar" icon="pi pi-filter" severity="primary" class="!rounded-xl" @click="aplicarFiltrosUi" />
                </div>
            </div>

            <!-- Filtros secundarios -->
            <div class="grid grid-cols-12 gap-3 mt-3">
                <div class="col-span-12 md:col-span-4">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Rango de fechas</label>
                    <DatePicker
                        v-model="filtersUi.dateRange"
                        selectionMode="range"
                        showIcon
                        dateFormat="yy-mm-dd"
                        showButtonBar
                        class="w-full"
                    />
                </div>

                <div class="col-span-12 md:col-span-2">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Tipo de Solicitud</label>
                    <Select
                        v-model="filtersUi.tipoSolicitud"
                        :options="tipoSolicitudGasto"
                        optionLabel="name"
                        optionValue="code"
                        showClear
                        placeholder="Todos"
                        class="w-full"
                    />
                </div>

                <div class="col-span-12 md:col-span-2">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Estado Solicitud</label>
                    <Select
                        v-model="filtersUi.estado"
                        :options="options.estadosSolicitud"
                        optionLabel="label"
                        optionValue="code"
                        showClear
                        filter
                        placeholder="Todos"
                        class="w-full"
                    />
                </div>

                <div class="col-span-12 md:col-span-2">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Empleado</label>
                    <AutoComplete
                        v-model="filtersUi.empleadoSel"
                        :suggestions="empleadoSugs"
                        optionLabel="name"
                        placeholder="Buscar empleado..."
                        dropdown
                        showClear
                        class="w-full"
                        @complete="onCompleteEmpleado"
                        @clear="onClearEmpleadoFiltro"
                        @dropdown-click="onDropdownEmpleado"
                    />
                </div>

                <div class="col-span-12 md:col-span-2">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Beneficiario</label>
                    <AutoComplete
                        v-model="filtersUi.beneficiarioSel"
                        :suggestions="beneficiarioSugs"
                        optionLabel="name"
                        placeholder="Buscar beneficiario..."
                        dropdown
                        showClear
                        class="w-full"
                        @complete="onCompleteBeneficiario"
                        @clear="onClearBeneficiarioFiltro"
                        @dropdown-click="onDropdownBeneficiario"
                    />
                </div>
            </div>
        </div>

        <!-- TABLA -->
        <DataTable
            dataKey="id"
            :value="processList"
            :loading="loading"
            :lazy="true"
            :paginator="true"
            :rows="rows"
            :first="first"
            :totalRecords="totalRecords"
            :filters="filters"
            :sortField="sortField"
            :sortOrder="sortOrder"
            responsiveLayout="scroll"
            :rowHover="true"
            :rowsPerPageOptions="[20, 50, 100, 150]"
            paginatorTemplate="RowsPerPageDropdown CurrentPageReport PrevPageLink NextPageLink"
            currentPageReportTemplate="Mostrando {first} a {last} de {totalRecords} registros"
            scrollable
            :scrollHeight="'calc(100vh - 260px)'"
            class="compact-dt shadow-sm rounded-2xl border border-surface-200"
            @page="onLazy"
            @sort="onLazy"
        >
            <template #header>
                <div class="flex items-center justify-between px-2 py-2 bg-surface-100 rounded-t-2xl border-b border-surface-200">
                    <span class="text-sm text-surface-500">{{ filtrosActivosTexto }}</span>
                </div>
            </template>

            <!-- Agrupadores / claves -->
            <Column header="Gestión" class="min-w-24">
                <template #body="{ data }">{{ getGestion(data) }}</template>
            </Column>
            <Column header="Sociedad" class="min-w-36">
                <template #body="{ data }">{{ getSociedad(data) }}</template>
            </Column>
            <Column header="Tipo de Gasto" class="min-w-28">
                <template #body="{ data }">{{ getTipoGasto(data) }}</template>
            </Column>
            <Column header="Fecha Rendición" class="min-w-36">
                <template #body="{ data }">{{ getFechaRendicion(data) }}</template>
            </Column>
            <Column header="Región" class="min-w-28">
                <template #body="{ data }">{{ getRegion(data) }}</template>
            </Column>
            <Column header="Área Práctica / CC" class="min-w-44">
                <template #body="{ data }">{{ getAreaPractica(data) }}</template>
            </Column>
            <Column header="Subárea Práctica" class="min-w-36">
                <template #body="{ data }">{{ getSubareaPractica(data) }}</template>
            </Column>
            <Column header="Código Cliente" class="min-w-28">
                <template #body="{ data }">{{ getClienteCodigo(data) }}</template>
            </Column>
            <Column header="Nombre Cliente" class="min-w-56">
                <template #body="{ data }">{{ getClienteNombre(data) }}</template>
            </Column>
            <Column header="Código Proyecto" class="min-w-36">
                <template #body="{ data }">{{ getProyectoCodigo(data) }}</template>
            </Column>
            <Column header="Nombre Proyecto" class="min-w-56">
                <template #body="{ data }">{{ getProyectoNombre(data) }}</template>
            </Column>
            <Column header="Centro Referencia (MK)" class="min-w-36">
                <template #body="{ data }">{{ getCentroReferenciaMk(data) }}</template>
            </Column>
            <Column header="Cód. Empleado" class="min-w-36">
                <template #body="{ data }">{{ getEmpleadoCodigo(data) }}</template>
            </Column>
            <Column header="Empleado" class="min-w-56">
                <template #body="{ data }">{{ getEmpleadoNombre(data) }}</template>
            </Column>
            <Column header="Cód. Beneficiario" class="min-w-36">
                <template #body="{ data }">{{ getBeneficiarioCodigo(data) }}</template>
            </Column>
            <Column header="Beneficiario" class="min-w-56">
                <template #body="{ data }">{{ getBeneficiarioNombre(data) }}</template>
            </Column>

            <!-- Montos -->
            <Column header="Monto Gasto Mes" class="min-w-28 text-right">
                <template #body="{ data }">{{ formatMonto(calcMontos(data).gastoMes) }}</template>
            </Column>
            <Column header="Total Monto Acumulado" class="min-w-32 text-right">
                <template #body="{ data }">{{ formatMonto(calcMontos(data).gastoAcum) }}</template>
            </Column>
            <Column header="Monto Devuelto Mes" class="min-w-28 text-right">
                <template #body="{ data }">{{ formatMonto(calcMontos(data).devueltoMes) }}</template>
            </Column>
            <Column header="Total Devuelto Acum." class="min-w-32 text-right">
                <template #body="{ data }">{{ formatMonto(calcMontos(data).devueltoAcum) }}</template>
            </Column>
            <Column header="Monto a Reembolsar Mes" class="min-w-32 text-right">
                <template #body="{ data }">{{ formatMonto(calcMontos(data).reembolsarMes) }}</template>
            </Column>
            <Column header="Total a Reembolsar Acum." class="min-w-36 text-right">
                <template #body="{ data }">{{ formatMonto(calcMontos(data).reembolsarAcum) }}</template>
            </Column>

            <!-- Acciones -->
            <Column frozen align-frozen="right" :exportable="false" header="Acciones" class="min-w-44 text-center">
                <template #body="{ data }">
                    <div class="flex justify-center gap-2">
                        <Button
                            v-if="data.jbpm_process_id"
                            icon="pi pi-history"
                            text
                            size="small"
                            class="!rounded-lg hover:!bg-surface-100"
                            @click="verProceso(data)"
                            v-tooltip="'Ver proceso (historial de tareas)'"
                        />
                        <Button
                            v-if="data.jbpm_process_id"
                            icon="pi pi-sitemap"
                            text
                            size="small"
                            severity="secondary"
                            class="!rounded-lg hover:!bg-surface-100"
                            @click="verDiagrama(data)"
                            v-tooltip="'Ver diagrama del proceso'"
                        />
                        <Button
                            icon="pi pi-book"
                            text
                            size="small"
                            severity="secondary"
                            class="!rounded-lg hover:!bg-surface-100"
                            @click="verDetalle(data)"
                            v-tooltip="'Ver detalle / abrir solicitud'"
                        />
                    </div>
                </template>
            </Column>
        </DataTable>

        <!-- Dialog: Diagrama -->
        <Dialog
            v-model:visible="dialog.visible"
            modal
            :dismissableMask="true"
            header="Diagrama del proceso"
            :style="{ width: '88vw' }"
        >
            <div class="flex items-center justify-between gap-3 mb-3">
                <div class="text-sm text-gray-600">
                    <b>Instancia:</b> {{ dialog.instanceId }} &nbsp;|&nbsp; <b>Contenedor:</b> {{ dialog.containerId }} &nbsp;|&nbsp;
                    <b>Tipo:</b> {{ dialog.contentType || '—' }}
                </div>
                <div class="flex items-center gap-2">
                    <Button icon="pi pi-search-minus" size="small" @click="zoomOut" v-tooltip="'Alejar'" />
                    <Button icon="pi pi-search" size="small" @click="zoomReset" v-tooltip="'Reset zoom'" />
                    <Button icon="pi pi-search-plus" size="small" @click="zoomIn" v-tooltip="'Acercar'" />
                    <span class="text-xs w-12 text-center">{{ Math.round(dialog.zoom * 100) }}%</span>
                    <span class="mx-2 border-l h-5"></span>
                    <Button icon="pi pi-external-link" size="small" @click="abrirNuevaPestana" v-tooltip="'Abrir en nueva pestaña'" />
                    <Button icon="pi pi-download" size="small" @click="descargarSVG" v-tooltip="'Descargar SVG'" />
               <!--  <Button icon="pi pi-image" size="small" @click="descargarPNG" v-tooltip="'Descargar PNG'" />-->
                </div>
            </div>

            <div class="svg-scroll-wrapper">
                <img
                    v-if="dialog.dataUri && dialog.dataUri.startsWith('data:image/svg+xml')"
                    :src="dialog.dataUri"
                    :alt="'Proceso ' + dialog.instanceId"
                    class="svg-img"
                    :style="{ width: dialog.zoom * 100 + '%', height: 'auto' }"
                />
                <object
                    v-else-if="dialog.dataUri"
                    :data="dialog.dataUri"
                    type="image/svg+xml"
                    class="svg-img"
                    :style="{ width: dialog.zoom * 100 + '%', height: 'auto' }"
                ></object>
                <div v-else class="text-sm text-red-600">No se pudo cargar la imagen.</div>
            </div>

            <template #footer>
                <small class="text-gray-500">
                    Usa la rueda del mouse o trackpad para desplazarte. El zoom se controla con los botones.
                </small>
            </template>
        </Dialog>

        <!-- Dialog: Proceso (historial de tareas) -->
        <Dialog
            v-model:visible="eventsDialog.visible"
            modal
            :dismissableMask="true"
            header="Tareas procesadas"
            :style="{ width: 'min(720px, 95vw)' }"
            :breakpoints="{ '960px': '90vw', '640px': '95vw' }"
        >
            <template #header>
                <div class="flex flex-col">
                    <span class="text-lg font-bold">Historial de tareas</span>
                    <span class="text-sm text-surface-400">
                        Solicitud: {{ eventsDialog.row?.request_number }} — {{ eventsDialog.row?.title }}
                    </span>
                </div>
            </template>

            <div v-if="processedEvents.length === 0" class="py-6 text-surface-400">No hay tareas procesadas aún.</div>

            <div v-else class="events-scroll space-y-3 pr-1">
                <div
                    v-for="ev in processedEvents"
                    :key="ev.id"
                    class="border rounded-xl p-3 flex flex-col gap-1 font-mono"
                    :class="['border-l-4', evBorderClass(ev)]"
                >
                    <div class="flex items-center justify-between gap-3">
                        <div class="font-semibold truncate">{{ ev.taskName }}</div>
                        <Tag :value="statusLabel(ev)" :severity="statusSeverity(ev)" rounded />
                    </div>
                    <div class="text-sm text-surface-700">
                        <span class="font-bold">Usuario:</span> {{ ev.user }}
                        <span v-if="ev.group"> &nbsp;|&nbsp; <span class="font-bold">Grupo:</span> {{ ev.group }} </span>
                    </div>
                    <div class="text-sm text-surface-700">
                        <span class="font-bold">Creado:</span> {{ formatearFecha(ev.created) }}
                        <span v-if="ev.start">
                            &nbsp;|&nbsp; <span class="font-bold">Inicio:</span> {{ formatearFecha(ev.start) }}
                        </span>
                        <span v-if="ev.end"> &nbsp;|&nbsp;<span class="font-bold">Fin:</span> {{ formatearFecha(ev.end) }} </span>
                    </div>
                    <div class="text-sm text-surface-500" v-if="ev.cumplimiento || ev.plazo">
                        <span v-if="ev.cumplimiento"><span class="font-bold">Cumplimiento:</span> {{ ev.cumplimiento }}</span>
                        <span v-if="ev.plazo"> &nbsp;|&nbsp; <span class="font-bold">Plazo:</span> {{ ev.plazo }} </span>
                    </div>
                    <div class="text-sm text-surface-600" v-if="ev.comment && ev.comment !== '—'">
                        <span class="font-bold">Comentario:</span> {{ ev.comment }}
                    </div>
                </div>
            </div>

            <template #footer>
                <Button label="Cerrar" @click="eventsDialog.visible = false" class="!px-4 !py-2 !rounded-lg" />
            </template>
        </Dialog>
    </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';

import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import DatePicker from 'primevue/datepicker';
import Select from 'primevue/select';
import InputText from 'primevue/inputtext';
import Button from 'primevue/button';
import Dialog from 'primevue/dialog';
import Tag from 'primevue/tag';
import Toast from 'primevue/toast';
import AutoComplete from 'primevue/autocomplete';
import { useToast } from 'primevue/usetoast';

import Globals from '@/utils/globales';
import utils from '@/utils/utils';
import utilsSla from '@/utils/flujosla.js';
import SolicitudServices from '@/modules/gastos/services/SolicitudServices';
import businessPartnersService from '@/modules/sap/services/BusinessPartnerService';
import { getCabeceraByRequestNumber, getDetallesByCabeceraId } from '@/modules/gastos/services/RendicionServices';

const toast = useToast();
const router = useRouter();

/* ===== Estado base tabla ===== */
const loading = ref(false);
const processList = ref([]);
const rows = ref(50);
const first = ref(0);
const totalRecords = ref(0);
const sortField = ref('register_date');
const sortOrder = ref(-1);

/* ===== Filtros + búsqueda global ===== */
const options = reactive({
    estadosSolicitud: [0, 1, 2, 3, 4, 5].map((v) => ({ label: Globals.getEstadoNombre(v), code: v }))
});
const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;

const filters = ref({});
const globalSearch = ref('');
let tSearch = null;

const filtersUi = reactive({
    dateRange: null,
    tipoSolicitud: null,
    estado: null,
    empleadoSel: null,
    beneficiarioSel: null
});

function onGlobalSearchInput() {
    clearTimeout(tSearch);
    tSearch = setTimeout(() => {
        if (!filters.value.global) filters.value.global = { value: '', matchMode: 'contains' };
        filters.value.global.value = (globalSearch.value || '').trim();
        first.value = 0;
        loadPage();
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
    aplicarFiltrosUi();
}
function limpiarFiltrosUi() {
    filtersUi.dateRange = null;
    filtersUi.tipoSolicitud = null;
    filtersUi.estado = null;
    filtersUi.empleadoSel = null;
    filtersUi.beneficiarioSel = null;
    globalSearch.value = '';
    activePreset.value = '';
    first.value = 0;
    loadPage();
}
function aplicarFiltrosUi() {
    first.value = 0;
    loadPage();
}

/* ===== AutoComplete Empleado / Beneficiario ===== */
const empleadoSugs = ref([]);
const beneficiarioSugs = ref([]);
const allEmpleados = ref([]);
const allBeneficiarios = ref([]);
const empleadosLoaded = ref(false);
const beneficiariosLoaded = ref(false);

function mapEmpleado(it) {
    const e = it?.employee ?? it ?? {};
    return {
        id: e?.id ?? it?.id ?? null,
        employee_id: e?.id ?? null,
        sap_code: String(e?.employee_sap_code ?? it?.employee_sap_code ?? '').trim(),
        name: String(e?.full_name ?? it?.full_name ?? '').trim()
    };
}
function mapBP(it) {
    const e = it?.employee ?? null;
    if (e) {
        return {
            id: e?.id ?? null,
            sap_code: String(e?.employee_sap_code ?? '').trim(),
            name: String(e?.full_name ?? '').trim(),
            bank_name: e?.bank_name ?? '',
            bank_account: e?.bank_account ?? ''
        };
    }
    return {
        id: it?.id ?? null,
        sap_code: String(it?.sap_code ?? it?.customer_sap_code ?? it?.customer_code ?? it?.supplier_code ?? '').trim(),
        name: String(it?.name ?? it?.customer_name ?? it?.supplier_name ?? '').trim(),
        bank_name: it?.bank_name ?? '',
        bank_account: it?.bank_account ?? ''
    };
}
async function fetchAllPaged(fnCall, baseParams = {}, headers = {}, pageKey = 'page', pageSizeKey = 'pageSize') {
    const accum = [];
    let page = 1;
    const pageSize = baseParams[pageSizeKey] ?? 500;
    while (true) {
        const params = { ...baseParams, [pageKey]: page, [pageSizeKey]: pageSize };
        const resp = await fnCall(params, headers);
        let arr = Array.isArray(resp?.data?.data) ? resp.data.data : Array.isArray(resp?.data) ? resp.data : [];
        accum.push(...arr);
        if (arr.length < pageSize) break;
        page++;
        if (page > 10000) break;
    }
    return accum;
}
async function ensureAllEmpleados() {
    if (empleadosLoaded.value) return;
    const headers = { 'Content-Type': 'application/json' };
    const raw = await fetchAllPaged(
        (p, h) => businessPartnersService.getViewBusinessParnertsPaginated({ ...p, source_table: 'employees' }, h),
        { pageSize: 500 },
        headers
    );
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
    const headers = { 'Content-Type': 'application/json' };
    const [rawEmp, rawSup] = await Promise.all([
        fetchAllPaged(
            (p, h) => businessPartnersService.getViewBusinessParnertsPaginated({ ...p, source_table: 'employees' }, h),
            { pageSize: 500 },
            headers
        ),
        fetchAllPaged(
            (p, h) => businessPartnersService.getViewBusinessParnertsPaginated({ ...p, source_table: 'suppliers' }, h),
            { pageSize: 500 },
            headers
        )
    ]);
    const byKey = new Map();
    for (const it of rawEmp.map(mapBP).concat(rawSup.map(mapBP))) {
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
                String(x.sap_code ?? '').toLowerCase().includes(q)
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
                String(x.sap_code ?? '').toLowerCase().includes(q)
        )
        .slice(0, 50);
}
function onClearBeneficiarioFiltro() {
    filtersUi.beneficiarioSel = null;
}

/* ===== Helpers generales ===== */
const str = (v) => (v ?? '').toString().trim();
const nToNumber = (v) => (v == null ? 0 : Number(v) || 0);
const cents = (n) => Math.round(nToNumber(n) * 100);

function formatMonto(n) {
    return utils.formatNumber(Number(n ?? 0));
}

/* ===== Normalizador (solo campos reales del JSON) ===== */
function formatFechaDMYLaPaz(v) {
    if (!v) return '';
    const d = new Date(v);
    if (Number.isNaN(d.getTime())) return '';
    return new Intl.DateTimeFormat('es-BO', {
        timeZone: 'America/La_Paz',
        day: '2-digit', month: '2-digit', year: 'numeric'
    }).format(d);
}

/* Regla EXACTA para reembolso pagado:
   - is_reembolso === false
   - existe evento con flow_state === 'Registro RG en Sistema contable SAP'
   - y action_event === 'completed' (o tiene end_date)
   También permitimos flags explícitos true si vinieran en el payload.
*/
function detectReembolsoPagadoFromEvents(r) {
    if (r?.reembolso_pagado === true || r?.is_reembolso_paid === true) return true;

    if (r?.is_reembolso === false) {
        const evs = Array.isArray(r?.ExpenseRequestEvents) ? r.ExpenseRequestEvents : [];
        const target = 'registro rg en sistema contable sap';
        return evs.some((e) => {
            const flow = (e?.flow_state ?? '').toString().toLowerCase().trim();
            const action = (e?.action_event ?? '').toString().toLowerCase().trim();
            const completado = action === 'completed' || !!e?.end_date;
            return flow === target && completado;
        });
    }
    return false;
}

/* Para devolución pagada NO se adivina con comentarios.
   Solo verdadero si hay campos/flags explícitos.
*/
function detectDevolucionPagadaFromEvents(r) {
    if (r?.devolucion_pagada === true || r?.return_paid === true || r?.is_return_paid === true) return true;
    if (r?.rendicion?.return_paid === true) return true;
    if (r?.devolucion_receipt_number || r?.devolucion_receipt_date) return true;
    if (r?.rendicion?.return_receipt_number || r?.rendicion?.return_receipt_date) return true;
    return false;
}

function normalizeRow(r) {
    const bu = r?.business_unit ?? {};
    const proj = r?.project ?? {};
    const emp = r?.employee ?? {};
    const cli = r?.client ?? {};
    const ben = r?.beneficiary ?? {};
    const fechaRend = r?.rendicion_cabecera?.register_date ?? null;

    const _n = {
        gestion: (new Date(r?.register_date ?? Date.now())).getFullYear(),
        sociedad: str(bu?.company_name),
        tipoGasto: str(r?.expense_type),
        fechaRendicionRaw: fechaRend,
        fechaRendicionLabel: formatFechaDMYLaPaz(fechaRend),
        region: str(proj?.URegional),
        areaPractica: (() => {
            const nombre = str(proj?.UAreaProyecto);
            const codigo = str(proj?.UAreaProyectoC);
            return codigo ? `${nombre} (${codigo})` : nombre;
        })(),
        subareaPractica: '',
        clienteCodigo: str(cli?.customer_sap_code),
        clienteNombre: str(cli?.customer_name),
        proyectoCodigo: str(proj?.Code),
        proyectoNombre: str(proj?.Name),
        centroReferenciaMk: str(proj?.UEmbaidtm),
        empleadoCodigo: str(emp?.employee_sap_code),
        empleadoNombre: str(emp?.full_name),
        beneficiarioCodigo: str(ben?.code),
        beneficiarioNombre: str(ben?.name),

        amount: nToNumber(r?.amount),
        requestNumber: str(r?.request_number),
        registerDate: r?.register_date ?? null,

        isReembolso: r?.is_reembolso === true || r?.is_reembolso === 1 || (typeof r?.is_reembolso === 'string' && r.is_reembolso.toLowerCase() === 'true'),
        reembolsoPagado: detectReembolsoPagadoFromEvents(r),
        devolucionPagada: detectDevolucionPagadaFromEvents(r),

        jbpmContainerId: r?.jbpm_container_id ?? '',
        jbpmProcessId: r?.jbpm_process_id ?? null
    };

    return { ...r, _n };
}
const N = (row) => row?._n ?? {};

/* ===== Column mappers (solo campos exactos) ===== */
function getGestion(r) { return N(r).gestion; }
function getSociedad(r) { return N(r).sociedad; }
function getTipoGasto(r) { return N(r).tipoGasto; }
function getFechaRendicion(r) { return N(r).fechaRendicionLabel; }
function getRegion(r) { return N(r).region; }
function getAreaPractica(r) { return N(r).areaPractica; }
function getSubareaPractica(r) { return N(r).subareaPractica; }
function getClienteCodigo(r) { return N(r).clienteCodigo; }
function getClienteNombre(r) { return N(r).clienteNombre; }
function getProyectoCodigo(r) { return N(r).proyectoCodigo; }
function getProyectoNombre(r) { return N(r).proyectoNombre; }
function getCentroReferenciaMk(r) { return N(r).centroReferenciaMk; }
function getEmpleadoCodigo(r) { return N(r).empleadoCodigo; }
function getEmpleadoNombre(r) { return N(r).empleadoNombre; }
function getBeneficiarioCodigo(r) { return N(r).beneficiarioCodigo; }
function getBeneficiarioNombre(r) { return N(r).beneficiarioNombre; }

/* ===== Ventanas MES/GESTIÓN para montos ===== */
function monthBoundsFrom(dateRef) {
    const y = dateRef.getUTCFullYear();
    const m = dateRef.getUTCMonth();
    const start = new Date(Date.UTC(y, m, 1, 0, 0, 0, 0));
    const end = new Date(Date.UTC(y, m + 1, 0, 23, 59, 59, 999));
    return [start, end];
}
function startOfYearUTC(d) {
    return new Date(Date.UTC(d.getUTCFullYear(), 0, 1, 0, 0, 0, 0));
}
function endOfDayUTC(d) {
    return new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate(), 23, 59, 59, 999));
}
function dateOrNull(v) {
    if (!v) return null;
    const d = new Date(v);
    return Number.isNaN(d.getTime()) ? null : d;
}
function computeTimeWindows(regDate) {
    const reg = dateOrNull(regDate) ?? new Date();
    const [fi, ff] = Array.isArray(filtersUi.dateRange) ? filtersUi.dateRange : [null, null];

    let monthStart, monthEnd;
    if (fi && ff) {
        const dfi = new Date(fi);
        const dff = new Date(ff);
        const sameMonth = dfi.getFullYear() === dff.getFullYear() && dfi.getMonth() === dff.getMonth();
        if (sameMonth) {
            const [ms, me] = monthBoundsFrom(new Date(Date.UTC(dff.getFullYear(), dff.getMonth(), 1)));
            monthStart = ms;
            monthEnd = me;
        } else {
            const [ms, me] = monthBoundsFrom(new Date(Date.UTC(reg.getUTCFullYear(), reg.getUTCMonth(), 1)));
            monthStart = ms;
            monthEnd = me;
        }
    } else {
        const [ms, me] = monthBoundsFrom(new Date(Date.UTC(reg.getUTCFullYear(), reg.getUTCMonth(), 1)));
        monthStart = ms;
        monthEnd = me;
    }

    const gestionRef = ff ? new Date(ff) : new Date(reg);
    const gestionIni = startOfYearUTC(new Date(Date.UTC(gestionRef.getFullYear(), 0, 1)));
    const gestionFin = ff ? endOfDayUTC(new Date(ff)) : endOfDayUTC(new Date());

    return { monthStart, monthEnd, gestionIni, gestionFin };
}

/* ===== Detecciones reembolso/devolución ===== */
function isReembolsoRow(r) {
    return N(r).isReembolso === true;
}
function isReembolsoPagado(r) {
    return N(r).reembolsoPagado === true;
}
function isDevolucionPagada(r) {
    return N(r).devolucionPagada === true;
}

/* ===== Totales por solicitud ===== */
const totalsByReq = ref({});
const loadingReqs = ref(new Set());

async function loadTotalsForRows(rowsArr = []) {
    const items = rowsArr
        .filter((r) => r?.request_number)
        .map((r) => ({ rn: String(r.request_number), amount: N(r).amount, row: r }))
        .filter(({ rn }) => totalsByReq.value[rn] === undefined && !loadingReqs.value.has(rn));

    const chunk = 4;
    for (let i = 0; i < items.length; i += chunk) {
        const batch = items.slice(i, i + chunk).map(async ({ rn, amount, row }) => {
            loadingReqs.value.add(rn);
            try {
                let rendido = 0;
                const cab = await getCabeceraByRequestNumber(rn);
                if (cab?.id) {
                    const dets = await getDetallesByCabeceraId(cab.id).catch(() => []);
                    rendido = (dets || []).reduce((acc, d) => acc + nToNumber(d?.respaldo_importe), 0);
                }

                const diff = (cents(rendido) - cents(amount)) / 100;
                const pagadoReembolso = isReembolsoPagado(row);
                const pagadoDevolucion = isDevolucionPagada(row);

                let devuelto = 0;
                let aReembolsar = 0;

                if (diff < 0) {
                    devuelto = pagadoDevolucion ? Math.max(-diff, 0) : 0;
                    aReembolsar = 0;
                } else if (diff > 0) {
                    aReembolsar = pagadoReembolso ? 0 : Math.max(diff, 0);
                    devuelto = pagadoReembolso ? Math.max(diff, 0) : 0;
                } else {
                    devuelto = 0;
                    aReembolsar = 0;
                }

                totalsByReq.value = {
                    ...totalsByReq.value,
                    [rn]: {
                        rendido,
                        diff,
                        devuelto,
                        aReembolsar,
                        isReembolso: isReembolsoRow(row),
                        reembolsoPagado: pagadoReembolso,
                        devolucionPagada: pagadoDevolucion
                    }
                };
            } catch {
                const diff = -nToNumber(amount);
                totalsByReq.value = {
                    ...totalsByReq.value,
                    [rn]: {
                        rendido: 0,
                        diff,
                        devuelto: 0,
                        aReembolsar: 0,
                        isReembolso: isReembolsoRow(row),
                        reembolsoPagado: false,
                        devolucionPagada: false
                    }
                };
            } finally {
                loadingReqs.value.delete(rn);
            }
        });
        await Promise.all(batch);
    }
}
function getPartsFromCache(row) {
    const rn = String(row?.request_number ?? '');
    const c = totalsByReq.value[rn];
    const monto = N(row).amount;
    if (!c) return { monto, devuelto: 0, aReembolsar: 0 };
    return { monto, devuelto: nToNumber(c.devuelto), aReembolsar: nToNumber(c.aReembolsar) };
}
function calcMontos(row) {
    const reg = dateOrNull(row?.register_date) ?? new Date();
    const { monthStart, monthEnd, gestionIni, gestionFin } = computeTimeWindows(reg);
    const inMonth = reg >= monthStart && reg <= monthEnd;
    const inGestion = reg >= gestionIni && reg <= gestionFin;
    const parts = getPartsFromCache(row);

    return {
        gastoMes: inMonth ? parts.monto : 0,
        gastoAcum: inGestion ? parts.monto : 0,
        devueltoMes: inMonth ? parts.devuelto : 0,
        devueltoAcum: inGestion ? parts.devuelto : 0,
        reembolsarMes: inMonth ? parts.aReembolsar : 0,
        reembolsarAcum: inGestion ? parts.aReembolsar : 0
    };
}

/* ===== Backend paging & params ===== */
function normalizeDate(d) {
    if (!d) return null;
    if (typeof d === 'string') return d;
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
}
function toBackendPaging() {
    const page = Math.floor((first.value ?? 0) / (rows.value ?? 10)) + 1;
    const page_size = rows.value ?? 10;
    return { page, page_size, sortBy: sortField.value ?? 'register_date', sortDesc: (sortOrder.value ?? -1) === -1 };
}
const DEFAULT_JBPM_STATES = [
    Globals.getEstadoNombre(0),
    Globals.getEstadoNombre(1),
    Globals.getEstadoNombre(2),
    Globals.getEstadoNombre(3),
    Globals.getEstadoNombre(4),
    Globals.getEstadoNombre(5)
];
function buildParams() {
    const paging = toBackendPaging();
    const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
    const params = { ...paging, mode: 'report', tz, include_detail: false, flat_detail: true };

    if (filtersUi.tipoSolicitud) params.expense_type = filtersUi.tipoSolicitud;

    params.jbpm_instance_state =
        filtersUi.estado !== null && filtersUi.estado !== undefined
            ? [Globals.getEstadoNombre(Number(filtersUi.estado))]
            : DEFAULT_JBPM_STATES;

    if (Array.isArray(filtersUi.dateRange) && filtersUi.dateRange[0] && filtersUi.dateRange[1]) {
        params.fi = normalizeDate(filtersUi.dateRange[0]);
        params.ff = normalizeDate(filtersUi.dateRange[1]);
    }

    if (filtersUi.empleadoSel) {
        const sel = filtersUi.empleadoSel;
        const id = sel?.id ?? sel?.employee_id ?? null;
        if (id != null && String(id).trim() !== '') params.employee_id = String(id).trim();
    }

    if (filtersUi.beneficiarioSel) {
        params.business_partners_id = String(filtersUi.beneficiarioSel.sap_code ?? filtersUi.beneficiarioSel.id ?? '').trim();
    }

    const g = filters.value?.global?.value?.trim();
    if (g) params.q = g;

    return params;
}

/* ===== Carga y eventos tabla ===== */
async function loadPage() {
    loading.value = true;
    try {
        const params = buildParams();
        const resp = await SolicitudServices.getAllPaginated(params);
        const data = resp?.data?.data ?? resp?.data ?? resp?.items ?? [];
        const total = resp?.data?.totalRecords ?? resp?.totalRecords ?? resp?.meta?.total ?? data.length;
        const pageSize = resp?.data?.pageSize ?? resp?.pageSize ?? resp?.meta?.pageSize ?? rows.value;
        const page = resp?.data?.page ?? resp?.page ?? resp?.meta?.page ?? 1;

        processList.value = data.map(normalizeRow);
        totalRecords.value = total;
        rows.value = pageSize;
        first.value = (page - 1) * pageSize;

        await loadTotalsForRows(processList.value);
    } catch (e) {
        console.error('Error cargando reporte', e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar el reporte', life: 4000 });
    } finally {
        loading.value = false;
    }
}
function onLazy(e) {
    first.value = e.first ?? first.value ?? 0;
    rows.value = e.rows ?? rows.value ?? 10;
    sortField.value = e.sortField ?? sortField.value ?? 'register_date';
    sortOrder.value = e.sortOrder ?? sortOrder.value ?? -1;
    loadPage();
}

/* ===== Acciones: ver detalle, ver proceso, ver diagrama ===== */
function verDetalle(row) {
    router.push({
        name: 'rendicion-gasto-cliente',
        params: { tipo: 'gasto-cliente', id: row.id },
        query: { parentTipo: 'cabecera', action: 'view-only' }
    });
}

/* Proceso (historial de tareas) */
const eventsDialog = reactive({ visible: false, row: null });
const processedEvents = ref([]);
function verProceso(row) {
    eventsDialog.row = row;
    const lista = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
    const filtradas = lista.filter((e) => e?.action_event === 'completed' || !!e?.end_date);
    filtradas.sort((a, b) => new Date(b.created_date) - new Date(a.created_date));
    processedEvents.value = filtradas.map((e) => (eventMapper(e)));
    eventsDialog.visible = true;
}
function eventMapper(e) {
    return {
        id: e.id,
        taskName: e.task_name || '(sin nombre)',
        comment: e.comment || '—',
        user: e?.usuario_asignado?.nombre_completo || e?.usuario_asignado?.username || `User #${e?.usuario_asignado_id}`,
        group: e?.group?.nombre || '',
        status: e.action_event || 'completed',
        start: e.start_date || e.created_date,
        end: e.end_date || null,
        created: e.created_date,
        cumplimiento: e.compliance_status || '',
        plazo: e.deadline_status || ''
    };
}
function statusLabel(ev) {
    if (ev?.status) return ev.status;
    return ev?.end ? 'completed' : 'observed';
}
function statusSeverity(ev) {
    const s = (ev?.status || '').toLowerCase();
    const vencido = (ev?.cumplimiento || '').toLowerCase().includes('vencido');
    if (vencido) return 'danger';
    if (s === 'completed') return 'success';
    if (s === 'observed') return 'warn';
    if (s === 'rejected') return 'danger';
    if (s === 'cancelled' || s === 'canceled') return 'danger';
    if (['in_progress', 'started', 'claimed', 'created', 'pending', ''].includes(s)) return 'info';
    return 'info';
}
function evBorderClass(ev) {
    const sev = statusSeverity(ev);
    if (sev === 'danger') return 'border-red-300';
    if (sev === 'success') return 'border-green-300';
    if (sev === 'warn') return 'border-amber-300';
    return 'border-blue-400';
}
function formatearFecha(fechaRaw) {
    const fecha = new Date(fechaRaw);
    const y = String(fecha.getFullYear());
    const m = String(fecha.getMonth() + 1).padStart(2, '0');
    const d = String(fecha.getDate()).padStart(2, '0');
    const hh = String(fecha.getHours()).padStart(2, '0');
    const mm = String(fecha.getMinutes()).padStart(2, '0');
    return `${d}/${m}/${y} ${hh}:${mm}`;
}

/* Diagrama (imagen SVG/PNG desde KIE) */
const imageCache = new Map();
const dialog = reactive({ visible: false, loading: false, dataUri: '', contentType: '', containerId: '', instanceId: '', zoom: 1 });

function zoomIn() { dialog.zoom = Math.min(dialog.zoom + 0.1, 4); }
function zoomOut() { dialog.zoom = Math.max(dialog.zoom - 0.1, 0.2); }
function zoomReset() { dialog.zoom = 1; }

function abrirNuevaPestana() {
    if (!dialog.dataUri) return;
    const win = window.open();
    if (win) win.document.write(`<iframe src="${dialog.dataUri}" frameborder="0" style="width:100%;height:100%"></iframe>`);
}
function descargarSVG() {
    if (dialog.dataUri) downloadDataUri(`proceso_${dialog.instanceId}.svg`, dialog.dataUri);
}
async function descargarPNG() {
    try {
        const url = await svgDataUriToPngBlobUrl(dialog.dataUri);
        downloadUrl(url, `proceso_${dialog.instanceId}.png`);
        URL.revokeObjectURL(url);
    } catch (e) {
        console.error('No se pudo convertir a PNG', e);
        toast.add({ severity: 'warn', summary: 'Atención', detail: 'No se pudo exportar a PNG', life: 4000 });
    }
}
function downloadDataUri(filename, dataUri) {
    const a = document.createElement('a');
    a.href = dataUri;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
}
function downloadUrl(objectUrl, filename) {
    const a = document.createElement('a');
    a.href = objectUrl;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
}
function loadImage(src) {
    return new Promise((resolve, reject) => {
        const img = new Image();
        img.onload = () => resolve(img);
        img.onerror = reject;
        img.src = src;
    });
}
async function svgDataUriToPngBlobUrl(svgDataUri, targetWidth = 1600) {
    const img = await loadImage(svgDataUri);
    const ratio = img.naturalWidth ? img.naturalHeight / img.naturalWidth : 1;
    const width = targetWidth;
    const height = Math.round(width * ratio);
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    ctx.drawImage(img, 0, 0, width, height);
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png', 0.92));
    return URL.createObjectURL(blob);
}
async function verDiagrama(row) {
    const containerId = row.jbpm_container_id;
    const instanceId = row.jbpm_process_id;
    if (!containerId || !instanceId) {
        toast.add({ severity: 'warn', summary: 'Atención', detail: 'Faltan containerId o instanceId', life: 3000 });
        return;
    }
    dialog.visible = true;
    dialog.loading = true;
    dialog.dataUri = '';
    dialog.contentType = '';
    dialog.containerId = containerId;
    dialog.instanceId = instanceId;
    dialog.zoom = 1;

    const cacheKey = `${containerId}:${instanceId}`;
    if (imageCache.has(cacheKey)) {
        const { dataUri, contentType } = imageCache.get(cacheKey);
        dialog.dataUri = dataUri;
        dialog.contentType = contentType;
        dialog.loading = false;
        return;
    }
    try {
        const { dataUri, contentType } = await SolicitudServices.image(containerId, instanceId);
        dialog.dataUri = dataUri;
        dialog.contentType = contentType;
        imageCache.set(cacheKey, { dataUri, contentType });
    } catch (e) {
        console.error('Error cargando imagen', e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar el diagrama', life: 4000 });
    } finally {
        dialog.loading = false;
    }
}

/* ===== Export ===== */
function mapRowForExport(r) {
    const m = calcMontos(r);
    return {
        Gestión: getGestion(r),
        Sociedad: getSociedad(r),
        'Tipo de Gasto': getTipoGasto(r),
        'Fecha Rendición': getFechaRendicion(r),
        Región: getRegion(r),
        'Área Práctica / CC': getAreaPractica(r),
        'Subárea Práctica': getSubareaPractica(r),
        'Código Cliente': getClienteCodigo(r),
        'Nombre Cliente': getClienteNombre(r),
        'Código Proyecto': getProyectoCodigo(r),
        'Nombre Proyecto': getProyectoNombre(r),
        'Centro Referencia (MK)': getCentroReferenciaMk(r),
        'Código Empleado Solicitante': getEmpleadoCodigo(r),
        'Nombre Empleado Solicitante': getEmpleadoNombre(r),
        'Código Beneficiario': getBeneficiarioCodigo(r),
        'Nombre Beneficiario': getBeneficiarioNombre(r),
        'Monto Gasto Mes': Number(m.gastoMes || 0),
        'Total, Monto Acumulado': Number(m.gastoAcum || 0),
        'Monto Devuelto Mes': Number(m.devueltoMes || 0),
        'Total, Monto Devuelto Acumulado': Number(m.devueltoAcum || 0),
        'Monto a Reembolsar Mes': Number(m.reembolsarMes || 0),
        'Total, Monto a Reembolsar Acumulado': Number(m.reembolsarAcum || 0)
    };
}
async function fetchAllRowsForExport(maxPageSize = 1000) {
    const base = buildParams();
    const acc = [];
    let page = 1;
    let total = 0;
    do {
        const params = { ...base, page, page_size: maxPageSize };
        const resp = await SolicitudServices.getAllPaginated(params);
        const data = resp?.data?.data ?? resp?.data ?? resp?.items ?? [];
        total = resp?.data?.totalRecords ?? resp?.totalRecords ?? resp?.meta?.total ?? total;
        if (Array.isArray(data) && data.length) acc.push(...data);
        if (!Array.isArray(data) || data.length === 0 || (total && acc.length >= total)) break;
        page++;
    } while (true);
    return acc.map(normalizeRow);
}
async function exportExcel() {
    const xlsxMod = await import('xlsx');
    const XLSX = xlsxMod?.default?.utils ? xlsxMod.default : xlsxMod;
    try {
        loading.value = true;
        const allRows = await fetchAllRowsForExport(1000);
        await loadTotalsForRows(allRows);
        const data = allRows.length ? allRows.map(mapRowForExport) : [mapRowForExport({})];
        const wb = XLSX.utils.book_new();
        const ws = XLSX.utils.json_to_sheet(data);
        XLSX.utils.book_append_sheet(wb, ws, 'Reporte');
        const nombre = `reporte_cabecera_${new Date().toISOString().slice(0, 10)}.xlsx`;
        XLSX.writeFile(wb, nombre);
        toast.add({ severity: 'success', summary: 'Exportación exitosa', detail: 'Se generó el archivo Excel', life: 3000 });
    } catch (e) {
        console.error('Error exportando Excel:', e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo exportar a Excel', life: 4000 });
    } finally {
        loading.value = false;
    }
}
function mapRowForPdf(r) {
    const m = calcMontos(r);
    return {
        Fecha: getFechaRendicion(r),
        Empleado: getEmpleadoNombre(r),
        Beneficiario: getBeneficiarioNombre(r),
        'Tipo de Gasto': getTipoGasto(r),
        'Devuelto Mes (Bs)': Number(m.devueltoMes || 0),
        'Devuelto Acum. (Bs)': Number(m.devueltoAcum || 0),
        'A Reembolsar Mes (Bs)': Number(m.reembolsarMes || 0)
    };
}
async function exportPDF() {
    const jsPDF = (await import('jspdf')).default;
    const autoTable = (await import('jspdf-autotable')).default;
    try {
        loading.value = true;

        const allRows = await fetchAllRowsForExport(1000);
        await loadTotalsForRows(allRows);

        const mapped = allRows.length ? allRows.map(mapRowForPdf) : [mapRowForPdf({})];

        const doc = new jsPDF({ unit: 'pt', format: 'a4' });
        doc.setFontSize(12);
        doc.text('Reporte Cabecera', 40, 40);

        autoTable(doc, {
            startY: 60,
            head: [Object.keys(mapped[0])],
            body: mapped.map((r) => Object.values(r)),
            styles: { fontSize: 9, cellPadding: 4, halign: 'center', valign: 'middle' },
            headStyles: { fillColor: [178, 34, 34], textColor: 255, fontStyle: 'bold' },
            alternateRowStyles: { fillColor: [250, 250, 250] },
            margin: { left: 40, right: 40 },
            theme: 'grid'
        });

        const nombre = `reporte_cabecera_${new Date().toISOString().slice(0, 10)}.pdf`;
        doc.save(nombre);
        toast.add({
            severity: 'success',
            summary: 'Exportación exitosa',
            detail: 'Se generó el archivo PDF (cabecera roja)',
            life: 3000
        });
    } catch (e) {
        console.error('Error exportando PDF:', e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo exportar a PDF', life: 4000 });
    } finally {
        loading.value = false;
    }
}

/* ===== Chips texto header filtros activos ===== */
const tipoSolicitudLabel = computed(() => {
    const opt = tipoSolicitudGasto.find((o) => o.code === filtersUi.tipoSolicitud);
    return opt ? `Tipo: ${opt.name}` : '';
});
const estadoLabel = computed(() => {
    const opt = options.estadosSolicitud.find((o) => o.code === filtersUi.estado);
    return opt ? `Estado: ${opt.label}` : '';
});
function formatDMYHMfiltro(v) {
    if (!v) return '';
    const d = new Date(v);
    if (Number.isNaN(d.getTime())) return '';
    return new Intl.DateTimeFormat('es-BO', { timeZone: 'America/La_Paz', day: '2-digit', month: '2-digit', year: 'numeric' }).format(d);
}
const filtrosActivosTexto = computed(() => {
    const parts = [];
    if (filtersUi.dateRange && filtersUi.dateRange[0] && filtersUi.dateRange[1]) {
        parts.push(`Fecha: ${formatDMYHMfiltro(filtersUi.dateRange[0])} a ${formatDMYHMfiltro(filtersUi.dateRange[1])}`);
    }
    if (filtersUi.tipoSolicitud) parts.push(tipoSolicitudLabel.value.replace('Tipo: ', ''));
    if (filtersUi.estado !== null && filtersUi.estado !== undefined) parts.push(estadoLabel.value.replace('Estado: ', ''));
    if (filtersUi.empleadoSel) parts.push(`Sol.: ${filtersUi.empleadoSel.name || filtersUi.empleadoSel.sap_code}`);
    if (filtersUi.beneficiarioSel) parts.push(`Ben.: ${filtersUi.beneficiarioSel.name || filtersUi.beneficiarioSel.sap_code}`);
    if (globalSearch.value) parts.push(`Buscar: "${globalSearch.value}"`);
    return parts.length ? parts.join(' · ') : '';
});

/* ===== Mounted ===== */
onMounted(async () => {
    const today = new Date();
    filtersUi.dateRange = [today, today];
    activePreset.value = 'hoy';
    utilsSla.buildRulesIndex([]);
    await loadPage();
});
</script>

<style>
.sticky-actions {
    min-width: 180px;
    justify-content: flex-end;
}

.sticky-filters {
    min-height: 100px;
    transition: all 0.15s ease-in-out;
}

.compact-dt :deep(.p-datatable-thead > tr > th),
.compact-dt :deep(.p-datatable-tbody > tr > td) {
    padding-top: 0.5rem;
    padding-bottom: 0.5rem;
}
.compact-dt :deep(.p-datatable-bodies > tr:nth-child(odd)),
.compact-dt :deep(.p-datatable-tbody > tr:nth-child(odd)) {
    background-color: rgba(0, 0, 0, 0.02);
}

.svg-scroll-wrapper {
    position: relative;
    width: 100%;
    height: 70vh;
    overflow: auto;
    background: #fafafa;
    border: 1px solid #eee;
    border-radius: 12px;
    padding: 16px;
    z-index: 0;
}
.svg-img {
    display: block;
    max-width: none;
}

.p-dialog-header,
.p-dialog-header .p-dialog-header-actions {
    position: relative;
    z-index: 10;
}
.events-scroll {
    max-height: 60vh;
    overflow-y: auto;
}
</style>
