<!-- src/modules/gastos/views/GastoDesembolsoList.vue -->
<template>
    <div class="flex items-center">
        <div>
            <p class="text-2xl font-black text-surface-700 mb-2 mt-4">Desembolso</p>
            <p class="hidden text-md text-surface-400">Informe</p>
        </div>
    </div>

    <!-- KPI -->
    <div class="mt-2 sm:mt-3 max-h-[125px] overflow-y-auto sm:max-h-none sm:overflow-visible">
        <KpiAprobacionWidget ref="kpiRef" :user-id="isAdminGroup ? null : user.id" :is-admin="isAdminGroup" :task-names="TASKS_KPI" />
    </div>

    <div class="w-full bg-white !rounded-2xl !mt-4 shadow-sm border border-gray-100">
        <Tabs class="flex flex-col" v-model:value="selectedTabPrincipal">
            <TabList value="0" class="flex bg-gray-100 overflow-x-auto text-sm sm:text-base">
                <Tab value="0" class="whitespace-nowrap px-3 sm:px-4"> Solicitud de gastos </Tab>
                <Tab value="1" class="whitespace-nowrap px-3 sm:px-4"> Pagos </Tab>
                <Tab value="2" class="whitespace-nowrap px-3 sm:px-4"> Histórico </Tab>
            </TabList>

            <TabPanels>
                <!-- TAB 0: Activos -->
                <TabPanel value="0">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="col-span-12 md:col-span-6">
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
                            <InputGroup>
                                <InputText
                                    :key="scopeKey"
                                    placeholder="Buscar..."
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

                    <!-- Reembolsables -->
                    <TableDesembolsos
                        v-if="isReembolsable"
                        :tableId="'reembolsables'"
                        :tipoGastoSeleccionado="tipoGastoSeleccionado"
                        :processList="listReembolsables"
                        :loading="loadingReembolsables"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        :history="false"
                        :accounts="bankAccountUnitsList"
                        @change-account="onChangeAccount"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                        @accion-ejecutada="onAccionEjecutada"
                    />

                    <!-- No reembolsables -->
                    <TableDesembolsos
                        v-else
                        :tableId="'noReembolsables'"
                        :tipoGastoSeleccionado="tipoGastoSeleccionado"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        :history="false"
                        :accounts="bankAccountUnitsList"
                        @change-account="onChangeAccount"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                        @accion-ejecutada="onAccionEjecutada"
                    />
                </TabPanel>

                <!-- TAB 1: Subflujo / Pagos -->
                <TabPanel value="1">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="col-span-12 md:col-span-12">
                            <SelectButton
                                v-model="tipoGastoSeleccionado"
                                :options="tipoSolicitudGasto"
                                optionLabel="name"
                                optionValue="code"
                                :allowEmpty="false"
                                class="!shadow col-span-12 md:col-span-4"
                            />
                        </div>
                    </div>

                    <div class="mt-4">
                        <TabView @tab-change="onTabChange" class="w-full">
                            <TabPanel v-for="estado in estadoSubFLujoList" :key="estado.id" :header="estado.name" class="p-4">
                                <Toolbar class="!p-0 !border-none justify-items-start">
                                    <template #end>
                                        <div class="flex flex-col md:flex-row items-stretch md:items-center gap-2 w-full md:w-auto">
                                            <!-- 🔎 Buscador de Pagos (independiente) -->
                                            <div class="w-full md:w-80">
                                                <InputGroup>
                                                    <InputText
                                                        placeholder="Buscar pagos..."
                                                        :modelValue="qByEstado[estado.id] || ''"
                                                        @update:modelValue="
                                                            (val) => {
                                                                setQPago(estado.id, val);
                                                                onGlobalInputPagos(estado.id);
                                                            }
                                                        "
                                                        @keyup.enter="buscarPagos(estado.id)"
                                                    />
                                                    <InputGroupAddon>
                                                        <Button
                                                            icon="pi pi-search"
                                                            severity="secondary"
                                                            variant="text"
                                                            @click="buscarPagos(estado.id)"
                                                        />
                                                    </InputGroupAddon>
                                                </InputGroup>
                                            </div>

                                            <!-- Acciones -->
                                            <div class="flex gap-2">
                                                <Button
                                                    label=""
                                                    variant="outlined"
                                                    :disabled="selectedItems.length === 0"
                                                    @click="exportData"
                                                    title="Exportar a Excel"
                                                    icon="pi pi-file-excel"
                                                    severity="success"
                                                    class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200)"
                                                />

                                                <Button
                                                    v-if="estado.previous_state"
                                                    :disabled="selectedItems.length === 0 || processing"
                                                    :label="estado.previous_state_obj.name"
                                                    icon="pi pi-arrow-left"
                                                    severity="secondary"
                                                    class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                                    @click="confirmAction(estado.previous_state_obj, estado.previous_transition_type)"
                                                />
                                                <Button
                                                    v-if="estado.next_state"
                                                    :disabled="selectedItems.length === 0 || processing"
                                                    :loading="processing"
                                                    :label="estado.next_state_obj.name"
                                                    icon="pi pi-arrow-right"
                                                    iconPos="right"
                                                    severity="primary"
                                                    class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                                    @click="confirmAction(estado.next_state_obj, estado.next_transition_type)"
                                                />
                                            </div>
                                        </div>
                                    </template>
                                </Toolbar>

                                <TableDesembolsosSubflujo
                                    :estado="estado"
                                    :tipoGastoSeleccionado="tipoGastoSeleccionado"
                                    :tableId="'desembolsoReembolsables'"
                                    :processList="desembolsosList"
                                    :loading="loadingSubflujo"
                                    :rows="getPagoState(estado.id).rows"
                                    :first="getPagoState(estado.id).first"
                                    :totalRecords="getPagoState(estado.id).totalRecords"
                                    :filters="getPagoState(estado.id).filters"
                                    :sortField="getPagoState(estado.id).sortField"
                                    :sortOrder="getPagoState(estado.id).sortOrder"
                                    :accounts="bankAccountUnitsList"
                                    @change-account="onChangeAccount"
                                    @lazy-load="(e) => cargarDesembolsos(e, estado.id)"
                                    @clear-filters="
                                        () => {
                                            getPagoState(estado.id).filters = { global: { value: '', matchMode: 'contains' } };
                                            qByEstado[estado.id] = '';
                                            cargarDesembolsos({ ...getPagoState(estado.id), first: 0 }, estado.id);
                                        }
                                    "
                                    @update:selection="handleSelectionChange"
                                />
                            </TabPanel>
                        </TabView>
                    </div>
                </TabPanel>

                <!-- TAB 2: Histórico -->
                <TabPanel value="2">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <div class="col-span-12 md:col-span-6">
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
                            <InputGroup>
                                <InputText
                                    :key="scopeKey"
                                    placeholder="Buscar..."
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

                    <!-- Reembolsables histórico -->
                    <TableDesembolsos
                        v-if="isReembolsable"
                        :tableId="'reembolsables'"
                        :tipoGastoSeleccionado="tipoGastoSeleccionado"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsables"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        :history="true"
                        :accounts="bankAccountUnitsList"
                        @change-account="onChangeAccount"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                    />

                    <!-- No reembolsables histórico -->
                    <TableDesembolsos
                        v-else
                        :tableId="'noReembolsables'"
                        :tipoGastoSeleccionado="tipoGastoSeleccionado"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        :history="true"
                        :accounts="bankAccountUnitsList"
                        @change-account="onChangeAccount"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                    />
                </TabPanel>
            </TabPanels>
        </Tabs>

        <!-- Diálogo confirmación (subflujo) -->
        <Dialog v-model:visible="isDialogVisible" header="Confirmar Acción" modal :closable="false">
            <p>¿Estás seguro de que deseas procesar los elementos seleccionados?</p>
            <div class="flex justify-end">
                <Button label="Cancelar" icon="pi pi-times" @click="isDialogVisible = false" class="p-button-text" />
                <Button label="Confirmar" icon="pi pi-check" @click="processSelected" autoFocus />
            </div>
        </Dialog>
    </div>
</template>

<script setup>
const processing = ref(false);

import { ref, onMounted, watch, nextTick, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';

import Globals from '@/utils/globales';
import TableDesembolsos from '../components/TableDesembolsos.vue';
import TableDesembolsosSubflujo from '../components/TableDesembolsosSubflujo.vue';

import ExpenseRulesService from '@/modules/adm/services/ExpenseAssignmentRuleService';
import BankAccountsServices from '../../sap/services/BankAccountService.js';
import EstadoSubflujoServices from '../services/EstadoSubflujoServices.js';
import DisbursementServices from '../services/DisbursementServices.js';
import SolicitudServices from '../services/SolicitudServices';
import ExcelServices from '../services/Excel.js';

import SapServices from '../services/SapServices.js';
import { updateStatusRequest } from '@/modules/gastos/services/ProcesosService';
import KpiAprobacionWidget from '../components/KpiAprobacionWidget.vue';
import Utils from '@/utils/utils';

const user = JSON.parse(localStorage.getItem('app-user-info'));
const route = useRoute();
const toast = useToast();
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
/* ======= estado ======= */

const listEstadosFlujo = ref([]);
const listReembolsables = ref([]);
const listNoReembolsables = ref([]);
const desembolsosList = ref([]);

const bankAccountUnitsList = ref([]);
const estadoSubFLujoList = ref([]);

const loadingReembolsables = ref(false);
const loadingNoReembolsables = ref(false);

const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;
const tipoGastoSeleccionado = ref(tipoSolicitudGasto[0].code); // Reembolsable por defecto
const isReembolsable = computed(() => tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code);

const selectedTabPrincipal = ref(route.query.tab?.toString() || '0');
const selectTabDisbursement = ref(1);

const isDialogVisible = ref(false);
const selectedItems = ref([]);
const selectedState = ref(null);
const operacionState = ref(null);

/* ======= paginación & filtros ======= */
const paginationReembolsables = ref({ rows: 5, first: 0, totalRecords: 0, sortField: 'id', sortOrder: -1 });
const paginationNoReembolsables = ref({ rows: 5, first: 0, totalRecords: 0, sortField: 'id', sortOrder: -1 });
const paginationDesembolsos = ref({ rows: 5, first: 0, totalRecords: 0, sortField: 'id', sortOrder: -1 });

// KPI
const TASKS_KPI = ['Revision de la Solicitud de Anticipo', 'Registro de Anticipo y Desembolso SAP', 'Desembolsar Anticipo','Solicitud Observada'];
const kpiRef = ref(null);

async function refreshKpi() {
    if (kpiRef.value?.reload) {
        await kpiRef.value.reload();
    }
}

/**  Buscadores independientes por (tab principal, tipo) */
const makeFilters = () => ({ global: { value: '', matchMode: 'contains' } });
const filtersByScope = {
    '0:reemb': ref(makeFilters()),
    '0:noreemb': ref(makeFilters()),
    '1:reemb': ref(makeFilters()),
    '1:noreemb': ref(makeFilters()),
    '2:reemb': ref(makeFilters()),
    '2:noreemb': ref(makeFilters())
};
const filtersReembolsables = computed({
    get: () => filtersByScope[`${selectedTabPrincipal.value}:reemb`]?.value ?? makeFilters(),
    set: (v) => (filtersByScope[`${selectedTabPrincipal.value}:reemb`].value = v)
});
const filtersNoReembolsables = computed({
    get: () => filtersByScope[`${selectedTabPrincipal.value}:noreemb`]?.value ?? makeFilters(),
    set: (v) => (filtersByScope[`${selectedTabPrincipal.value}:noreemb`].value = v)
});
/** v-model seguro para el input de búsqueda (usa el scope activo) */
const searchText = computed({
    get() {
        return (isReembolsable.value ? filtersReembolsables.value.global.value : filtersNoReembolsables.value.global.value) || '';
    },
    set(v) {
        if (isReembolsable.value) filtersReembolsables.value.global.value = v;
        else filtersNoReembolsables.value.global.value = v;
    }
});

const filtersDesembolsos = ref({ global: { value: '', matchMode: 'contains' } });

/* ======= helpers generales ======= */
function estadosActivos() {
    return [Globals.getEstadoNombre(0), Globals.getEstadoNombre(1), Globals.getEstadoNombre(2), Globals.getEstadoNombre(5)];
}
// No definimos estadosHistorico(): en histórico no se envía ningún estado

function toBackendPaging(event) {
    const rows = Number(event?.rows) || 10;
    const first = Number(event?.first) || 0;
    const page = Math.floor(first / rows) + 1;
    return { page, pageSize: rows, sortBy: event?.sortField || 'id', sortDesc: event?.sortOrder === -1 };
}
function buildFiltersQuery(filters, extra = {}) {
    const base = { ...extra };
    const g = filters?.global?.value?.trim();
    if (g) base['q'] = g; // Solicitudes sí soporta búsqueda global
    return base;
}

const scopeKey = computed(() => `${selectedTabPrincipal.value}:${isReembolsable.value ? 'reemb' : 'noreemb'}`);

// 👇 debounce de búsqueda (Solicitudes / Histórico)
let searchDebounce;
function onSearchInput() {
    clearTimeout(searchDebounce);
    searchDebounce = setTimeout(() => buscar(), 350);
}

function normalizeListPayload(payload) {
    const d = payload?.data?.data ?? payload?.data ?? [];
    const total = payload?.data?.totalRecords ?? payload?.totalRecords ?? 0;
    const page = payload?.data?.page ?? payload?.page ?? 1;
    const pageSize = payload?.data?.pageSize ?? payload?.pageSize ?? (Array.isArray(d) ? d.length : 0);
    return { data: d, totalRecords: total, page, pageSize };
}

/* ======= Helpers para buscador de Pagos (sin q global) ======= */
function toISODateFromInput(val) {
    if (!val) return null;
    const v = String(val).trim();
    const m1 = /^(\d{1,2})[\/\-](\d{1,2})[\/\-](\d{4})$/.exec(v); // dd/mm/yyyy
    if (m1) {
        const [_, d, m, y] = m1;
        const dd = String(d).padStart(2, '0');
        const mm = String(m).padStart(2, '0');
        return `${y}-${mm}-${dd}`;
    }
    const m2 = /^(\d{4})[\/\-](\d{1,2})[\/\-](\d{1,2})$/.exec(v); // yyyy-mm-dd
    if (m2) {
        const [_, y, m, d] = m2;
        const dd = String(d).padStart(2, '0');
        const mm = String(m).padStart(2, '0');
        return `${y}-${mm}-${dd}`;
    }
    return null;
}

function buildFiltersPagos(filters, extra = {}, q) {
    const base = { ...extra };
    const g = (q ?? '').trim() || filters?.global?.value?.trim();
    if (g) base.q = g;
    return base;
}

/* ======= Helpers de IDs y flujos externos (SAP/JBPM) ======= */
function requestId(row) {
    const cands = [row?.expense_request_id, row?.expense_request?.id];
    for (const c of cands) {
        const n = Number(c);
        if (Number.isInteger(n) && n > 0) return n;
    }
    return null;
}

async function pagarEnSap(disbursement) {
    const reqId = requestId(disbursement);
    if (!reqId) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'ID de solicitud inválido para SAP.', life: 3500 });
        return false;
    }
    try {
        await SapServices.vendorPayment(reqId,user.id);
        return true;
    } catch (e) {
        console.error('SAP vendorPayment error:', e);
        const rn = disbursement?.expense_request?.request_number || reqId;
        toast.add({
            severity: 'error',
            summary: 'SAP',
            detail: (e?.response?.data?.message || e || 'Error en pago SAP') + ` : ${rn}`,
            life: 4000
        });
        return false;
    }
}

async function jbpmAprobar(disbursement) {
    const reqId = requestId(disbursement);
    if (!reqId) return false;
    try {
        await updateStatusRequest(reqId, 'completed', '', user?.username);
        return true;
    } catch (e) {
        console.error('JBPM aprobar error:', e);
        const rn = disbursement?.expense_request?.request_number || reqId;
        toast.add({
            severity: 'warn',
            summary: 'JBPM',
            detail: (e?.response?.data?.message || e?.message || 'No se pudo completar en JBPM') + ` - ${rn}`,
            life: 3500
        });
        return false;
    }
}
// Tareas visibles en ACTIVO (instancias abiertas)
const TASKS_ACTIVAS_DESEMBOLSO = ['Revision de la Solicitud de Anticipo', 'Registro de Anticipo y Desembolso SAP','Solicitud Observada'];

// Para HISTÓRICO (eventos completados

const TASKS_HISTORICO_EVENTOS = ['Revision de la Solicitud de Anticipo', 'Registro de Anticipo y Desembolso SAP','Solicitud Observada'];

const EVENTS_HISTORICO = ['completed', 'observed'];

function buildEventsParamsHistorico(isHistorico) {
    const params = {};

    if (isHistorico) {
        // Histórico: varios action_event + subflujo 3
        params.events_action_event__in = EVENTS_HISTORICO.join(','); // "completed,observed"
        params.events_task_name__in = TASKS_HISTORICO_EVENTOS.join(',');
        params.desembolso_subflow_state_id__eq = 3;

        if (user?.id) {
            params.usuario_asignado_id = user.id;
        }
    } else {
        // Activos: sin evento registrado todavía (__empty__)
        params.events_action_event__in = '__empty__';
        params.events_task_name__in = TASKS_HISTORICO_EVENTOS.join(',');

        if (user?.id) {
            params.usuario_asignado_id = user.id;
        }
    }

    return params;
}

/* ======= cargar solicitudes ======= */
async function cargarReembolsables(event) {
    loadingReembolsables.value = true;
    paginationReembolsables.value = {
        rows: event.rows,
        first: event.first,
        sortField: event.sortField,
        sortOrder: event.sortOrder
    };
    filtersReembolsables.value = event.filters ?? filtersReembolsables.value;

    try {
        const paging = toBackendPaging(event);
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
        const isHistorico = selectedTabPrincipal.value === '2';

        // base común
        const base = {
            expense_type: Globals.tipoSolicitudGastoOptions[0].code,
            status: Globals.estadoOptions[0].code,
            include: ['ExpenseRequestEvents', 'client']
            //...(user?.id ? { usuario_asignado_id: user.id } : {})
        };

        // solo para tabs activos (0) o pagos (1)
        if (!isHistorico) {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                jbpm_instance_state: estadosActivos(),
                task_name__in: TASKS_ACTIVAS_DESEMBOLSO.join(',')
            });
        }

        const params = {
            ...paging,
            ...buildFiltersQuery(filtersReembolsables.value, base),
            ...buildEventsParamsHistorico(isHistorico),
            tz
        };

        const res = await SolicitudServices.getAllPaginated(params);
        const { data, totalRecords, page, pageSize } = normalizeListPayload(res);

        listReembolsables.value = data;
        paginationReembolsables.value.totalRecords = totalRecords;
        paginationReembolsables.value.first = (page - 1) * pageSize;
    } catch (e) {
        console.error(e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes', life: 3000 });
    } finally {
        loadingReembolsables.value = false;
    }
}

async function cargarNoReembolsables(event) {
    loadingNoReembolsables.value = true;
    paginationNoReembolsables.value = {
        rows: event.rows,
        first: event.first,
        sortField: event.sortField,
        sortOrder: event.sortOrder
    };
    filtersNoReembolsables.value = event.filters ?? filtersNoReembolsables.value;

    try {
        const paging = toBackendPaging(event);
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
        const isHistorico = selectedTabPrincipal.value === '2';

        const base = {
            expense_type: Globals.tipoSolicitudGastoOptions[1].code,
            status: Globals.estadoOptions[0].code,
            include: ['ExpenseRequestEvents', 'client']
            //...(user?.id ? { usuario_asignado_id: user.id } : {})
        };

        if (!isHistorico) {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                jbpm_instance_state: estadosActivos(),
                task_name__in: TASKS_ACTIVAS_DESEMBOLSO.join(',')
            });
        }

        const params = {
            ...paging,
            ...buildFiltersQuery(filtersNoReembolsables.value, base),
            ...buildEventsParamsHistorico(isHistorico),
            tz
        };

        const res = await SolicitudServices.getAllPaginated(params);
        const { data, totalRecords, page, pageSize } = normalizeListPayload(res);

        listNoReembolsables.value = data;
        paginationNoReembolsables.value.totalRecords = totalRecords;
        paginationNoReembolsables.value.first = (page - 1) * pageSize;
    } catch (e) {
        console.error(e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes', life: 3000 });
    } finally {
        loadingNoReembolsables.value = false;
    }
}

const loadingSubflujo = ref(false);

/* ======= cargar subflujo (pagos) ======= */
async function cargarDesembolsos(event, selectedTabId) {
    const estadoId = selectedTabId ?? selectTabDisbursement.value;
    const st = getPagoState(estadoId);

    loadingSubflujo.value = true;

    // actualiza su estado local con lo que venga del DataTable
    st.rows = Number(event?.rows) || st.rows;
    st.first = Number(event?.first) || 0;
    st.sortField = event?.sortField || st.sortField || 'id';
    st.sortOrder = typeof event?.sortOrder === 'number' ? event.sortOrder : (st.sortOrder ?? -1);
    st.filters = event?.filters || st.filters || { global: { value: '', matchMode: 'contains' } };

    try {
        const paging = {
            page: Math.floor(st.first / st.rows) + 1,
            pageSize: st.rows,
            sortBy: st.sortField || 'id',
            sortDesc: st.sortOrder === -1
        };

        const base = {
            usuario_asignado_id: user.id,
            status: Globals.estadoOptions[0].code,
            subflow_state_id: estadoId,
            expense_type: isReembolsable.value ? Globals.tipoSolicitudGastoOptions[0].code : Globals.tipoSolicitudGastoOptions[1].code
        };

        const qActual = qByEstado.value[estadoId] || '';
        const params = { ...paging, ...buildFiltersPagos(st.filters, base, qActual) };

        const res = await DisbursementServices.getAllPaginated(params, { 'Content-Type': 'application/json' });
        const { data, totalRecords, page, pageSize } = normalizeListPayload(res);

        desembolsosList.value = data; // la grilla visible se actualiza
        st.totalRecords = totalRecords; // el sub-tab recuerda su total
        st.rows = pageSize; // respeta pageSize real
        st.first = (page - 1) * pageSize; // posiciona la paginación
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar los desembolsos', life: 3000 });
    } finally {
        loadingSubflujo.value = false;
    }
}

/* ======= acciones UI ======= */
function clearFiltersReembolsables() {
    filtersReembolsables.value = makeFilters();
    cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsables.value });
}
function clearFiltersNoReembolsables() {
    filtersNoReembolsables.value = makeFilters();
    cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsables.value });
}
function clearFiltersDesembolsos(estadoId) {
    filtersDesembolsos.value = { global: { value: '', matchMode: 'contains' } };
    cargarDesembolsos(
        { ...paginationDesembolsos.value, first: 0, filters: filtersDesembolsos.value },
        estadoId ?? selectTabDisbursement.value
    );
}

// v-model para el buscador de pagos (independiente)
const searchTextPagos = computed({
    get: () => filtersDesembolsos.value.global.value || '',
    set: (v) => (filtersDesembolsos.value.global.value = v ?? '')
});

// Debounce para pagos (acepta estadoId)
let qTimerPagos;
function onGlobalInputPagos(estadoId) {
    clearTimeout(qTimerPagos);
    qTimerPagos = setTimeout(() => buscarPagos(estadoId), 350);
}

function buscarPagos(estadoId) {
    const id = estadoId ?? selectTabDisbursement.value;
    const st = getPagoState(id);
    // reset a la primera página del sub-tab
    cargarDesembolsos({ ...st, first: 0 }, id);
}

// Ejecuta búsqueda en el tab visible (Solicitudes o Histórico)
function buscar() {
    if (selectedTabPrincipal.value === '1') {
        buscarPagos();
    } else if (isReembolsable.value) {
        cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsables.value });
    } else {
        cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsables.value });
    }
}

/* ======= watchers ======= */
watch(selectedTabPrincipal, async () => {
    await nextTick();
    if (selectedTabPrincipal.value !== '1') {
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
});

watch(selectedTabPrincipal, async (nuevo) => {
    if (nuevo === '1') {
        // Obtén el estado actual del sub-tab de pagos
        const st = getPagoState(selectTabDisbursement.value);

        // Refresca la grilla de desembolsos
        await cargarDesembolsos(
            {
                rows: st.rows,
                first: st.first,
                sortField: st.sortField,
                sortOrder: st.sortOrder,
                filters: st.filters
            },
            selectTabDisbursement.value
        );
    }
});

watch(tipoGastoSeleccionado, async () => {
    if (selectedTabPrincipal.value === '1') {
        const st = getPagoState(selectTabDisbursement.value);
        await cargarDesembolsos(
            {
                rows: st.rows,
                first: 0,
                sortField: st.sortField,
                sortOrder: st.sortOrder,
                filters: st.filters
            },
            selectTabDisbursement.value
        );
    } else if (isReembolsable.value) {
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

function onTabChange(event) {
    // índice 0-based → estado.id = index+1
    selectTabDisbursement.value = (event.index ?? 0) + 1;
    const st = getPagoState(selectTabDisbursement.value);
    cargarDesembolsos(
        {
            rows: st.rows,
            first: st.first,
            sortField: st.sortField,
            sortOrder: st.sortOrder,
            filters: st.filters
        },
        selectTabDisbursement.value
    );
    limpiarSeleccionados();
}
async function cargaEstadosFlujo() {
    listEstadosFlujo.value = await ExpenseRulesService.getAll();
}

/* ======= mounted ======= */
onMounted(async () => {
    await cargarCuentas();
    await cargaEstadosFlujo();
    await cargarEstadosSubflujo();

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

    await cargarDesembolsos(
        {
            rows: paginationDesembolsos.value.rows,
            first: paginationDesembolsos.value.first,
            sortField: paginationDesembolsos.value.sortField,
            sortOrder: paginationDesembolsos.value.sortOrder,
            filters: filtersDesembolsos.value
        },
        1
    );
});

/* ======= servicios auxiliares ======= */
async function cargarCuentas() {
    try {
        bankAccountUnitsList.value = await BankAccountsServices.getAll();
    } catch {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las Cuentas de Banco', life: 3000 });
    }
}
async function cargarEstadosSubflujo() {
    try {
        const params = new URLSearchParams();
        params.append('sortBy', 'id');
        params.append('sortDesc', 'false');
        params.append('status', 'A');
        const res = await EstadoSubflujoServices.getAllPaginated(params, { 'Content-Type': 'application/json' });
        const { data } = normalizeListPayload(res);
        estadoSubFLujoList.value = data;
    } catch {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar los estados de desembolsos ', life: 3000 });
    }
}

/* ======= hooks de hijos ======= */
async function onChangeAccount({ row, bank_account_id }) {
    if (isNaN(bank_account_id) || bank_account_id == null || bank_account_id === '') return;
    if (!row?.id) return;
    try {
        row.bank_account_id = Number(bank_account_id);
        await SolicitudServices.update(row, row.id);
    } catch {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cambiar la cuenta de banco', life: 3000 });
    }
}

/* ======= selección y proceso ======= */
function handleSelectionChange(selected) {
    selectedItems.value = selected || [];
}
async function limpiarSeleccionados() {
    selectedItems.value = [];
}
function confirmAction(estado, operacion) {
    isDialogVisible.value = true;
    selectedState.value = estado;
    operacionState.value = operacion;
}
function rowId(row) {
    const cands = [row?.id, row?.expense_request_id, row?.expense_request?.id];
    for (const c of cands) {
        const n = Number(c);
        if (Number.isInteger(n) && n > 0) return n;
    }
    return null;
}

async function onAccionEjecutada() {
    await refreshKpi();
}
const selectedDisbursementIds = computed(() =>
    (selectedItems.value || []).map((r) => Number(r?.id)).filter((n) => Number.isInteger(n) && n > 0));

async function processSelected() {
    isDialogVisible.value = false;

    if (!selectedItems.value.length) {
        toast.add({ severity: 'warn', summary: 'Sin selección', detail: 'Selecciona al menos un registro.', life: 2500 });
        return;
    }
    if (!selectedState.value?.id) {
        toast.add({ severity: 'warn', summary: 'Falta estado', detail: 'Selecciona la acción/estado destino.', life: 2500 });
        return;
    }
    processing.value = true;
    try {
        if (operacionState.value === 'update_true' || operacionState.value === 'update_false') {
            const selectedReqIds = (selectedItems.value || [])
                .map((r) => Number(r?.expense_request_id))
                .filter((n) => Number.isInteger(n) && n > 0);

            const selected_account = operacionState.value === 'update_true';
            await Promise.all(selectedReqIds.map((rid) => SolicitudServices.updatePartial(rid, { selected_account })));
        }

        const successIds = new Set();
        if (operacionState.value === 'desembolso_sap') {
            for (const item of selectedItems.value) {
                const okSap = await pagarEnSap(item);
                if (okSap) {
                    const did = Number(item?.id);
                    if (Number.isInteger(did) && did > 0) {
                        await DisbursementServices.update(did, { sap_disbursements_date: new Date().toISOString() });
                        successIds.add(did);
                    }
                    await jbpmAprobar(item);
                }
            }
        }

        const rowsToUpdate =
            operacionState.value === 'desembolso_sap'
                ? selectedItems.value.filter((r) => successIds.has(Number(r?.id)))
                : selectedItems.value;

        await Promise.all(
            rowsToUpdate.map((row) => {
                const did = Number(row?.id);
                if (!Number.isInteger(did) || did <= 0) throw new Error('ID de desembolso inválido');

                const payload = { subflow_state_id: Number(selectedState.value.id) };

                if (operacionState.value === 'update_true') {
                    payload.bank_payment = true;
                    payload.bank_payment_date = new Date().toISOString();
                }
                if (operacionState.value === 'update_false') {
                    payload.bank_payment = false;
                    payload.bank_payment_date = null;
                }
                return DisbursementServices.update(did, payload);
            })
        );

        if (operacionState.value === 'desembolso_sap' && successIds.size < selectedItems.value.length) {
            toast.add({
                severity: 'warn',
                summary: 'Parcial',
                detail: `Algunos pagos SAP fallaron. Se avanzó estado solo en ${successIds.size} de ${selectedItems.value.length}.`,
                life: 3500
            });
        } else {
            toast.add({ severity: 'success', summary: 'Listo', detail: 'Registros procesados correctamente.', life: 2500 });
        }

        await cargarDesembolsos(
            {
                rows: paginationDesembolsos.value.rows,
                first: paginationDesembolsos.value.first,
                sortField: paginationDesembolsos.value.sortField,
                sortOrder: paginationDesembolsos.value.sortOrder,
                filters: filtersDesembolsos.value
            },
            selectTabDisbursement.value
        );
        await limpiarSeleccionados();
        await refreshKpi();
    } catch (e) {
        console.error(e);
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: e?.response?.data?.message || e?.message || 'No se pudo procesar la acción.',
            life: 3500
        });
    } finally {
        processing.value = false; // ← apaga loading SIEMPRE
    }
}

/* ======= helpers export ======= */
function asTextBool(v) {
    return v === true ? 'Sí' : v === false ? 'No' : '';
}
function formatDate(d) {
    if (!d) return '';
    const x = new Date(d);
    if (Number.isNaN(x.getTime())) return '';
    const pad = (n) => String(n).padStart(2, '0');
    return `${x.getFullYear()}-${pad(x.getMonth() + 1)}-${pad(x.getDate())} ${pad(x.getHours())}:${pad(x.getMinutes())}`;
}
function exportData() {
    if (!selectedItems.value?.length) {
        toast.add({ severity: 'warn', summary: 'Sin selección', detail: 'Selecciona al menos un elemento.', life: 2500 });
        return;
    }
    const isR = isReembolsable.value;
    const rows = (selectedItems.value || []).map((item) => {
        const req = item?.expense_request || {};
        const origen = req?.bank_account_business || {};
        const destR = req?.client || {};
        const destNR = req?.employee || {};

        const base = {
            'Tipo de gasto': isR ? 'Gastos para Clientes' : 'Gastos Internos',
            Sociedad: req?.business_unit?.company_name ?? '',
            'Numero de Solicitud': req?.request_number ?? '',
            'Concepto del gasto': isR
                ? destR?.customer_name
                    ? `${destR.customer_name} ${req?.title ?? ''}`
                    : (req?.title ?? '')
                : (req?.title ?? ''),
            'Nombre del Beneficiario': req?.beneficiary?.name ?? '',
            NIT: destNR?.identification_number ?? '',
            Monto: req?.amount ?? '',
            Moneda: req?.currency_type?.curr_code ?? '',
            'Cuenta Origen - Banco': origen?.bank_name ?? '',
            'Cuenta Origen - Tipo': origen?.account_type ?? '',
            'Cuenta Origen - Nro': origen?.account_number ?? '',
            'Cuenta Origen - Asociada': origen?.associated_account_code ?? ''

            //'Pago banco': asTextBool(item?.bank_payment),
            //'Fecha pago banco': formatDate(item?.bank_payment_date),
            //'Nro. doc. pago': item?.payment_doc_number ?? '',
            //'Nro. asiento': item?.accounting_entry_number ?? '',
            //'Fecha desembolso SAP': formatDate(item?.sap_disbursements_date),
            //'Estado subflujo': item?.subflow_state?.name ?? item?.subflow_state_id ?? ''
        };

        /*       if (isR) {
            base['Cuenta Destino - Banco'] = destR?.bank_name ?? '';
            base['Cuenta Destino - Nro'] = destR?.bank_account ?? '';
        } else {
            base['Cuenta Destino - Banco'] = destNR?.bank_name ?? '';
            base['Cuenta Destino - Nro'] = destNR?.account_number ?? '';
        } */

        base['Cuenta Destino - Banco'] = req?.beneficiary.bank_name ?? '';
        base['Cuenta Destino - Nro'] = req?.beneficiary.bank_account ?? '';
        base['Cuenta Destino - Asociada'] = req?.beneficiary.associated_account ?? '';

        return base;
    });

    try {
        ExcelServices.exportToExcel(rows, 'desembolsos', 'Desembolsos');
        toast.add({ severity: 'success', summary: 'Exportado', detail: `Se exportaron ${rows.length} registro(s).`, life: 2500 });
    } catch (e) {
        console.error(e);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo exportar a Excel.', life: 3500 });
    }
}

// NUEVO: estado por sub-tab (pago)
const qByEstado = ref({}); // { [estadoId]: string }
const pagoStateByEstado = ref({}); // { [estadoId]: { rows, first, totalRecords, sortField, sortOrder, filters } }

function ensurePagoState(id) {
    if (!pagoStateByEstado.value[id]) {
        pagoStateByEstado.value[id] = {
            rows: 5,
            first: 0,
            totalRecords: 0,
            sortField: 'id',
            sortOrder: -1,
            filters: { global: { value: '', matchMode: 'contains' } }
        };
    }
    if (qByEstado.value[id] === undefined) qByEstado.value[id] = '';
    return pagoStateByEstado.value[id];
}

// helper de lectura
function getPagoState(id) {
    return ensurePagoState(id);
}

// NUEVO: set q de un estado (para usar en el v-model manual del Input)
function setQPago(estadoId, val) {
    qByEstado.value[estadoId] = val ?? '';
}
</script>

<style scoped></style>
