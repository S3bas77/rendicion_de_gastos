<template>
    <div class="flex items-center">
        <div>
            <p class="text-2xl font-black text-surface-700 mb-2 mt-4">Aprobaciones</p>
            <p class="hidden text-md text-surface-400">Informe</p>
        </div>
    </div>

    <!-- KPI -->
    <div class="mt-2 sm:mt-3 max-h-[125px] overflow-y-auto sm:max-h-none sm:overflow-visible">
        <KpiAprobacionWidget ref="kpiRef" :user-id="isAdminGroup ? null : user.id" :is-admin="isAdminGroup" :task-names="TASKS_KPI" />
    </div>

    <div class="w-full bg-white !rounded-2xl !mt-4 shadow-sm border border-gray-100">
        <Tabs class="flex flex-col" v-model:value="activeTab" @update:value="onTabChange">
            <TabList value="0" class="flex bg-gray-100 overflow-x-auto text-sm sm:text-base">
                <Tab value="0" class="whitespace-nowrap px-3 sm:px-4"> Solicitud de gastos </Tab>
                <Tab value="1" class="whitespace-nowrap px-3 sm:px-4"> Histórico </Tab>
            </TabList>

            <TabPanels>
                <!-- TAB 0 (Activas) -->
                <TabPanel value="0">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="col-span-12 md:col-span-6 flex align-middle content-center">
                            <SelectButton
                                v-model="tipoGastoSeleccionado"
                                :options="tipoSolicitudGasto"
                                optionLabel="name"
                                optionValue="code"
                                :allowEmpty="false"
                                class="!shadow col-span-12 md:col-span-4"
                            />
                        </div>

                        <div class="md:col-start-10 col-span-12 md:col-span-3">
                            <!-- buscador reembolsables (ACTIVAS) -->
                            <InputGroup v-if="esReembolsable">
                                <InputText
                                    placeholder="Buscar..."
                                    v-model="filtersReembolsablesAct.global.value"
                                    @input="onGlobalInputReembAct"
                                    @keyup.enter="buscarReembolsablesAct"
                                />
                                <InputGroupAddon>
                                    <Button
                                        icon="pi pi-search"
                                        severity="secondary"
                                        variant="text"
                                        @click="
                                            cargarReembolsables({
                                                ...paginationReembolsables,
                                                first: 0,
                                                filters: filtersReembolsablesAct
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>

                            <!-- buscador no reembolsables (ACTIVAS) -->
                            <InputGroup v-else>
                                <InputText
                                    placeholder="Buscar..."
                                    v-model="filtersNoReembolsablesAct.global.value"
                                    @input="onGlobalInputNoReembAct"
                                    @keyup.enter="buscarNoReembolsablesAct"
                                />
                                <InputGroupAddon>
                                    <Button
                                        icon="pi pi-search"
                                        severity="secondary"
                                        variant="text"
                                        @click="
                                            cargarNoReembolsables({
                                                ...paginationNoReembolsables,
                                                first: 0,
                                                filters: filtersNoReembolsablesAct
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>

                        <div class="col-span-2 md:col-span-5 flex items-center justify-start md:justify-end gap-2">
                            <Button
                                label="Nueva Solicitud"
                                icon="pi pi-plus"
                                severity="primary"
                                class="!hidden col-span-12 md:col-span-2 !px-5 !py-2.5 !rounded-lg shadow [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                @click="newProcess()"
                            />
                        </div>
                    </div>

                    <TableGastoAprobacion
                        v-if="esReembolsable"
                        :key="'reemb-act-' + activeTab"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsable"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsablesAct"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        :history="false"
                        @lazy-load="(ev) => cargarReembolsables({ ...ev, filters: filtersReembolsablesAct })"
                        @clear-filters="clearFiltersReembAct"
                        @accion-ejecutada="onAccionEjecutada"
                    />

                    <TableGastoAprobacion
                        v-else
                        :key="'noreemb-act-' + activeTab"
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsablesAct"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        :history="false"
                        @lazy-load="(ev) => cargarNoReembolsables({ ...ev, filters: filtersNoReembolsablesAct })"
                        @clear-filters="clearFiltersNoReembAct"
                        @accion-ejecutada="onAccionEjecutada"
                    />
                </TabPanel>

                <!-- TAB 1 (Histórico) -->
                <TabPanel value="1">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="col-span-12 md:col-span-6 flex align-middle content-center">
                            <SelectButton
                                v-model="tipoGastoSeleccionado"
                                :options="tipoSolicitudGasto"
                                optionLabel="name"
                                optionValue="code"
                                :allowEmpty="false"
                                class="!shadow col-span-12 md:col-span-4"
                            />
                        </div>

                        <div class="md:col-start-10 col-span-12 md:col-span-3">
                            <!-- buscador reembolsables (HISTÓRICO) -->
                            <InputGroup v-if="esReembolsable">
                                <InputText
                                    placeholder="Buscar en histórico..."
                                    v-model="filtersReembolsablesHist.global.value"
                                    @input="onGlobalInputReembHist"
                                    @keyup.enter="buscarReembolsablesHist"
                                />
                                <InputGroupAddon>
                                    <Button
                                        icon="pi pi-search"
                                        severity="secondary"
                                        variant="text"
                                        @click="
                                            cargarReembolsables({
                                                ...paginationReembolsables,
                                                first: 0,
                                                filters: filtersReembolsablesHist
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>

                            <!-- buscador no reembolsables (HISTÓRICO) -->
                            <InputGroup v-else>
                                <InputText
                                    placeholder="Buscar en histórico..."
                                    v-model="filtersNoReembolsablesHist.global.value"
                                    @input="onGlobalInputNoReembHist"
                                    @keyup.enter="buscarNoReembolsablesHist"
                                />
                                <InputGroupAddon>
                                    <Button
                                        icon="pi pi-search"
                                        severity="secondary"
                                        variant="text"
                                        @click="
                                            cargarNoReembolsables({
                                                ...paginationNoReembolsables,
                                                first: 0,
                                                filters: filtersNoReembolsablesHist
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>
                    </div>

                    <TableGastoAprobacion
                        v-if="esReembolsable"
                        :key="'reemb-hist-' + activeTab"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsable"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsablesHist"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        :history="true"
                        @lazy-load="(ev) => cargarReembolsables({ ...ev, filters: filtersReembolsablesHist })"
                        @clear-filters="clearFiltersReembHist"
                        @accion-ejecutada="onAccionEjecutada"
                    />

                    <TableGastoAprobacion
                        v-else
                        :key="'noreemb-hist-' + activeTab"
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsablesHist"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        :history="true"
                        @lazy-load="(ev) => cargarNoReembolsables({ ...ev, filters: filtersNoReembolsablesHist })"
                        @clear-filters="clearFiltersNoReembHist"
                        @accion-ejecutada="onAccionEjecutada"
                    />
                </TabPanel>
            </TabPanels>
        </Tabs>
    </div>
</template>

<script setup>
import { ref, onMounted, watch, nextTick, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import Globals from '@/utils/globales';
import { useToast } from 'primevue/usetoast';

import ExpenseRulesService from '@/modules/adm/services/ExpenseAssignmentRuleService';
import TableGastoAprobacion from '../components/TableGastoAprobacion.vue';
import KpiAprobacionWidget from '../components/KpiAprobacionWidget.vue';
import SolicitudServices from '../services/SolicitudServices';
import Utils from '@/utils/utils';
const router = useRouter();
const route = useRoute();
const toast = useToast();
const user = JSON.parse(localStorage.getItem('app-user-info'));
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);

// KPI
const TASKS_KPI = [
    'Revision y aprobacion Direccion',
    'Revision y Aprobacion - Ant Corp',
    'Revision y Aprobacion - Ant Reem',
    'Solicitud Observada'
];
const kpiRef = ref(null);

async function refreshKpi() {
    if (kpiRef.value?.reload) {
        await kpiRef.value.reload();
    }
}

async function onAccionEjecutada() {
    await refreshKpi();
}

// === Estado UI
const listEstadosFlujo = ref([]);
const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;
const tipoGastoSeleccionado = ref(tipoSolicitudGasto[0].code);
const esReembolsable = computed(() => tipoGastoSeleccionado.value === tipoSolicitudGasto[0].code);
const activeTab = ref('0'); // '0' | '1'

// === Listas
const listReembolsables = ref([]);
const listNoReembolsables = ref([]);

const loadingReembolsable = ref(false);
const loadingNoReembolsables = ref(false);

// === Paginación
const paginationReembolsables = ref({ rows: 5, first: 0, totalRecords: 0, sortField: null, sortOrder: -1 });
const paginationNoReembolsables = ref({ rows: 5, first: 0, totalRecords: 0, sortField: null, sortOrder: -1 });

// Filtros independientes
const filtersReembolsablesAct = ref({ global: { value: '', matchMode: 'contains' } });
const filtersNoReembolsablesAct = ref({ global: { value: '', matchMode: 'contains' } });
const filtersReembolsablesHist = ref({ global: { value: '', matchMode: 'contains' } });
const filtersNoReembolsablesHist = ref({ global: { value: '', matchMode: 'contains' } });

// ==== Helpers generales
function toBackendPaging(event) {
    const page = Math.floor((event.first ?? 0) / (event.rows ?? 10)) + 1;
    const page_size = event.rows ?? 10;
    const sortBy = event.sortField || 'id';
    const effOrder = typeof event.sortOrder === 'number' ? event.sortOrder : -1; // default DESC
    const sortDesc = effOrder === -1;
    return { page, page_size, sortBy, sortDesc };
}

function estadosPorTab(tab) {
    // Histórico: NO enviamos estados → null
    return tab === '1' ? null : [Globals.getEstadoNombre(0), Globals.getEstadoNombre(1), Globals.getEstadoNombre(5)];
}

function buildFiltersQuery(filters, extra = {}) {
    const q = { ...extra };
    const g = filters?.global?.value?.trim?.();
    if (g) q.q = g;
    return q;
}

// Debounce buscadores
let qTimerReembAct, qTimerReembHist, qTimerNoReembAct, qTimerNoReembHist;
function onGlobalInputReembAct() {
    clearTimeout(qTimerReembAct);
    qTimerReembAct = setTimeout(buscarReembolsablesAct, 300);
}
function onGlobalInputReembHist() {
    clearTimeout(qTimerReembHist);
    qTimerReembHist = setTimeout(buscarReembolsablesHist, 300);
}
function onGlobalInputNoReembAct() {
    clearTimeout(qTimerNoReembAct);
    qTimerNoReembAct = setTimeout(buscarNoReembolsablesAct, 300);
}
function onGlobalInputNoReembHist() {
    clearTimeout(qTimerNoReembHist);
    qTimerNoReembHist = setTimeout(buscarNoReembolsablesHist, 300);
}

// Acciones buscador
function buscarReembolsablesAct() {
    cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsablesAct.value });
}
function buscarReembolsablesHist() {
    cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsablesHist.value });
}
function buscarNoReembolsablesAct() {
    cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsablesAct.value });
}
function buscarNoReembolsablesHist() {
    cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsablesHist.value });
}

// ====== HISTÓRICO: tasks permitidas (se envían como CSV al backend)
const TASKS_HISTORICO = [
    'Revision y Aprobacion - Ant Corp',
    'Revision y aprobacion Direccion',
    'Revision y Aprobacion - Ant Reem',
    'Solicita Excepcion fecha tope presentacion RG al Cliente',
    'Revisa Solicitud de Excepcion de Fecha tope de presentacion RG'
];

function buildEventsParams(isHistorico) {
    if (!isHistorico) return {};
    const params = {
        events_action_event__in: ['completed', 'observed'].join(','),
        events_task_name__in: TASKS_HISTORICO.join(',')
    };
    if (user?.id) {
        params.usuario_asignado_id = user.id;
    }
    return params;
}

// === LOADERS
async function cargarReembolsables(event = {}) {
    loadingReembolsable.value = true;

    // Actualiza estado de paginación
    paginationReembolsables.value = {
        rows: event?.rows ?? paginationReembolsables.value.rows,
        first: event?.first ?? paginationReembolsables.value.first,
        sortField: event?.sortField ?? paginationReembolsables.value.sortField,
        sortOrder: event?.sortOrder ?? paginationReembolsables.value.sortOrder
    };

    // filtro correcto según pestaña
    const filtersRef = event?.filters
        ? event.filters
        : activeTab.value === '1'
          ? filtersReembolsablesHist.value
          : filtersReembolsablesAct.value;

    try {
        const paging = toBackendPaging(paginationReembolsables.value);
        const estados = estadosPorTab(activeTab.value);
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

        // base común para ambas pestañas
        const base = {
            expense_type: Globals.tipoSolicitudGastoOptions[0].code, // Reembolsable
            status: Globals.estadoOptions[0].code,
            include: ['ExpenseRequestEvents', 'client'],
            ...(user?.id ? { usuario_asignado_id: user.id } : {})
        };

        // solo para pestaña ACTIVA
        if (activeTab.value === '0') {
            base.jbpm_process_id__gt = 0;
            base.task_name__in = TASKS_HISTORICO.join(',');
        }

        const params = {
            ...paging,
            ...buildFiltersQuery(filtersRef, base),
            ...(estados ? { jbpm_instance_state: estados } : {}),
            ...buildEventsParams(activeTab.value === '1'),
            tz
        };

        const payload = await SolicitudServices.getAllPaginated(params);
        const rows = payload?.data?.data ?? payload?.data ?? [];
        const total = payload?.data?.totalRecords ?? payload?.totalRecords ?? 0;

        listReembolsables.value = rows;
        paginationReembolsables.value.totalRecords = total;
    } catch (error) {
        console.error('Error al cargar reembolsables:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes', life: 3000 });
    } finally {
        loadingReembolsable.value = false;
    }
}

async function cargarNoReembolsables(event = {}) {
    loadingNoReembolsables.value = true;

    paginationNoReembolsables.value = {
        rows: event?.rows ?? paginationNoReembolsables.value.rows,
        first: event?.first ?? paginationNoReembolsables.value.first,
        sortField: event?.sortField ?? paginationNoReembolsables.value.sortField,
        sortOrder: event?.sortOrder ?? paginationNoReembolsables.value.sortOrder
    };

    const filtersRef = event?.filters
        ? event.filters
        : activeTab.value === '1'
          ? filtersNoReembolsablesHist.value
          : filtersNoReembolsablesAct.value;

    try {
        const paging = toBackendPaging(paginationNoReembolsables.value);
        const estados = estadosPorTab(activeTab.value);
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';

        // base común para ambas pestañas
        const base = {
            expense_type: Globals.tipoSolicitudGastoOptions[1].code, // No reembolsable
            status: Globals.estadoOptions[0].code,
            include: ['ExpenseRequestEvents', 'client'],
            ...(user?.id ? { usuario_asignado_id: user.id } : {})
        };

        // solo para pestaña ACTIVA
        if (activeTab.value === '0') {
            base.jbpm_process_id__gt = 0;
            base.task_name__in = TASKS_HISTORICO.join(',');
        }

        const params = {
            ...paging,
            ...buildFiltersQuery(filtersRef, base),
            ...(estados ? { jbpm_instance_state: estados } : {}),
            ...buildEventsParams(activeTab.value === '1'),
            tz
        };

        const payload = await SolicitudServices.getAllPaginated(params);
        const rows = payload?.data?.data ?? payload?.data ?? [];
        const total = payload?.data?.totalRecords ?? payload?.totalRecords ?? 0;

        listNoReembolsables.value = rows;
        paginationNoReembolsables.value.totalRecords = total;
    } catch (error) {
        console.error('Error al cargar no reembolsables:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes', life: 3000 });
    } finally {
        loadingNoReembolsables.value = false;
    }
}

/* ====== WATCHERS ====== */
watch(activeTab, async () => {
    // reset a primera página en ambos
    paginationReembolsables.value.first = 0;
    paginationNoReembolsables.value.first = 0;
    await nextTick();

    if (esReembolsable.value) {
        await cargarReembolsables({
            ...paginationReembolsables.value,
            first: 0,
            filters: activeTab.value === '1' ? filtersReembolsablesHist.value : filtersReembolsablesAct.value
        });
    } else {
        await cargarNoReembolsables({
            ...paginationNoReembolsables.value,
            first: 0,
            filters: activeTab.value === '1' ? filtersNoReembolsablesHist.value : filtersNoReembolsablesAct.value
        });
    }
});

watch(tipoGastoSeleccionado, async () => {
    if (esReembolsable.value) {
        await cargarReembolsables({
            ...paginationReembolsables.value,
            first: 0,
            filters: activeTab.value === '1' ? filtersReembolsablesHist.value : filtersReembolsablesAct.value
        });
    } else {
        await cargarNoReembolsables({
            ...paginationNoReembolsables.value,
            first: 0,
            filters: activeTab.value === '1' ? filtersNoReembolsablesHist.value : filtersNoReembolsablesAct.value
        });
    }
});

async function cargaEstadosFlujo() {
    listEstadosFlujo.value = await ExpenseRulesService.getAll();
}

/* ====== INIT ====== */
onMounted(async () => {
    const qtab = String(route.query.tab ?? '0');
    activeTab.value = qtab === '1' ? '1' : '0';

    await cargaEstadosFlujo();
    if (esReembolsable.value) {
        await cargarReembolsables({
            ...paginationReembolsables.value,
            first: 0,
            filters: activeTab.value === '1' ? filtersReembolsablesHist.value : filtersReembolsablesAct.value
        });
    } else {
        await cargarNoReembolsables({
            ...paginationNoReembolsables.value,
            first: 0,
            filters: activeTab.value === '1' ? filtersNoReembolsablesHist.value : filtersNoReembolsablesAct.value
        });
    }
});

/* ====== Misc ====== */
function newProcess() {
    router.push({ name: 'ProcessForm' });
}
function onTabChange() {}
watch(activeTab, (v) => {
    router.replace({ query: { ...route.query, tab: String(v) } }).catch(() => {});
});
function clearFiltersReembAct() {
    filtersReembolsablesAct.value = { global: { value: '', matchMode: 'contains' } };
    buscarReembolsablesAct();
}
function clearFiltersReembHist() {
    filtersReembolsablesHist.value = { global: { value: '', matchMode: 'contains' } };
    buscarReembolsablesHist();
}
function clearFiltersNoReembAct() {
    filtersNoReembolsablesAct.value = { global: { value: '', matchMode: 'contains' } };
    buscarNoReembolsablesAct();
}
function clearFiltersNoReembHist() {
    filtersNoReembolsablesHist.value = { global: { value: '', matchMode: 'contains' } };
    buscarNoReembolsablesHist();
}
</script>

<style scoped></style>
