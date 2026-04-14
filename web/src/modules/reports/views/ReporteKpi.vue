<!-- src/modules/gastos/views/RendicionKpiResumen.vue -->
<template>
    <div class="w-full">
        <Toast />

        <!-- HEADER / TÍTULO -->
        <div class="flex items-center justify-between mb-2 border-b border-surface-200">
            <div>
                <h3 class="pt-4 font-bold text-surface-700 tracking-tight">Reporte de KPIs Por usuario</h3>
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
                    :disabled="loading || !kpiRows.length"
                />
            </div>
        </div>

        <!-- FILTROS -->
        <div class="card !rounded-2xl !shadow-sm border border-surface-200 bg-surface-50 sticky-filters mb-4">
            <div class="grid grid-cols-12 gap-3 items-start md:items-end px-3 py-3">
                <!-- Usuario -->
                <div class="col-span-12 md:col-span-4 lg:col-span-3">
                    <label class="block text-sm font-semibold text-surface-600 mb-1">Usuario</label>
                    <AutoComplete
                        v-model="empleadoSeleccionado"
                        :suggestions="empleadoSugs"
                        optionLabel="name"
                        placeholder="Buscar usuario..."
                        dropdown
                        class="w-full"
                        @complete="onCompleteEmpleado"
                        @dropdown-click="onDropdownEmpleado"
                        @item-select="onSelectEmpleado"
                    />
                    <small class="text-xs text-surface-400" v-if="empleadoSeleccionado">
                        <!-- Aquí puedes mostrar info del usuario si quieres -->
                    </small>
                    <small class="text-xs text-surface-400" v-else> Seleccione un usuario para calcular sus KPIs. </small>
                </div>

                <!-- Rango de fechas -->
                <div class="col-span-12 md:col-span-4 lg:col-span-4">
                    <label class="block text-sm font-semibold text-surface-600 mb-1" for="dateRange"> Rango de fechas </label>
                    <DatePicker
                        inputId="dateRange"
                        v-model="dateRange"
                        selectionMode="range"
                        showIcon
                        dateFormat="yy-mm-dd"
                        showButtonBar
                        class="w-full"
                        inputClass="w-full"
                        :inputStyle="{ minWidth: '0' }"
                    />
                </div>

                <!-- Presets rápidos -->
                <div class="col-span-12 md:col-span-4 lg:col-span-3">
                    <span class="block text-sm font-semibold text-surface-600 mb-1">Rápidos</span>
                    <div class="flex items-center gap-1 flex-wrap">
                        <Button size="small" text :outlined="!isPreset('hoy')" @click="applyPreset('hoy')"> Hoy </Button>
                        <Button size="small" text :outlined="!isPreset('semana')" @click="applyPreset('semana')"> Semana </Button>
                        <Button size="small" text :outlined="!isPreset('mes')" @click="applyPreset('mes')"> Mes </Button>
                        <Button size="small" text :outlined="!isPreset('ultimos30')" @click="applyPreset('ultimos30')">
                            Últimos 30
                        </Button>
                    </div>
                </div>

                <!-- Acciones -->
                <div class="col-span-12 md:col-span-6 lg:col-span-2 flex flex-col md:flex-row gap-2 md:justify-end">
                    <Button
                        label="Aplicar"
                        icon="pi pi-filter"
                        severity="primary"
                        class="!rounded-xl w-full md:w-auto"
                        :disabled="loading"
                        @click="aplicarFiltroEmpleado"
                    />
                    <Button
                        label="Reset"
                        icon="pi pi-refresh"
                        severity="secondary"
                        class="!rounded-xl w-full md:w-auto"
                        :disabled="loading"
                        @click="resetEmpleado"
                    />
                </div>
            </div>
        </div>

        <!-- TABLA KPI -->
        <div class="card !rounded-2xl !shadow-sm border border-surface-200 bg-surface-50 sticky-filters mb-4">
            <DataTable
                ref="dtRef"
                dataKey="id"
                :value="kpiRows"
                :loading="loading"
                :rowHover="true"
                class="compact-dt shadow-sm rounded-2xl"
                responsiveLayout="scroll"
            >
                <template #header>
                    <div class="flex items-center justify-between px-3 py-2 bg-surface-100 rounded-t-2xl border-b border-surface-200">
                        <span class="text-sm text-surface-500">
                            Resumen KPI para usuario:
                            <strong>{{ usuarioLabel }}</strong>
                        </span>
                    </div>
                </template>

                <!-- Etapa -->
                <Column field="etapa" header="Etapa de solicitud" class="min-w-52 font-semibold" />

                <!-- Tareas pendientes -->
                <Column field="pendientes" header="Tareas pendientes" class="min-w-32 text-right" />

                <!-- Tareas en plazo -->
                <Column field="enPlazo" header="Tareas en plazo" class="min-w-32 text-right" />

                <!-- Tareas fuera de plazo (vencidos) -->
                <Column field="vencidos" header="Tareas fuera de plazo" class="min-w-32 text-right" />

                <!-- Monto pend. en etapa (Bs.) -->
                <Column
                    field="montoPendiente"
                    header="Monto pend. en etapa (Bs.)"
                    class="min-w-38 text-right"
                    :exportFunction="(row) => utils.formatNumber(row.montoPendiente)"
                >
                    <template #body="{ data }"> Bs. {{ utils.formatNumber(data.montoPendiente) }} </template>
                </Column>

                <!-- % cumplimiento en plazo -->
                <Column
                    field="kpiPct"
                    header="% cumplimiento en plazo"
                    class="min-w-48 text-right"
                    :exportFunction="(row) => formatPct(row.kpiPct)"
                >
                    <template #body="{ data }">
                        {{ formatPct(data.kpiPct) }}
                    </template>
                </Column>

                <!-- Código solicitud con mayor atraso -->
                <Column field="maxVencidaRequestNumber" header="Cod. Solicitud con mayor atraso" class="min-w-40">
                    <template #body="{ data }">
                        {{ data.maxVencidaRequestNumber || 'Sin registros' }}
                    </template>
                </Column>

                <!-- Días de atraso máx. -->
                <Column field="maxVencidaDias" header="Días de atraso máx." class="min-w-24 text-right">
                    <template #body="{ data }">
                        {{ data.maxVencidaDias ?? '0' }}
                    </template>
                </Column>
            </DataTable>
        </div>
    </div>
</template>

<script setup>
import utils from '@/utils/utils';
import { ref, computed, onMounted, watch } from 'vue';

// PrimeVue
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import AutoComplete from 'primevue/autocomplete';
import Button from 'primevue/button';
import Toast from 'primevue/toast';
import { useToast } from 'primevue/usetoast';
import DatePicker from 'primevue/datepicker';

/* @ts-ignore */
import servicesUsuario from '@/modules/adm/services/UsuarioServices';
// Servicio KPI
import RendicionKpiService from '@/modules/gastos/services/RendicionKpiService';

/* ----------------- Tareas para cada grupo ----------------- */
const task_apro_proy = ['Revision y Aprobacion - Ant Reem'];
const task_apro_area = ['Revision y Aprobacion - Ant Corp'];
const task_apro_dir = ['Revision y aprobacion Direccion'];
const task_dessembolso = ['Revision de la Solicitud de Anticipo', 'Registro de Anticipo y Desembolso SAP', 'Desembolsar Anticipo'];
const task_rendicion = ['Registro de Gastos', 'Rendicion de Gastos'];
const task_conciliacion = ['Validar Rendicion de Gastos y Documentos'];
const task_liquidacion = ['Registro RG en Sistema contable SAP'];
const toast = useToast();

// Datos tabla
const kpiRows = ref([]);
const loading = ref(false);
const dtRef = ref(null);

// Usuarios para el autocomplete
const usuariosBase = ref([]);
const empleadoSeleccionado = ref(null);
const empleadoSugs = ref([]);

// Rango de fechas y presets
const dateRange = ref(null); // [Date, Date] o null
const activePreset = ref(null); // 'hoy' | 'semana' | 'mes' | 'ultimos30' | null

const usuarioLabel = computed(() => {
    const u = empleadoSeleccionado.value;
    if (!u) return 'Sin usuario seleccionado';
    return `${u.id} - ${u.name}`;
});

const formatPct = (val) => {
    if (val == null) return '0 %';
    const num = Number(val);
    if (Number.isNaN(num)) return '0 %';
    return `${num.toFixed(0)} %`;
};

const formatMonto = (val) => {
    const num = Number(val || 0);
    return num.toLocaleString('es-BO', {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2
    });
};

// Formato YYYY-MM-DD para enviar al backend
const toYMD = (d) => {
    if (!(d instanceof Date)) return null;
    if (Number.isNaN(d.getTime())) return null;
    const yyyy = d.getFullYear();
    const mm = String(d.getMonth() + 1).padStart(2, '0');
    const dd = String(d.getDate()).padStart(2, '0');
    return `${yyyy}-${mm}-${dd}`;
};

/* ----------------- Presets de fechas ----------------- */
const isPreset = (code) => activePreset.value === code;

const applyPreset = (code) => {
    activePreset.value = code;

    const today = new Date();
    let start = null;
    let end = today;

    if (code === 'hoy') {
        start = today;
    } else if (code === 'semana') {
        // Lunes de la semana actual
        const day = today.getDay(); // 0 dom, 1 lun, ...
        const diff = day === 0 ? 6 : day - 1; // días desde lunes
        start = new Date(today);
        start.setDate(today.getDate() - diff);
    } else if (code === 'mes') {
        start = new Date(today.getFullYear(), today.getMonth(), 1);
        end = today;
    } else if (code === 'ultimos30') {
        start = new Date(today);
        start.setDate(today.getDate() - 29);
    } else {
        start = null;
        end = null;
    }

    if (start && end) {
        dateRange.value = [start, end];
    } else {
        dateRange.value = null;
    }
};

// Si el usuario toca manualmente el DatePicker, anulamos el preset
watch(dateRange, () => {
    if (dateRange.value !== null) {
        activePreset.value = null;
    }
});

/* ----------------- Cargar usuarios desde backend ----------------- */
const cargarUsuarios = async () => {
    try {
        const lista = await servicesUsuario.getAll();

        usuariosBase.value = (lista || [])
            .map((u) => {
                const sap = String(u.sap_codigo_empleado || '').trim();
                if (!sap) return null;

                let nombre = String(u.nombre_completo || '').trim();

                if (!nombre && u.employee && u.employee.full_name) {
                    nombre = String(u.employee.full_name).trim();
                }

                if (!nombre) return null;

                return {
                    id: u.id,
                    name: nombre,
                    sap,
                    username: u.username,
                    raw: u
                };
            })
            .filter(Boolean);

        empleadoSugs.value = usuariosBase.value;

        if (!empleadoSeleccionado.value && usuariosBase.value.length) {
            empleadoSeleccionado.value = usuariosBase.value[0];
            await cargarKpi();
        }
    } catch (err) {
        toast.add({
            severity: 'error',
            summary: 'Error cargando usuarios',
            detail: err?.message || 'No se pudo obtener la lista de usuarios',
            life: 6000
        });
    }
};

/* ----------------- Autocomplete handlers ----------------- */
const onCompleteEmpleado = (event) => {
    const query = (event.query || '').toLowerCase();
    empleadoSugs.value = usuariosBase.value.filter((u) => {
        return (
            u.name.toLowerCase().includes(query) ||
            String(u.id).includes(query) ||
            (u.sap || '').toLowerCase().includes(query) ||
            (u.username || '').toLowerCase().includes(query)
        );
    });
};

const onDropdownEmpleado = () => {
    empleadoSugs.value = usuariosBase.value;
};

const onSelectEmpleado = () => {
    cargarKpi();
};

const aplicarFiltroEmpleado = () => {
    cargarKpi();
};

const resetEmpleado = async () => {
    if (usuariosBase.value.length) {
        empleadoSeleccionado.value = usuariosBase.value[0];
        dateRange.value = null;
        activePreset.value = null;
        await cargarKpi();
    } else {
        empleadoSeleccionado.value = null;
        dateRange.value = null;
        activePreset.value = null;
        kpiRows.value = [];
    }
};

const exportExcel = () => {
    if (!dtRef.value) return;

    const user = empleadoSeleccionado.value;
    const fecha = new Date().toISOString().slice(0, 10); // YYYY-MM-DD

    const filename = user
        ? `kpi_rendiciones_${user.id}_${fecha}`
        : `kpi_rendiciones_${fecha}`;

    dtRef.value.exportCSV({
        selectionOnly: false,
        filename
    });
};

/* ----------------- Construir parámetros de fecha ----------------- */
const buildFechaParams = () => {
    let desde = null;
    let hasta = null;
    let hoy = '';

    if (Array.isArray(dateRange.value) && (dateRange.value[0] || dateRange.value[1])) {
        const d1 = dateRange.value[0];
        const d2 = dateRange.value[1] || dateRange.value[0];

        let start = d1;
        let end = d2;

        if (start && end && start > end) {
            const tmp = start;
            start = end;
            end = tmp;
        }

        const dDesde = start ? toYMD(start) : null;
        const dHasta = end ? toYMD(end) : null;

        if (dDesde) desde = dDesde;
        if (dHasta) {
            hasta = dHasta;
            hoy = dHasta;
        }
    }

    if (!desde && !hasta) {
        hoy = '';
    }

    return { hoy, desde, hasta };
};

/* ----------------- Consumir KPI ----------------- */
const cargarKpi = async () => {
    const user = empleadoSeleccionado.value;

    if (!user) {
        toast.add({
            severity: 'warn',
            summary: 'Usuario no seleccionado',
            detail: 'Seleccione un usuario para calcular sus KPIs.',
            life: 4000
        });
        return;
    }

    loading.value = true;

    try {
        const { hoy, desde, hasta } = buildFechaParams();

        const baseParams = {
            hoy,
            usuarioId: user.id,
            desde,
            hasta
        };

        const [p1, p2, p3, d1, r1, c1, l1] = await Promise.allSettled([
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_apro_proy }),
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_apro_area }),
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_apro_dir }),
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_dessembolso }),
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_rendicion }),
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_conciliacion }),
            RendicionKpiService.getResumen({ ...baseParams, taskNames: task_liquidacion })
        ]);

        const mapResult = (result) => {
            if (result.status === 'fulfilled') {
                const resp = result.value;
                const payload = resp?.data?.data || resp?.data || resp;
                return { ok: true, data: payload };
            }
            return { ok: false, data: null, error: result.reason };
        };

        const r1Map = mapResult(p1);
        const r2Map = mapResult(p2);
        const r3Map = mapResult(p3);
        const r4Map = mapResult(d1);
        const r5Map = mapResult(r1);
        const r6Map = mapResult(c1);
        const r7Map = mapResult(l1);

        const usuarioStr = `${user.id} - ${user.name}`;

        kpiRows.value = [
            {
                id: 'apro_proy',
                etapa: 'Aprobacion proyecto',
                usuario: usuarioStr,
                ...(r1Map.data || {})
            },
            {
                id: 'apro_area',
                etapa: 'Aprobacion area',
                usuario: usuarioStr,
                ...(r2Map.data || {})
            },
            {
                id: 'apro_dir',
                etapa: 'Aprobacion direccion',
                usuario: usuarioStr,
                ...(r3Map.data || {})
            },
            {
                id: 'desembolso',
                etapa: 'Desembolso',
                usuario: usuarioStr,
                ...(r4Map.data || {})
            },
            {
                id: 'rendicion',
                etapa: 'Rendicion',
                usuario: usuarioStr,
                ...(r5Map.data || {})
            },
            {
                id: 'conciliacion',
                etapa: 'Conciliacion',
                usuario: usuarioStr,
                ...(r6Map.data || {})
            },
            {
                id: 'liquidacion',
                etapa: 'Liquidacion',
                usuario: usuarioStr,
                ...(r7Map.data || {})
            }
        ];

        const errores = [r1Map, r2Map, r3Map, r4Map, r5Map, r6Map, r7Map].filter((r) => !r.ok);
        if (errores.length > 0) {
            toast.add({
                severity: 'warn',
                summary: 'Alerta KPI',
                detail: 'Algunas etapas no pudieron calcularse correctamente',
                life: 5000
            });
        }
    } catch (err) {
        toast.add({
            severity: 'error',
            summary: 'Error al cargar KPI',
            detail: err?.message || 'Error inesperado',
            life: 6000
        });
    } finally {
        loading.value = false;
    }
};

onMounted(() => {
    cargarUsuarios();
});
</script>

<style>
.sticky-actions {
    min-width: 180px;
    justify-content: flex-end;
}

.sticky-filters {
    min-height: 72px;
    transition: all 0.15s ease-in-out;
}

/* DataTable compacta */
.compact-dt :deep(.p-datatable-thead > tr > th),
.compact-dt :deep(.p-datatable-tbody > tr > td) {
    padding-top: 0.5rem;
    padding-bottom: 0.5rem;
}
.compact-dt :deep(.p-datatable-tbody > tr:nth-child(odd)) {
    background-color: rgba(0, 0, 0, 0.02);
}
.p-datatable-header {
    padding: 0 !important;
}
</style>
