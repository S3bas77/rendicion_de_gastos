<template>
    <div class="flex items-center">
        <div>
            <p class="text-2xl font-black text-surface-700 mb-2 mt-4">Mis solicitudes de gastos</p>
            <p class="text-md text-surface-400">Estado de las rendiciones</p>
        </div>
    </div>

    <!-- Contenedor con scroll vertical solo en mobile -->
    <div class="mt-2 sm:mt-3 max-h-[125px] overflow-y-auto sm:max-h-none sm:overflow-visible">
        <KpiRendicionWidget
            :user-id="isAdminGroup ? undefined : user.id"
            :hoy="simFecha"
            :task-names="[
                'Registro de Gastos',
                'Rendicion de Gastos',
                'Validar Rendicion de Gastos y Documentos',
                'Registro RG en Sistema contable SAP'
            ]"
            :limite-gasto="limiteGasto"
            :show-estado-rendiciones="false"
            :use-owner-reembolso="true"
        />
    </div>

    <div class="w-full bg-white !rounded-2xl !mt-4 shadow-sm border border-gray-100">
        <Tabs class="flex flex-col" v-model:value="activeTab" @update:value="onTabChange">
            <TabList value="0" class="flex bg-gray-100 overflow-x-auto text-sm sm:text-base">
                <Tab value="0" class="whitespace-nowrap px-3 sm:px-4">Solicitud de gastos </Tab>
                <Tab value="1" class="whitespace-nowrap px-3 sm:px-4"> Histórico </Tab>
            </TabList>
            <TabPanels>
                <!-- TAB 0 -->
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

                        <div class="col-span-12 md:col-span-4">
                            <!-- Reembolsables -->
                            <InputGroup v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code">
                                <InputText
                                    placeholder="Buscar..."
                                    v-model="filtersReembolsables.global.value"
                                    @input="onGlobalInputReemb"
                                    @keyup.enter="buscarReembolsables"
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
                                                filters: filtersReembolsables
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>

                            <!-- No reembolsables -->
                            <InputGroup v-else>
                                <InputText
                                    placeholder="Buscar..."
                                    v-model="filtersNoReembolsables.global.value"
                                    @input="onGlobalInputNoReemb"
                                    @keyup.enter="buscarNoReembolsables"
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
                                                filters: filtersNoReembolsables
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>
                        <!-- [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block -->
                        <div v-if="!isAdminGroup" class="col-span-12 md:col-span-2 flex items-end justify-end md:justify-end gap-2">
                            <Button
                                label="Nueva"
                                icon="pi pi-plus"
                                severity="primary"
                                class="!px-5 !py-2.5 !rounded-lg shadow"
                                @click="newProcess()"
                            />
                        </div>
                    </div>

                    <TableGastoCliente
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :key="'reemb-' + activeTab"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsables"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                    />

                    <TableGastoCliente
                        v-else
                        :key="'noreemb-' + activeTab"
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                    />
                </TabPanel>

                <!-- TAB 1 (Histórico) -->
                <TabPanel value="1">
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
                            <!-- Reembolsables -->
                            <InputGroup v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code">
                                <InputText
                                    placeholder="Buscar..."
                                    v-model="filtersReembolsables.global.value"
                                    @input="onGlobalInputReemb"
                                    @keyup.enter="buscarReembolsables"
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
                                                filters: filtersReembolsables
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>

                            <!-- No reembolsables -->
                            <InputGroup v-else>
                                <InputText
                                    placeholder="Buscar..."
                                    v-model="filtersNoReembolsables.global.value"
                                    @input="onGlobalInputNoReemb"
                                    @keyup.enter="buscarNoReembolsables"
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
                                                filters: filtersNoReembolsables
                                            })
                                        "
                                    />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>
                    </div>

                    <TableGastoCliente
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :key="'reemb-' + activeTab"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsables"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                        :history="true"
                    />

                    <TableGastoCliente
                        v-else
                        :key="'noreemb-' + activeTab"
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                        :history="true"
                    />
                </TabPanel>
            </TabPanels>
        </Tabs>
    </div>
</template>

<script setup>
import utils from '@/utils/utils';
import { ref, onMounted, watch, nextTick, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useRoute } from 'vue-router';
const route = useRoute();
import { useToast } from 'primevue/usetoast';

import TableGastoCliente from '../components/TableGastoCliente.vue';
import SolicitudServices from '../services/SolicitudServices';
import ExpenseRulesService from '@/modules/adm/services/ExpenseAssignmentRuleService';
// @ts-ignore
import KpiRendicionWidget from '@/modules/gastos/components/KpiRendicionWidget.vue';
import Globals from '@/utils/globales';
// @ts-ignore
import parametrosService from '@/modules/adm/services/ParametrosService';
import Utils from '@/utils/utils';

const user = JSON.parse(localStorage.getItem('app-user-info'));
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
const router = useRouter();
const toast = useToast();

const listEstadosFlujo = ref([]);
const listReembolsables = ref([]);
const listNoReembolsables = ref([]);
const loadingReembolsables = ref(false);
const loadingNoReembolsables = ref(false);

const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;
const tipoGastoSeleccionado = ref(tipoSolicitudGasto[0].code); // Reembolsable por defecto
const activeTab = ref(String(route.query.tab ?? '0'));
const tipoGastoRoute = ref(String(route.query.tipogasto ?? '0'));
const simFecha = '';
const DEFAULT_SORT = { field: 'id', order: -1 };
const limiteGasto = ref(0);

onMounted(async () => {
    //console.group('parametrosService.getByCode: limite_aprobacion_gasto_bs');
    try {
        const resp = await parametrosService.getByCode('limite_aprobacion_gasto_bs');
        //console.log('Respuesta cruda:', resp);

        const bruto = resp?.valor ?? resp?.value ?? resp;
        //console.log('Extraído bruto:', bruto, 'typeof:', typeof bruto);

        const num = Number(bruto);
        //console.log('Parseado Number(bruto):', num, 'isFinite:', Number.isFinite(num));

        limiteGasto.value = Number.isFinite(num) ? num : 0;
        //console.log('limiteGasto.value asignado:', limiteGasto.value);
    } catch (e) {
        console.error('Error obteniendo parámetro:', e);
        //toast.add({ severity: 'error', summary: 'Parámetro', detail: 'No se pudo obtener el límite de gasto', life: 3000 });
    } finally {
        console.groupEnd();
    }
});

// Log cuando cambie por cualquier causa
watch(limiteGasto, (nuevo, anterior) => {
    // console.log('limiteGasto cambió:', { anterior, nuevo });
});
/** Paginación **/
const paginationReembolsables = ref({
    rows: 5,
    first: 0,
    totalRecords: 0,
    sortField: DEFAULT_SORT.field,
    sortOrder: DEFAULT_SORT.order
});

const paginationNoReembolsables = ref({
    rows: 5,
    first: 0,
    totalRecords: 0,
    sortField: DEFAULT_SORT.field,
    sortOrder: DEFAULT_SORT.order
});

/** 🔎 Buscadores independientes por (tab, tipo) **/
const makeFilters = () => ({ global: { value: '', matchMode: 'contains' } });

const filtersByScope = {
    '0:reemb': ref(makeFilters()),
    '0:noreemb': ref(makeFilters()),
    '1:reemb': ref(makeFilters()),
    '1:noreemb': ref(makeFilters())
};

const keyReemb = computed(() => `${activeTab.value}:reemb`);
const keyNoReemb = computed(() => `${activeTab.value}:noreemb`);

watch(activeTab, (nuevo) => {
    router.replace({ query: { ...route.query, tab: String(nuevo) } }).catch(() => {});
});

const filtersReembolsables = computed({
    get: () => filtersByScope[keyReemb.value].value,
    set: (v) => (filtersByScope[keyReemb.value].value = v)
});
const filtersNoReembolsables = computed({
    get: () => filtersByScope[keyNoReemb.value].value,
    set: (v) => (filtersByScope[keyNoReemb.value].value = v)
});

/** Helpers paging & filters **/
function toBackendPaging(event) {
    const page = Math.floor((event.first ?? 0) / (event.rows ?? 10)) + 1;
    const page_size = event.rows ?? 10;

    const sortField = event.sortField ?? DEFAULT_SORT.field;
    const sortOrder = event.sortOrder ?? DEFAULT_SORT.order; // -1 => DESC

    return {
        page,
        page_size,
        sortBy: sortField,
        sortDesc: sortOrder === -1
    };
}

function estadosPorTab(tab) {
    return tab === '1'
        ? [Globals.getEstadoNombre(2), Globals.getEstadoNombre(3), Globals.getEstadoNombre(4), , Globals.getEstadoNombre(1)] // histórico
        : [Globals.getEstadoNombre(0), Globals.getEstadoNombre(5)];
}

function buildFiltersQuery(filters, extra = {}) {
    const q = { ...extra };
    const g = filters?.global?.value?.trim();
    if (g) q.q = g; // backend usa ?q=
    return q;
}

/** Limpias actuales (solo el scope activo) **/
function clearFiltersReembolsables() {
    filtersReembolsables.value = makeFilters();
    cargarReembolsables({ ...paginationReembolsables.value, first: 0, filters: filtersReembolsables.value });
}
function clearFiltersNoReembolsables() {
    filtersNoReembolsables.value = makeFilters();
    cargarNoReembolsables({ ...paginationNoReembolsables.value, first: 0, filters: filtersNoReembolsables.value });
}

/** Debounce inputs **/
let qTimer;
function onGlobalInputReemb() {
    clearTimeout(qTimer);
    qTimer = setTimeout(() => buscarReembolsables(), 350);
}
function onGlobalInputNoReemb() {
    clearTimeout(qTimer);
    qTimer = setTimeout(() => buscarNoReembolsables(), 350);
}

/** Buscar (reinicia página) **/
function buscarReembolsables() {
    cargarReembolsables({
        rows: paginationReembolsables.value.rows,
        first: 0,
        sortField: paginationReembolsables.value.sortField,
        sortOrder: paginationReembolsables.value.sortOrder,
        filters: filtersReembolsables.value
    });
}
function buscarNoReembolsables() {
    cargarNoReembolsables({
        rows: paginationNoReembolsables.value.rows,
        first: 0,
        sortField: paginationNoReembolsables.value.sortField,
        sortOrder: paginationNoReembolsables.value.sortOrder,
        filters: filtersNoReembolsables.value
    });
}

/** Loaders **/
async function cargarReembolsables(event) {
    loadingReembolsables.value = true;
    paginationReembolsables.value = {
        rows: event.rows,
        first: event.first,
        sortField: event.sortField,
        sortOrder: event.sortOrder
    };
    filtersReembolsables.value = event.filters;

    try {
        const paging = toBackendPaging(event);
        const base = {
            expense_type: Globals.tipoSolicitudGastoOptions[0].code,
            status: Globals.estadoOptions[0].code,
            jbpm_instance_state: estadosPorTab(activeTab.value)
        };

        if (!isAdminGroup) {
            base.usuario_owner_id = user.id;
        }

        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
        const params = { ...paging, ...buildFiltersQuery(filtersReembolsables.value, base), tz };
        const payload = await SolicitudServices.getAllPaginated(params);

        listReembolsables.value = payload.data;
        paginationReembolsables.value.totalRecords = payload.totalRecords;
        paginationReembolsables.value.rows = payload.pageSize;
        paginationReembolsables.value.first = (payload.page - 1) * payload.pageSize;
    } catch (error) {
        console.error('Error al cargar reembolsables:', error);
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
    filtersNoReembolsables.value = event.filters;

    try {
        const paging = toBackendPaging(event);
        const base = {
            expense_type: Globals.tipoSolicitudGastoOptions[1].code,
            status: Globals.estadoOptions[0].code,
            jbpm_instance_state: estadosPorTab(activeTab.value)
        };

        if (!isAdminGroup) {
            base.usuario_owner_id = user.id;
        }
        const tz = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
        const params = { ...paging, ...buildFiltersQuery(filtersNoReembolsables.value, base), tz };
        const payload = await SolicitudServices.getAllPaginated(params);

        listNoReembolsables.value = payload.data;
        paginationNoReembolsables.value.totalRecords = payload.totalRecords;
        paginationNoReembolsables.value.rows = payload.pageSize;
        paginationNoReembolsables.value.first = (payload.page - 1) * payload.pageSize;
    } catch (error) {
        console.error('Error al cargar no reembolsables:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudieron cargar las solicitudes', life: 3000 });
    } finally {
        loadingNoReembolsables.value = false;
    }
}

/** Watchers **/
watch(activeTab, async () => {
    paginationReembolsables.value.first = 0;
    paginationNoReembolsables.value.first = 0;
    await nextTick();

    if (tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code) {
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

watch(tipoGastoSeleccionado, async (nuevo) => {
    paginationReembolsables.value.first = 0;
    paginationNoReembolsables.value.first = 0;
    await nextTick();

    if (nuevo === Globals.tipoSolicitudGastoOptions[0].code) {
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

async function cargaEstadosFlujo() {
    listEstadosFlujo.value = await ExpenseRulesService.getAll();
}

/** Mounted **/
onMounted(async () => {
    if (tipoGastoRoute.value === '1') {
        tipoGastoSeleccionado.value = Globals.tipoSolicitudGastoOptions[1].code;
    }

    await cargaEstadosFlujo();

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

/** Utils **/
function hasUserGroup(grupoId) {
    return user?.UsuarioGrupo?.some((g) => g.grupo_id === grupoId);
}

function newProcess() {
    if (tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code) {
        router.push({ name: 'registro-gasto', params: { tipo: 'gasto-cliente' } });
    } else {
        router.push({ name: 'registro-gasto', params: { tipo: 'gasto-interno' } });
    }
}
function onTabChange() {
    // manejado por watch(activeTab)
}
</script>

<style scoped></style>
