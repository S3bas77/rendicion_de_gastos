<template>
    <div class="w-full">
        <Toast />

        <!-- HEADER / TÍTULO -->
        <div class="flex items-center justify-between mb-2 border-b border-surface-200">
            <div>
                <h3 class="pt-4 font-bold text-surface-700 tracking-tight">Reporte de Solicitudes y Rendiciones</h3>
            </div>

            <div class="flex items-center gap-2 sticky-actions">
                <span class="hidden md:inline text-xs text-surface-500 mr-2">Exportar</span>
                <Button
                    label="Excel"
                    icon="pi pi-file-excel"
                    severity="success"
                    outlined
                    class="!rounded-xl"
                    @click="exportExcel('solicitudRendicion')"
                    :disabled="loading"
                /><!--
                <Button
                    label="PDF"
                    icon="pi pi-file-pdf"
                    severity="danger"
                    outlined
                    class="!rounded-xl"
                    @click="exportPDF"
                    :disabled="loading"
                />-->
            </div>
        </div>

        <!-- FILTROS -->
        <div class="card !rounded-2xl !shadow-sm border border-surface-200 bg-surface-50 sticky-filters mb-4">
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
                        inputClass="min-w-[360px]"
                        :inputStyle="{ minWidth: '180px' }"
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
        <div class="card !rounded-2xl !shadow-sm border border-surface-200 bg-surface-50 sticky-filters mb-4">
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
                :rowsPerPageOptions="[5, 20, 50, 100, 150]"
                paginatorTemplate="RowsPerPageDropdown CurrentPageReport PrevPageLink NextPageLink"
                currentPageReportTemplate="Mostrando {first} a {last} de {totalRecords} solicitudes"
                scrollable
                :scrollHeight="'calc(100vh - 230px)'"
                class="compact-dt shadow-sm rounded-2xl"
                @page="onLazy"
                @sort="onLazy"
            >
                <template #header>
                    <div class="flex items-center justify-between px-3 py-2 bg-surface-100 rounded-t-2xl border-b border-surface-200">
                        <span class="text-sm text-surface-500">{{ filtrosActivosTexto }}</span>
                    </div>
                </template>

                <!-- CAMPOS PRINCIPALES -->
                <Column field="request_number" header="Nº Solicitud Fondo" frozen align-frozen="left" class="min-w-41 font-semibold" />
                <Column field="register_date" header="Fecha Sol. Fondo" class="min-w-48">
                    <template #body="{ data }">{{ formatDMYHM(data.register_date) }}</template>
                </Column>
                <Column field="business_unit" header="Sociedad" class="min-w-48">
                    <template #body="{ data }">{{ data.business_unit.company_name }}</template>
                </Column>
                <Column field="usuario_owner" header="Usuario que Procesó" class="min-w-48">
                    <template #body="{ data }">{{ data.usuario_owner.username }}</template>
                </Column>
                <Column header="Código Empleado" class="min-w-22">
                    <template #body="{ data }">{{ getEmpleadoCodigo(data) }}</template>
                </Column>
                <Column header="Nombre Empleado" class="min-w-60">
                    <template #body="{ data }">{{ getEmpleadoNombre(data) }}</template>
                </Column>
                <Column header="Código Beneficiario" class="min-w-22">
                    <template #body="{ data }">{{ getBeneficiarioCodigo(data) }}</template>
                </Column>
                <Column header="Nombre Beneficiario" class="min-w-60">
                    <template #body="{ data }">{{ getBeneficiarioNombre(data) }}</template>
                </Column>
                <Column header="Monto Solicitado" class="min-w-22 text-right">
                    <template #body="{ data }"
                        ><span class="font-semibold">{{ formatMonto(data.amount) }}</span></template
                    >
                </Column>
                <Column header="Código Cliente" class="min-w-24">
                    <template #body="{ data }">{{ getClienteCodigo(data) }}</template>
                </Column>
                <Column header="Nombre Cliente" class="min-w-60">
                    <template #body="{ data }">{{ getClienteNombre(data) }}</template>
                </Column>
                <Column header="Código Proyecto" class="min-w-42">
                    <template #body="{ data }">{{ getProyectoCodigo(data) }}</template>
                </Column>
                <Column header="Nombre Proyecto" class="min-w-145">
                    <template #body="{ data }">{{ getProyectoNombre(data) }}</template>
                </Column>
                <Column header="Contacto Cliente Gasto" class="min-w-40">
                    <template #body="{ data }">{{ getContactoClienteGasto(data) }}</template>
                </Column>
                 <Column field="title" header="Concepto del gasto" sortable class="min-w-80">
            <template #body="{ data }">
                <span>{{ utils.solicitudValue(data) }}</span>
            </template>
        </Column>
                <Column field="description" header="Descripción del Gasto" class="min-w-76" />
                <Column header="Fecha Desembolso" class="min-w-48">
                    <template #body="{ data }">
                        <span v-if="esFechaDesembolsoValida(data)">
                            {{ formatDMYHM(getFechaDesembolso(data)) }}
                        </span>
                        <span v-else>—</span>
                    </template>
                </Column>
                <Column header="Monto Desembolsado" class="min-w-30">
                    <template #body="{ data }">{{ formatMonto(getMontoDesembolsado(data)) }}</template>
                </Column>
                <Column header="Número Rendición" class="min-w-44">
                    <template #body="{ data }">{{
                        (data?.rendicion_cabecera?.rendicion_number || data?.rendicion?.codigo) ?? '—'
                    }}</template>
                </Column>
                <Column header="Fecha Rendición" class="min-w-48">
                    <template #body="{ data }">
                        <span v-if="esFechaDesembolsoValida(data)">
                            {{ formatDMYHM(getFechaRendicion(data)) }}
                        </span>
                        <span v-else>—</span>
                    </template>
                </Column>
                <!-- Totales del backend -->
                <Column header="Monto Rendido" class="min-w-30 text-right">
                    <template #body="{ data }">
                        {{ formatMonto(getTotals(data).rendido) }}
                    </template>
                </Column>
                <Column header="Saldo a Rendir" class="min-w-30 text-right">
                    <template #body="{ data }">
                        <span :class="getTotals(data).saldoARendir > 0 ? 'text-red-600 font-semibold' : ''">
                            {{ formatMonto(getTotals(data).saldoARendir) }}
                        </span>
                    </template>
                </Column>
                <Column header="Monto Devuelto" class="min-w-30 text-right">
                    <template #body="{ data }">
                        <span :class="getTotals(data).devuelto > 0 ? 'text-green-700 font-semibold' : ''">
                            {{ formatMonto(getTotals(data).devuelto) }}
                        </span>
                    </template>
                </Column>
                <Column header="A Reembolsar" class="min-w-30 text-right">
                    <template #body="{ data }">
                        <span :class="getTotals(data).aReembolsar > 0 ? 'text-amber-700 font-semibold' : ''">
                            {{ formatMonto(getTotals(data).aReembolsar) }}
                        </span>
                    </template>
                </Column>

                <Column header="Estado Solicitud" class="min-w-40">
                    <template #body="{ data }">{{ getFlowStateDisplay(data) }}</template>
                </Column>

                <!-- ACCIONES -->
                <Column frozen align-frozen="right" :exportable="false" header="Acciones" class="min-w-44 text-center">
                    <template #body="{ data }">
                        <div class="flex justify-center gap-2">
                            <Button
                                v-if="data.jbpm_process_id"
                                icon="pi pi-history"
                                text
                                size="small"
                                class="!rounded-lg hover:!bg-surface-100"
                                @click="openEvents(data)"
                                v-tooltip="'Ver eventos procesados'"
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
                                @click="viewRequest(data)"
                                v-tooltip="'Visualizar solicitud'"
                            />
                        </div>
                    </template>
                </Column>
            </DataTable>
        </div>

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
                    <b>Tipo:</b> {{ dialog.contentType }}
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
                    :alt="`Proceso ${dialog.instanceId}`"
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

        <!-- Dialog: Eventos procesados -->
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
                        <span v-if="ev.group"> &nbsp;|&nbsp; <span class="font-bold">Grupo:</span> {{ ev.group }}</span>
                    </div>

                    <div class="text-sm text-surface-700">
                        <span class="font-bold">Creado:</span> {{ formatearFecha(ev.created) }}
                        <span v-if="ev.start"
                            >&nbsp;|&nbsp; <span class="font-bold">Inicio:</span> {{ formatearFecha(ev.start) }}</span
                        >
                        <span v-if="ev.end"> &nbsp;|&nbsp;<span class="font-bold">Fin:</span> {{ formatearFecha(ev.end) }}</span>
                    </div>

                    <div class="text-sm text-surface-500" v-if="ev.cumplimiento || ev.plazo">
                        <span v-if="ev.cumplimiento"><span class="font-bold">Cumplimiento:</span> {{ ev.cumplimiento }}</span>
                        <span v-if="ev.plazo">&nbsp;|&nbsp; <span class="font-bold">Plazo:</span> {{ ev.plazo }}</span>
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
import { useReporteGeneral } from '@/modules/reports/composables/useReporteGeneral';

// PrimeVue
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import DatePicker from 'primevue/datepicker';
import Select from 'primevue/select';
import InputText from 'primevue/inputtext';
import Button from 'primevue/button';
import Dialog from 'primevue/dialog';
import Tag from 'primevue/tag';
import Toast from 'primevue/toast';
import { useToast } from 'primevue/usetoast';
import { ref, onMounted } from 'vue';
import utils from '@/utils/utils';

const toast = useToast();

// Lista dinámica de tareas a filtrar (si procede)
const TASKS_PRESET = ref(['Registro RG en Sistema contable SAP']);

const {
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
    onClearBeneficiarioFiltro,

    // totales del backend
    getTotals,

    // formatos y mappers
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

    // export
    exportExcel,
    exportPDF,

    // acciones
    viewRequest,

    // diálogos y eventos
    dialog,
    verDiagrama,
    zoomIn,
    zoomOut,
    zoomReset,
    abrirNuevaPestana,
    descargarSVG,
    descargarPNG,
    eventsDialog,
    processedEvents,
    openEvents,
    statusLabel,
    statusSeverity,
    evBorderClass,
    formatearFecha,

    // chips
    filtrosActivosTexto,

    // tareas
    toggleTaskFilter,
    setOnlyCompleted,
    setTaskNames
} = useReporteGeneral();

onMounted(() => {
    // Activa filtro por tareas si lo necesitas
    toggleTaskFilter(false);
    setOnlyCompleted(true);
    setTaskNames(TASKS_PRESET.value);
    loadPage();
});

const esFechaDesembolsoValida = (row) => {
    const raw = getFechaDesembolso(row);

    if (!raw) return false;

    const rawStr = String(raw).trim();

    // 1) Caso exacto o parecido al de la BD
    if (rawStr.includes('0001-12-31')) {
        return false;
    }

    // 2) Si ya viene formateado tipo "31/12/1, 07:26 p. m."
    //    lo descartamos si contiene el año "1," o "0001"
    if (rawStr.includes(' 1,') || rawStr.includes('/1,') || rawStr.includes('0001')) {
        return false;
    }

    // 3) Intentamos parsear como Date por si viene en formato ISO/fecha cruda
    const d = raw instanceof Date ? raw : new Date(raw);
    if (Number.isNaN(d.getTime())) return false;

    const year = d.getFullYear();

    // Regla de negocio: no mostrar años "antiguos"
    if (year <= 1900 || year === 1) {
        return false;
    }

    return true;
};
</script>

<style>
/* Cabecera de acciones siempre visible cerca del top */
.sticky-actions {
    min-width: 180px;
    justify-content: flex-end;
}

/* Tarjeta de filtros principal pegajosa */
.sticky-filters {
    min-height: 100px;
    transition: all 0.15s ease-in-out;
}

/* DataTable más compacta y legible */
.compact-dt :deep(.p-datatable-thead > tr > th),
.compact-dt :deep(.p-datatable-tbody > tr > td) {
    padding-top: 0.5rem;
    padding-bottom: 0.5rem;
}
.compact-dt :deep(.p-datatable-tbody > tr:nth-child(odd)) {
    background-color: rgba(0, 0, 0, 0.02);
}

/* Scroll SVG */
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

/* Dialog header por encima del contenido scrollable */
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
