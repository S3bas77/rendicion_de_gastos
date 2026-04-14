<!-- src/modules/gastos/views/RendicionList.vue -->
<template>
    <div class="flex items-center">
        <div>
            <p class="text-2xl font-black text-surface-700 mb-2 mt-4">{{ tituloVista }}</p>
            <p class="hidden text-md text-surface-400">{{ tituloVista }}</p>
        </div>
    </div>
    <div class="mt-2 sm:mt-3 max-h-[125px] overflow-y-auto sm:max-h-none sm:overflow-visible">
        <KpiRendicionWidget
            v-if="tipoVista === 'informe-rendicion'"
            ref="kpiRendConcRef"
            :user-id="isAdminGroup ? null : user.id"
            :hoy="simFecha"
            :task-names="tasksPorVista"
            :limite-gasto="limiteGasto"
            :show-estado-rendiciones="true"
        />
        <KpiConciliacionWidget
            v-else
            ref="kpiRendConcRef"
            :user-id="isAdminGroup ? null : user.id"
            :hoy="simFecha"
            :task-names="tasksPorVista"
            :limite-gasto="limiteGasto"
            :show-estado-rendiciones="true"
        />
    </div>

    <div class="w-full bg-white !rounded-2xl !mt-4 shadow-sm border border-gray-100">
        <Tabs class="flex flex-col" v-model:value="activeTab" @update:value="onTabChange">
            <TabList value="0" class="flex bg-gray-100 overflow-x-auto text-sm sm:text-base">
                <Tab value="0" class="whitespace-nowrap px-3 sm:px-4"> Rendición de solicitudes de fondo </Tab>
                <Tab value="1" class="whitespace-nowrap px-3 sm:px-4" v-if="!isTesoreria"> Registro de Gastos </Tab>
                <Tab value="2" class="whitespace-nowrap px-3 sm:px-4"> Histórico </Tab>
            </TabList>

            <TabPanels>
                <!-- TAB 0 -->
                <TabPanel value="0">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <!-- Solicitante -->
                        <div class="flex items-center col-span-12 md:col-span-6">
                            <SelectButton
                                :allowEmpty="false"
                                v-model="tipoGastoSeleccionado"
                                :options="tipoSolicitudGasto"
                                optionLabel="name"
                                optionValue="code"
                                class="!shadow col-span-12 md:col-span-4"
                            />
                        </div>
                        <div class="flex items-center md:col-start-7 col-span-12 md:col-span-3">
                            <InputGroup :key="scopeKey">
                                <InputText placeholder="Buscar..." v-model="searchText" @input="onSearchInput" @keyup.enter="buscar" />
                                <InputGroupAddon>
                                    <Button icon="pi pi-search" severity="secondary" variant="text" @click="buscar" />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>
                        <div class="flex items-center col-span-12 md:col-span-3 justify-start md:justify-end gap-2">
                            <Button
                                v-if="!isTesoreria"
                                label="Registrar Gasto"
                                icon="pi pi-plus"
                                severity="primary"
                                class="!px-5 !py-2.5 !rounded-lg shadow [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                @click="newProcess()"
                            />
                        </div>
                    </div>

                    <TableGastoRendicion
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :tipoVista="tipoVista"
                        :taskNames="tasksPorVista"
                        :loading="loadingReembolsables"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                        @accion-ejecutada="onAccionEjecutada"
                    />

                    <TableGastoRendicion
                        v-else
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :tipoVista="tipoVista"
                        :taskNames="tasksPorVista"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                        @accion-ejecutada="onAccionEjecutada"
                    />
                </TabPanel>

                <!-- TAB 1 -->
                <TabPanel value="1">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="md:col-start-1 col-span-2 md:col-span-3"></div>
                        <div class="col-span-12 md:col-span-9 flex items-end justify-start md:justify-end gap-2">
                            <Button
                                v-if="!isTesoreria"
                                label="Registrar Gasto"
                                icon="pi pi-plus"
                                severity="primary"
                                class="col-span-12 md:col-span-2 !px-5 !py-2.5 !rounded-lg shadow [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                @click="newProcess()"
                            />
                        </div>
                    </div>
                    <div class="mt-5"></div>
                    <RendicionDetalleAccordions
                        ref="accordionsRef"
                        :is-tesoreria="isTesoreria"
                        :rendicion-cabecera-id="null"
                        :gcf-list="gcfListFiltered"
                        :gsf-list="gsfListFiltered"
                        :dep-list="depListFiltered"
                        :currency-code="''"
                        @refresh-orphans="handleRefreshOrphans"
                    />
                </TabPanel>

                <!-- TAB 2 (Histórico) -->
                <TabPanel value="2">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="col-span-12 md:col-span-6">
                            <SelectButton
                                :allowEmpty="false"
                                v-model="tipoGastoSeleccionado"
                                :options="tipoSolicitudGasto"
                                optionLabel="name"
                                optionValue="code"
                                class="!shadow col-span-12 md:col-span-4"
                            />
                        </div>

                        <div class="md:col-start-10 col-span-12 md:col-span-3">
                            <InputGroup :key="scopeKey">
                                <InputText
                                    placeholder="Buscar en histórico..."
                                    v-model="searchText"
                                    @input="onSearchInput"
                                    @keyup.enter="buscar"
                                />
                                <InputGroupAddon>
                                    <Button icon="pi pi-search" severity="secondary" variant="text" @click="buscar" />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>
                    </div>

                    <TableGastoRendicion
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsables"
                        :tipoVista="tipoVista"
                        :taskNames="tasksPorVista"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        :history="true"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                        @accion-ejecutada="onAccionEjecutada"
                    />

                    <TableGastoRendicion
                        v-else
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :tipoVista="tipoVista"
                        :taskNames="tasksPorVista"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        :history="true"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                        @accion-ejecutada="onAccionEjecutada"
                    />
                </TabPanel>
            </TabPanels>
        </Tabs>
    </div>
</template>

<style scoped></style>

<script setup lang="ts">
// @ts-ignore
import { useRoute, useRouter } from 'vue-router';
import { ref, computed, onMounted, watch, nextTick } from 'vue';

// @ts-ignore
import utils from '@/utils/utils';
import { useToast } from 'primevue/usetoast';

// @ts-ignore
import ExpenseRulesService from '@/modules/adm/services/ExpenseAssignmentRuleService';
import RendicionDetalleAccordions from '../components/RendicionDetalleAccordions.vue';
// @ts-ignore
import TableGastoRendicion from '../components/TableGastoRendicion.vue';
// @ts-ignore
import SolicitudServices from '@/modules/gastos/services/SolicitudServices';
// @ts-ignore
import { listDetallesByUserCreated } from '@/modules/gastos/services/RendicionServices';
// @ts-ignore
import Globals from '@/utils/globales';
// @ts-ignore
import { listDetallesByUserAndParent } from '@/modules/gastos/services/RendicionServices';
// @ts-ignore
import KpiRendicionWidget from '@/modules/gastos/components/KpiRendicionWidget.vue';
// @ts-ignore
import KpiConciliacionWidget from '@/modules/gastos/components/KpiConciliacionWidget.vue';
// @ts-ignore
import parametrosService from '@/modules/adm/services/ParametrosService';
// @ts-ignore
import Utils from '@/utils/utils';

import type { Ref } from 'vue';

interface FilterMetadata {
    value?: any;
    matchMode?: string;
}
type Filters = {
    global: FilterMetadata;
    [key: string]: FilterMetadata;
};
type FilterRef = Ref<Filters>;

const route = useRoute();
const router = useRouter();
const toast = useToast();

const rawUser = localStorage.getItem('app-user-info');
const user = rawUser ? JSON.parse(rawUser) : null;

const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
const tipoVista = computed(() => String(route.params.tipo ?? 'informe-rendicion'));
const isTesoreria = computed(() => tipoVista.value === 'conciliacion');

const listEstadosFlujo = ref([]);

const gcfList = ref<any[]>([]); // con-factura
const gsfList = ref<any[]>([]); // sin-factura
const depList = ref<any[]>([]); // deposito-transferencia

const listReembolsables = ref<any[]>([]);
const listNoReembolsables = ref<any[]>([]);

const loadingReembolsables = ref(false);
const loadingNoReembolsables = ref(false);

const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;
const tipoGastoSeleccionado = ref(tipoSolicitudGasto[0].code); // Reembolsable por defecto

const activeTab = ref<'0' | '1' | '2'>('0');
const ALLOWED_TABS = new Set(['0', '1', '2']);
const normalizeTab = (v: any) => {
    const s = String(v ?? '0');
    return (ALLOWED_TABS.has(s) ? s : '0') as '0' | '1' | '2';
};
const simFecha = ''; // ejemplo: '2025-11-12' para simular hoy

const tasksPorVista = computed<string[]>(() =>
    tipoVista.value === 'informe-rendicion'
        ? ['Registro de Gastos', 'Rendicion de Gastos']
        : ['Validar Rendicion de Gastos y Documentos']);

// Para histórico: eventos completados de esas mismas tareas
function buildEventsParamsHistorico(isHistorico: boolean) {
    if (!isHistorico) return {};

    const params: Record<string, any> = {
        // varios action_event => usamos __in con CSV
        events_action_event__in: ['completed', 'observed'].join(','),

        // tareas filtradas en eventos (ya tienes el computed con los nombres)
        events_task_name__in: tasksPorVista.value.join(',')
    };

    // Importante: NO ponemos usuario_asignado_id aquí,
    // porque ya va en `base` en cargarReembolsables / cargarNoReembolsables
    // y el backend lo mueve a eventos cuando detecta filtros de eventos.

    return params;
}

// ==============================
//      PAGINACIÓN & FILTROS
// ==============================
const paginationReembolsables = ref({ rows: 5, first: 0, totalRecords: 0, sortField: 'id', sortOrder: -1 as 1 | 0 | -1 });
const paginationNoReembolsables = ref({ rows: 5, first: 0, totalRecords: 0, sortField: 'id', sortOrder: -1 as 1 | 0 | -1 });

const makeFilters = () => ({ global: { value: '', matchMode: 'contains' } });
const filtersByScope: Record<string, FilterRef> = {
    '0:reemb': ref(makeFilters()),
    '0:noreemb': ref(makeFilters()),
    '1:reemb': ref(makeFilters()),
    '1:noreemb': ref(makeFilters()),
    '2:reemb': ref(makeFilters()),
    '2:noreemb': ref(makeFilters())
};

const isReembolsable = computed(() => tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code);

const filtersReembolsables = computed<Filters>({
    get: () => filtersByScope[`${activeTab.value}:reemb`]?.value ?? makeFilters(),
    set: (v) => {
        if (!filtersByScope[`${activeTab.value}:reemb`]) {
            filtersByScope[`${activeTab.value}:reemb`] = ref(makeFilters());
        }
        filtersByScope[`${activeTab.value}:reemb`].value = v;
    }
});
const filtersNoReembolsables = computed<Filters>({
    get: () => filtersByScope[`${activeTab.value}:noreemb`]?.value ?? makeFilters(),
    set: (v) => {
        if (!filtersByScope[`${activeTab.value}:noreemb`]) {
            filtersByScope[`${activeTab.value}:noreemb`] = ref(makeFilters());
        }
        filtersByScope[`${activeTab.value}:noreemb`].value = v;
    }
});

const limiteGasto = ref(0);

onMounted(async () => {
    // console.group('parametrosService.getByCode: limite_aprobacion_gasto_bs');
    try {
        const resp = await parametrosService.getByCode('limite_gasto_solicitante_cliente_bs');
        // console.log('Respuesta cruda:', resp);

        const bruto = resp?.valor ?? resp?.value ?? resp;
        // console.log('Extraído bruto:', bruto, 'typeof:', typeof bruto);

        const num = Number(bruto);
        // console.log('Parseado Number(bruto):', num, 'isFinite:', Number.isFinite(num));

        limiteGasto.value = Number.isFinite(num) ? num : 0;
        //  console.log('limiteGasto.value asignado:', limiteGasto.value);
    } catch (e) {
        console.error('Error obteniendo parámetro:', e);
        toast.add({ severity: 'error', summary: 'Parámetro', detail: 'No se pudo obtener el límite de gasto', life: 3000 });
    } finally {
        console.groupEnd();
    }
});

// Log cuando cambie por cualquier causa
watch(limiteGasto, (nuevo, anterior) => {
    //console.log('limiteGasto cambió:', { anterior, nuevo });
});

// v-model del input usando scope activo
const searchText = computed({
    get() {
        return (isReembolsable.value ? filtersReembolsables.value.global.value : filtersNoReembolsables.value.global.value) || '';
    },
    set(v: string) {
        if (isReembolsable.value) filtersReembolsables.value.global.value = v;
        else filtersNoReembolsables.value.global.value = v;
    }
});
const scopeKey = computed(() => `${activeTab.value}:${isReembolsable.value ? 'reemb' : 'noreemb'}`);

// Helpers comunes
function estadosActivos() {
    return [Globals.getEstadoNombre(0), Globals.getEstadoNombre(1), Globals.getEstadoNombre(5)];
}
function toBackendPaging(event?: any) {
    const rows = Number(event?.rows) || 10;
    const first = Number(event?.first) || 0;
    const page = Math.floor(first / rows) + 1;
    return { page, pageSize: rows, sortBy: event?.sortField || 'id', sortDesc: event?.sortOrder === -1 };
}
function buildFiltersQuery(filters?: any, extra: Record<string, any> = {}) {
    const base: Record<string, any> = { ...extra };
    const g = filters?.global?.value?.trim();
    if (g) base.q = g;
    return base;
}
function normalizeListPayload(payload: any) {
    const d = payload?.data?.data ?? payload?.data ?? [];
    const total = payload?.data?.totalRecords ?? payload?.totalRecords ?? 0;
    const page = payload?.data?.page ?? payload?.page ?? 1;
    const pageSize = payload?.data?.pageSize ?? payload?.pageSize ?? (Array.isArray(d) ? d.length : 0);
    return { data: d, totalRecords: total, page, pageSize };
}

// Debounce búsqueda
let searchDebounce: any;
function onSearchInput() {
    clearTimeout(searchDebounce);
    searchDebounce = setTimeout(() => buscar(), 350);
}
function buscar() {
    if (isReembolsable.value) {
        cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsables.value });
    } else {
        cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsables.value });
    }
}
async function reloadHuerfanos() {
    if (user?.username) {
        const detalles = await listDetallesByUserAndParent(user.username, tipoVista.value);
        const todos = Array.isArray(detalles) ? detalles : [];

        const huerfanos = todos.filter((d) => !d.rendicion_cabecera_id || d.rendicion_cabecera_id === 0);
        const { a, b, c } = splitByTipo(huerfanos);
        gcfList.value = a;
        gsfList.value = b;
        depList.value = c;
    }
}

// ==============================
//      CARGAS (REEMB/NO-REEMB)
// ==============================
const tituloVista = computed(() => (tipoVista.value === 'informe-rendicion' ? 'Informe de Rendiciones' : 'Informe de Conciliación'));

const cargarReembolsables = async (event: any) => {
    loadingReembolsables.value = true;

    paginationReembolsables.value = {
        rows: event?.rows ?? paginationReembolsables.value.rows,
        first: event?.first ?? paginationReembolsables.value.first,
        totalRecords: event?.totalRecords ?? paginationReembolsables.value.totalRecords,
        sortField: event?.sortField ?? paginationReembolsables.value.sortField,
        sortOrder: typeof event?.sortOrder === 'number' ? event.sortOrder : paginationReembolsables.value.sortOrder
    };
    filtersReembolsables.value = event?.filters ?? filtersReembolsables.value;

    try {
        const paging = toBackendPaging({ ...paginationReembolsables.value });
        const isHistorico = activeTab.value === '2';
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

        // base común (siempre con usuario)
        const base: Record<string, any> = {
            expense_type: Globals.tipoSolicitudGastoOptions[0].code,
            status: Globals.estadoOptions[0].code,
            include: ['ExpenseRequestEvents', 'client'],
            include_totals: true,
            ...(user?.id ? { usuario_asignado_id: user.id } : {})
        };

        // solo para activos (tab 0) aplicamos task actual y estados
        if (!isHistorico) {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                task_name__in: tasksPorVista.value.join(','),
                jbpm_instance_state: estadosActivos()
            });
        }

        const params = {
            ...paging,
            ...buildFiltersQuery(filtersReembolsables.value, base),
            ...buildEventsParamsHistorico(isHistorico),
            tz
        };

        const res = await SolicitudServices.getAllPaginated(params, { 'Content-Type': 'application/json' });
        const { data, totalRecords, page, pageSize } = normalizeListPayload(res);

        listReembolsables.value = data;
        paginationReembolsables.value.totalRecords = totalRecords;
        paginationReembolsables.value.rows = pageSize;
        paginationReembolsables.value.first = (page - 1) * pageSize;
    } catch (e) {
        console.error(e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes (Reemb.).', life: 3000 });
    } finally {
        loadingReembolsables.value = false;
    }
};

// === NO REEMBOLSABLES ===
const cargarNoReembolsables = async (event: any) => {
    loadingNoReembolsables.value = true;

    paginationNoReembolsables.value = {
        rows: event?.rows ?? paginationNoReembolsables.value.rows,
        first: event?.first ?? paginationNoReembolsables.value.first,
        totalRecords: event?.totalRecords ?? paginationNoReembolsables.value.totalRecords,
        sortField: event?.sortField ?? paginationNoReembolsables.value.sortField,
        sortOrder: typeof event?.sortOrder === 'number' ? event.sortOrder : paginationNoReembolsables.value.sortOrder
    };
    filtersNoReembolsables.value = event?.filters ?? filtersNoReembolsables.value;

    try {
        const paging = toBackendPaging({ ...paginationNoReembolsables.value });
        const isHistorico = activeTab.value === '2';
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

        // base común (siempre con usuario)
        const base: Record<string, any> = {
            expense_type: Globals.tipoSolicitudGastoOptions[1].code,
            status: Globals.estadoOptions[0].code,
            include: ['ExpenseRequestEvents', 'client'],
            ...(user?.id ? { usuario_asignado_id: user.id } : {})
        };

        // solo para activos (tab 0) aplicamos task actual y estados
        if (!isHistorico) {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                task_name__in: tasksPorVista.value.join(','),
                jbpm_instance_state: estadosActivos()
            });
        }

        const params = {
            ...paging,
            ...buildFiltersQuery(filtersNoReembolsables.value, base),
            ...buildEventsParamsHistorico(isHistorico),
            tz
        };

        const res = await SolicitudServices.getAllPaginated(params, { 'Content-Type': 'application/json' });
        const { data, totalRecords, page, pageSize } = normalizeListPayload(res);

        listNoReembolsables.value = data;
        paginationNoReembolsables.value.totalRecords = totalRecords;
        paginationNoReembolsables.value.rows = pageSize;
        paginationNoReembolsables.value.first = (page - 1) * pageSize;
    } catch (e) {
        console.error(e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes (No reemb.).', life: 3000 });
    } finally {
        loadingNoReembolsables.value = false;
    }
};

// ==============================
//      CLEAR FILTERS (scope)
// ==============================
function clearFiltersReembolsables() {
    filtersReembolsables.value = makeFilters();
    cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsables.value });
}
function clearFiltersNoReembolsables() {
    filtersNoReembolsables.value = makeFilters();
    cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsables.value });
}

// ==============================
//      NAV / NUEVO PROCESO
// ==============================
function newProcess() {
    const parentTipo = tipoVista.value; // "informe-rendicion" o "conciliacion"

    if (tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code) {
        router.push({
            name: 'rendicion-gasto-cliente',
            params: { tipo: 'gasto-cliente' },
            query: { parentTipo }
        });
    } else {
        router.push({
            name: 'rendicion-gasto-cliente',
            params: { tipo: 'gasto-interno' },
            query: { parentTipo }
        });
    }
}

const gcfListFiltered = computed(() => gcfList.value || []);
const gsfListFiltered = computed(() => gsfList.value || []);
const depListFiltered = computed(() => depList.value || []);

const kpiRendConcRef = ref<any | null>(null);

async function refreshKpiRendConc() {
    if (kpiRendConcRef.value && typeof kpiRendConcRef.value.reload === 'function') {
        await kpiRendConcRef.value.reload();
    }
}

async function onAccionEjecutada() {
    // refrescar la lista actual
    if (activeTab.value === '0' || activeTab.value === '2') {
        if (isReembolsable.value) {
            await cargarReembolsables({
                rows: paginationReembolsables.value.rows,
                first: paginationReembolsables.value.first,
                sortField: paginationReembolsables.value.sortField,
                sortOrder: paginationReembolsables.value.sortOrder,
                filters: filtersReembolsables.value
            });
        } else {
            await cargarNoReembolsables({
                rows: paginationNoReembolsables.value.rows,
                first: paginationNoReembolsables.value.first,
                sortField: paginationNoReembolsables.value.sortField,
                sortOrder: paginationNoReembolsables.value.sortOrder,
                filters: filtersNoReembolsables.value
            });
        }
    }

    // refrescar KPI
    await refreshKpiRendConc();
}

// ==============================
//      WATCHERS
// ==============================
watch(
    () => route.params.tab,
    (t) => (activeTab.value = normalizeTab(t))
);

watch(
    () => route.params.tipo,
    async () => {
        paginationReembolsables.value = { ...paginationReembolsables.value, first: 0 };
        paginationNoReembolsables.value = { ...paginationNoReembolsables.value, first: 0 };

        await nextTick();
        if (activeTab.value === '0' || activeTab.value === '2') {
            await cargarReembolsables({
                rows: paginationReembolsables.value.rows,
                first: 0,
                sortField: paginationReembolsables.value.sortField,
                sortOrder: paginationReembolsables.value.sortOrder,
                filters: filtersReembolsables.value
            });
            await cargarNoReembolsables({
                rows: paginationNoReembolsables.value.rows,
                first: 0,
                sortField: paginationNoReembolsables.value.sortField,
                sortOrder: paginationNoReembolsables.value.sortOrder,
                filters: filtersNoReembolsables.value
            });
        } else if (activeTab.value === '1') {
            await reloadHuerfanos();
        }
    }
);

watch(activeTab, async (newVal) => {
    await nextTick();

    if (newVal === '0' || newVal === '2') {
        await cargarReembolsables({
            rows: paginationReembolsables.value.rows,
            first: 0,
            sortField: paginationReembolsables.value.sortField,
            sortOrder: paginationReembolsables.value.sortOrder,
            filters: filtersReembolsables.value
        });
        await cargarNoReembolsables({
            rows: paginationNoReembolsables.value.rows,
            first: 0,
            sortField: paginationNoReembolsables.value.sortField,
            sortOrder: paginationNoReembolsables.value.sortOrder,
            filters: filtersNoReembolsables.value
        });
    }

    if (newVal === '1') {
        if (user?.username) {
            const detalles = await listDetallesByUserAndParent(user.username, tipoVista.value);
            const todos = Array.isArray(detalles) ? detalles : [];
            const huerfanos = todos.filter(isOrphan);
            const { a, b, c } = splitByTipo(huerfanos);
            gcfList.value = a;
            gsfList.value = b;
            depList.value = c;
        }
    }
});

async function loadOrphanDetalles() {
    if (user?.username) {
        const detalles = await listDetallesByUserAndParent(user.username, tipoVista.value);
        const todos = Array.isArray(detalles) ? detalles : [];
        const huerfanos = todos.filter(isOrphan);

        const { a, b, c } = splitByTipo(huerfanos);
        gcfList.value = a;
        gsfList.value = b;
        depList.value = c;
    }
}

watch(tipoGastoSeleccionado, async () => {
    if (isReembolsable.value) {
        await cargarReembolsables({
            rows: paginationReembolsables.value.rows,
            first: 0,
            sortField: paginationReembolsables.value.sortField,
            sortOrder: paginationReembolsables.value.sortOrder,
            filters: filtersReembolsables.value
        });
    } else {
        await cargarNoReembolsables({
            rows: paginationNoReembolsables.value.rows,
            first: 0,
            sortField: paginationNoReembolsables.value.sortField,
            sortOrder: paginationNoReembolsables.value.sortOrder,
            filters: filtersNoReembolsables.value
        });
    }
});

// Un “huérfano” = detalle de gasto sin asociación a solicitud/cabecera
function isOrphan(det: any) {
    const cabId = det?.rendicion_cabecera_id ?? det?.rendicion_cabezera_id ?? null;
    const solId = det?.solicitud_id ?? det?.request_id ?? null;
    const reqNum = det?.request_number ?? det?.RequestNumber ?? null;
    return !cabId && !solId && !reqNum;
}

async function cargaEstadosFlujo() {
    listEstadosFlujo.value = await ExpenseRulesService.getAll();
}

onMounted(async () => {
    await cargaEstadosFlujo();

    activeTab.value = normalizeTab(route.params.tab);

    if (user?.username) {
        const detalles = await listDetallesByUserAndParent(user.username, tipoVista.value);
        const todos = Array.isArray(detalles) ? detalles : [];

        const { a, b, c } = splitByTipo(todos);
        gcfList.value = a;
        gsfList.value = b;
        depList.value = c;
    }

    await cargarReembolsables({
        rows: paginationReembolsables.value.rows,
        first: paginationReembolsables.value.first,
        sortField: paginationReembolsables.value.sortField,
        sortOrder: paginationReembolsables.value.sortOrder,
        filters: filtersReembolsables.value
    });
    await cargarNoReembolsables({
        rows: paginationNoReembolsables.value.rows,
        first: paginationNoReembolsables.value.first,
        sortField: paginationNoReembolsables.value.sortField,
        sortOrder: paginationNoReembolsables.value.sortOrder,
        filters: filtersNoReembolsables.value
    });
});

// ==============================
//      UTILIDADES EXISTENTES
// ==============================
function onTabChange() {
    const current = normalizeTab(route.params.tab);
    if (activeTab.value !== current) {
        router.replace({
            name: 'rendicion',
            params: {
                tipo: tipoVista.value,
                tab: activeTab.value
            }
        });
    }
}
const norm = (s?: string) => (s || '').toString().trim().toLowerCase();
const splitByTipo = (rows: any[]) => {
    const a: any[] = [],
        b: any[] = [],
        c: any[] = [];
    for (const it of rows || []) {
        const t = norm(it?.respaldo_tipo ?? it?.RespaldoTipo);
        if (t === 'con-factura') a.push(it);
        else if (t === 'sin-factura') b.push(it);
        else if (t === 'deposito-transferencia') c.push(it);
    }
    return { a, b, c };
};

async function handleRefreshOrphans() {
    await reloadHuerfanos();
    await nextTick();
}
</script>
