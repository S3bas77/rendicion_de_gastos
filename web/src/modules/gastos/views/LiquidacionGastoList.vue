<template>
    <div class="flex items-center">
        <div>
            <p class="text-2xl font-black text-surface-700 mb-2 mt-4">Informe de liquidación</p>
            <p class="hidden text-md text-surface-400">Informe de liquidación</p>
        </div>
    </div>

    <!-- KPI -->
    <div class="mt-2 sm:mt-3 max-h-[125px] overflow-y-auto sm:max-h-none sm:overflow-visible">
        <KpiLiquidacionWidget
            ref="kpiLiquidRef"
             :user-id="isAdminGroup ? null : user.id"
            :hoy="simFecha"
            :task-names="['Registro RG en Sistema contable SAP']"
            :limite-gasto="limiteGasto"
            :show-estado-rendiciones="true"
        />
    </div>

    <div class="w-full bg-white !rounded-2xl !mt-4 shadow-sm border border-gray-100">
        <Tabs class="flex flex-col" v-model:value="activeTab" @update:value="onTabChange">
            <TabList value="0" class="flex bg-gray-100 overflow-x-auto text-sm sm:text-base">
                <Tab value="0" class="whitespace-nowrap px-3 sm:px-4"> Rendición de solicitudes de fondo </Tab>
                <Tab value="1" class="whitespace-nowrap px-3 sm:px-4"> Reembolsos </Tab>
                <Tab value="2" class="whitespace-nowrap px-3 sm:px-4"> Histórico </Tab>
            </TabList>

            <TabPanels>
                <!-- TAB 0: Activas + selección y botón Liquidar -->
                <TabPanel value="0">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <!-- Selector Reemb/NoReemb -->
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

                        <!-- Buscador -->
                        <div class="flex items-center md:col-start-9 col-span-12 md:col-span-3">
                            <InputGroup :key="scopeKey">
                                <InputText placeholder="Buscar..." v-model="searchText" @input="onSearchInput" @keyup.enter="buscar" />
                                <InputGroupAddon>
                                    <Button icon="pi pi-search" severity="secondary" variant="text" @click="buscar" />
                                </InputGroupAddon>
                            </InputGroup>
                        </div>

                        <!-- Botón Liquidar -->
                        <div class="flex items-center justify-end col-span-12 md:col-span-1">
                            <Button
                                label="Liquidar"
                                icon="pi pi-arrow-right-arrow-left"
                                severity="warning"
                                class="!px-5 !rounded-lg shadow [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                :disabled="selectedRendiciones.length === 0 || isProcessing"
                                @click="openValidarSeleccion"
                            />
                        </div>
                    </div>

                    <!-- Tabla reembolsables -->
                    <TableGastoLiquidacion
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :tipoVista="tipoVista"
                        :loading="loadingReembolsables"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        selectionMode="multiple"
                        v-model:selection="selectedRendiciones"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                        :history="true"
                        :asign="true"
                    />

                    <!-- Tabla no reembolsables -->
                    <TableGastoLiquidacion
                        v-else
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :tipoVista="tipoVista"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        selectionMode="multiple"
                        v-model:selection="selectedRendiciones"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                        :history="true"
                        :asign="true"
                    />
                </TabPanel>

                <!-- TAB 1: LIQUIDADAS (solo visualización local, sin enviar a histórico) -->
                <TabPanel value="1">
                    <div class="col-span-12 grid grid-cols-12 gap-2 mb-0">
                        <!-- Selector Reemb/NoReemb -->
                        <div class="col-span-12 md:col-span-6">
                            <SelectButton
                                :allowEmpty="false"
                                v-model="tipoGastoSeleccionado"
                                :options="tipoSolicitudGasto"
                                optionLabel="name"
                                optionValue="code"
                                class="!shadow w-full"
                            />
                        </div>

                        <!-- Buscador + Botón juntos -->
                        <div class="col-span-12 md:col-span-6 flex justify-end gap-2">
                            <InputGroup class="w-full md:w-auto">
                                <InputText
                                    placeholder="Buscar en reembolsos..."
                                    v-model="searchText"
                                    @input="onSearchInput"
                                    @keyup.enter="buscar"
                                />
                                <InputGroupAddon>
                                    <Button icon="pi pi-search" severity="secondary" variant="text" @click="buscar" />
                                </InputGroupAddon>
                            </InputGroup>

                            <!-- ✅ Botón alineado al lado del buscador -->
                            <Button
                                label="Completar Reembolso"
                                icon="pi pi-check-circle"
                                severity="success"
                                class="!px-3 !py-1 !rounded-lg shadow"
                                :disabled="selectedRendiciones.length === 0"
                                @click="openConfirmCompletar"
                            />
                        </div>
                    </div>

                    <!-- Tabla reembolsables (Reembolsos) -->
                    <TableGastoLiquidacion
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :tableId="'reembolsos-reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsables"
                        :tipoVista="tipoVista"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        selectionMode="multiple"
                        v-model:selection="selectedRendiciones"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                        :history="true"
                        :asign="false"
                    />

                    <!-- Tabla no reembolsables (Reembolsos) -->
                    <TableGastoLiquidacion
                        v-else
                        :tableId="'reembolsos-no-reembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :tipoVista="tipoVista"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        selectionMode="multiple"
                        v-model:selection="selectedRendiciones"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                        :history="true"
                        :asign="false"
                    />
                </TabPanel>

                <!-- TAB 2: HISTÓRICO (idéntico al original; carga desde backend y usa :history="true") -->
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

                    <!-- Tabla reembolsables (Histórico) -->
                    <TableGastoLiquidacion
                        v-if="tipoGastoSeleccionado === Globals.tipoSolicitudGastoOptions[0].code"
                        :tableId="'reembolsables'"
                        :processList="listReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingReembolsables"
                        :tipoVista="tipoVista"
                        :rows="paginationReembolsables.rows"
                        :first="paginationReembolsables.first"
                        :totalRecords="paginationReembolsables.totalRecords"
                        :filters="filtersReembolsables"
                        :sortField="paginationReembolsables.sortField"
                        :sortOrder="paginationReembolsables.sortOrder"
                        :history="true"
                        @lazy-load="cargarReembolsables"
                        @clear-filters="clearFiltersReembolsables"
                    />

                    <!-- Tabla no reembolsables (Histórico) -->
                    <TableGastoLiquidacion
                        v-else
                        :tableId="'noReembolsables'"
                        :processList="listNoReembolsables"
                        :listEstadosFlujo="listEstadosFlujo"
                        :loading="loadingNoReembolsables"
                        :tipoVista="tipoVista"
                        :rows="paginationNoReembolsables.rows"
                        :first="paginationNoReembolsables.first"
                        :totalRecords="paginationNoReembolsables.totalRecords"
                        :filters="filtersNoReembolsables"
                        :sortField="paginationNoReembolsables.sortField"
                        :sortOrder="paginationNoReembolsables.sortOrder"
                        :history="true"
                        @lazy-load="cargarNoReembolsables"
                        @clear-filters="clearFiltersNoReembolsables"
                    />
                </TabPanel>
            </TabPanels>
        </Tabs>
        <!-- ✅ Diálogo de confirmación -->
        <Dialog v-model:visible="showConfirmCompletar" header="Confirmar" modal :draggable="false" class="w-120">
            <div class="space-y-3">
                <p class="text-surface-700">
                    Se completarán <b>{{ selectedRendiciones.length }}</b> reembolso(s). ¿Deseas continuar?
                </p>
                <div class="flex justify-end gap-2 pt-2">
                    <Button label="Cancelar" severity="secondary" @click="showConfirmCompletar = false" />
                    <Button label="Confirmar" severity="success" @click="doCompletarReembolso" />
                </div>
            </div>
        </Dialog>
        <!-- Confirmación de liquidación con detalle -->
        <Dialog
            v-model:visible="showListaLiquidacion"
            header="Confirmar liquidación"
            modal
            :draggable="false"
            :closable="false"
            :style="{ width: '72rem' }"
            :breakpoints="{ '1400px': '80vw', '1024px': '90vw', '640px': '95vw' }"
        >
            <!-- Cuerpo alto y scrolleable -->
            <div class="space-y-3 max-h-[85vh] overflow-auto p-1">
                <p class="text-surface-700">
                    Se liquidarán <b>{{ selectedRendiciones.length }}</b> solicitud(es). Revisa el detalle y confirma.
                </p>

                <DataTable
                    :value="selectedRendiciones"
                    dataKey="id"
                    size="small"
                    scrollable
                    :scrollHeight="'60vh'"
                    responsiveLayout="scroll"
                >
                    <Column field="request_number" header="ID Sol." />
                    <Column field="rendicion_cabecera.rendicion_number" header="ID Rendición" />
                    <Column field="amount" header="Monto">
                        <template #body="{ data }">{{ utils.formatNumber(Number(data?.amount ?? 0)) }}</template>
                    </Column>
                    <Column field="date_created" header="Fecha Rendición">
                        <template #body="{ data }">
                            {{ data?.date_created ? utils.formatDateMinutes(new Date(data.date_created)) : '' }}
                        </template>
                    </Column>
                    <Column header="Acción" bodyClass="text-center" style="width: 80px">
                        <template #body="{ data }">
                            <Button icon="pi pi-times" severity="danger" text @click="() => quitarRendicion(data)" size="small" />
                        </template>
                    </Column>
                </DataTable>

                <div class="flex justify-between items-center pt-2">
                    <span class="text-sm text-surface-600">
                        Seleccionadas: <b>{{ selectedRendiciones.length }}</b> | Total:
                        <b>{{ utils.formatNumber(totalSeleccionado) }}</b>
                    </span>
                    <div class="flex gap-2">
                        <Button label="Cancelar" severity="secondary" @click="showListaLiquidacion = false" />
                        <Button
                            label="Continuar"
                            severity="warning"
                            :disabled="selectedRendiciones.length === 0 || isProcessing"
                            @click="liquidarDesdeModal"
                        />
                    </div>
                </div>
            </div>
        </Dialog>

        <!-- ✅ Overlay global de loading -->
        <div v-if="isProcessing" class="fixed inset-0 z-50 flex items-center justify-center bg-black/30 backdrop-blur-[2px]">
            <div class="bg-white rounded-2xl shadow p-6 flex items-center gap-3">
                <i class="pi pi-spin pi-spinner text-xl"></i>
                <span class="font-medium">Procesando reembolsos...</span>
            </div>
        </div>
    </div>
</template>

<style scoped></style>

<script setup lang="ts">
// @ts-ignore
import { useRoute, useRouter } from 'vue-router';
import { ref, computed, onMounted, watch, nextTick, onUnmounted } from 'vue';

// utils/primevue
// @ts-ignore
import utils from '@/utils/utils';
import { useToast } from 'primevue/usetoast';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import Button from 'primevue/button';

// hijos y servicios
// @ts-ignore
import TableGastoLiquidacion from '../components/TableGastoLiquidacion.vue';
// @ts-ignore
import SolicitudServices from '@/modules/gastos/services/SolicitudServices';
// @ts-ignore
import rendicionService from '@/modules/gastos/services/RendicionServices';
// @ts-ignore
import Globals from '@/utils/globales';
// @ts-ignore
import { updateStatusRequest } from '@/modules/gastos/services/ProcesosService';

// @ts-ignore
import ExpenseRulesService from '@/modules/adm/services/ExpenseAssignmentRuleService';
// @ts-ignore
import { getCabeceraByRequestNumber, getDetallesByCabeceraId } from '@/modules/gastos/services/RendicionServices';
// @ts-ignore
import Utils from '@/utils/utils';
// @ts-ignore
import KpiLiquidacionWidget from '@/modules/gastos/components/KpiLiquidacionWidget.vue';
import type { Ref } from 'vue';
// @ts-ignore
import parametrosService from '@/modules/adm/services/ParametrosService';
const listEstadosFlujo = ref([]);
const simFecha = '';
const toNumber = (v: any) => (v == null ? 0 : Number(v) || 0);
const toCents = (n: number) => Math.round((Number(n) || 0) * 100);


async function evaluarReembolsoYActualizar(solicitud: any) {
    try {
        // Validaciones mínimas de entrada
        const reqNumber = String(solicitud?.request_number ?? '').trim();
        if (!reqNumber) {
            return { ok: false, reason: 'Solicitud sin request_number', totalRespaldo: 0, isReembolso: false };
        }

        // 1) localizar cabecera por request_number
        const cabecera = await getCabeceraByRequestNumber(reqNumber);
        if (!cabecera?.id) {
            return { ok: false, reason: 'No se encontró cabecera de rendición', totalRespaldo: 0, isReembolso: false };
        }

        // 2) traer detalles y sumar respaldo_importe
        const detalles = await getDetallesByCabeceraId(cabecera.id);

        const totalRespaldo = (Array.isArray(detalles) ? detalles : []).reduce(
            (acc: number, d: any) => acc + toNumber(d?.respaldo_importe),
            0
        );

        // 3) comparar con amount de la solicitud, con comparación en centavos
        const montoSolicitud = toNumber(solicitud?.amount);
        const isReembolso = toCents(totalRespaldo) > toCents(montoSolicitud);

        // 4) devolver resultado; acá solo calculamos y retornamos el flag
        //    Si quieres persistir totales/diferencia, hazlo afuera o descomenta:
        // await SolicitudServices.updatePartial(solicitud.id, {
        //   is_reembolso: isReembolso,
        //   monto_rendido: totalRespaldo,
        //   diferencia: totalRespaldo - montoSolicitud
        // });

        return { ok: true, reason: '', totalRespaldo, isReembolso };
    } catch (e: any) {
        // Cualquier error de red o inesperado
        const msg = e?.message || 'Error inesperado al evaluar reembolso';
        return { ok: false, reason: msg, totalRespaldo: 0, isReembolso: false };
    }
}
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
        // console.log('limiteGasto.value asignado:', limiteGasto.value);
    } catch (e) {
        console.error('Error obteniendo parámetro:', e);
        toast.add({ severity: 'error', summary: 'Parámetro', detail: 'No se pudo obtener el límite de gasto', life: 3000 });
    } finally {
        console.groupEnd();
    }
});

// Log cuando cambie por cualquier causa
watch(limiteGasto, (nuevo, anterior) => {
    // console.log('limiteGasto cambió:', { anterior, nuevo });
});
interface FilterMetadata {
    value?: any;
    matchMode?: string;
}
type Filters = { global: FilterMetadata; [key: string]: FilterMetadata };
type FilterRef = Ref<Filters>;
const DEFAULT_TIPO = Globals.tipoSolicitudGastoOptions[0].code;

const route = useRoute();
const router = useRouter();
const toast = useToast();

const rawUser = localStorage.getItem('app-user-info');
const user = rawUser ? JSON.parse(rawUser) : null;
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
const tipoVista = computed(() => {
    const tipoParam = String(route.query.tipo ?? '').trim();
    return tipoParam !== '' ? tipoParam : 'liquidacion';
});

const showListaLiquidacion = ref(false);

const totalSeleccionado = computed(() => selectedRendiciones.value.reduce((acc, r) => acc + toNumber(r?.amount), 0));

function openValidarSeleccion() {
    if (!selectedRendiciones.value.length) {
        toast.add({ severity: 'warn', summary: 'Atención', detail: 'Selecciona al menos una solicitud', life: 2500 });
        return;
    }
    showListaLiquidacion.value = true;
}

async function liquidarDesdeModal() {
    showListaLiquidacion.value = false;
    await liquidarSeleccionadas();
}

// ==============================
//      DATA Y UI STATE
// ==============================
const listReembolsables = ref<any[]>([]);
const listNoReembolsables = ref<any[]>([]);
const loadingReembolsables = ref(false);
const loadingNoReembolsables = ref(false);

// selección y “bandeja” intermedia
const selectedRendiciones = ref<any[]>([]);
function quitarRendicion(row: { id: number } & Record<string, any>) {
    selectedRendiciones.value = selectedRendiciones.value.filter((r) => r.id !== row.id);
}

type KpiLiquidacionExposed = {
    reload: () => Promise<void> | void;
    // si quieres usar también utils desde el padre:
    // utils?: { formatNumber: (n: number) => string };
};

const kpiLiquidRef = ref<KpiLiquidacionExposed | null>(null);

async function liquidarSeleccionadas() {
    if (!selectedRendiciones.value.length || isProcessing.value) return;

    isProcessing.value = true;
    const procesadas: Array<{ id: number; req: string; total: number; isReembolso: boolean }> = [];
    const saltadas: Array<{ id: number; req: string; motivo: string }> = [];

    try {
        for (const sol of selectedRendiciones.value) {
            const solicitudId = sol.id;
            const reqNumber = String(sol.request_number || '');

            let r;
            try {
                r = await evaluarReembolsoYActualizar(sol);
            } catch (e: any) {
                saltadas.push({ id: solicitudId, req: reqNumber, motivo: e?.message || 'Error al evaluar reembolso' });
                continue;
            }
            if (!r.ok) {
                saltadas.push({ id: solicitudId, req: reqNumber, motivo: r.reason });
                continue;
            }

            if (tipoVista.value === 'liquidacion') {
                try {
                    await rendicionService.postJournalEntryToSAP(solicitudId,user.id);
                    await SolicitudServices.updatePartial(solicitudId, { is_reembolso: r.isReembolso });
                } catch (e: any) {
                    let msg = 'Fallo al enviar asiento a SAP';

                    if (e?.response?.data) {
                        const data = e.response.data;
                        msg = data.message || data.error?.[0]?.message || e.message || msg;
                    } else if (e?.message) {
                        msg = e.message;
                    }

                    saltadas.push({
                        id: solicitudId,
                        req: reqNumber,
                        motivo: `Error SAP: ${msg}`
                    });
                    continue;
                }
            }

            try {
                const obs = `Liquidación registrada. Total respaldos: ${utils.formatNumber(r.totalRespaldo)} vs solicitud: ${utils.formatNumber(sol.amount)}`;
                const payload = {
                    is_reembolso: r.isReembolso,
                    obs: obs
                };
                await updateStatusRequest(solicitudId, 'completed', payload, user?.username || 'system');

                procesadas.push({ id: solicitudId, req: reqNumber, total: r.totalRespaldo, isReembolso: r.isReembolso });
            } catch (e: any) {
                const msg = e?.message || 'Fallo al actualizar estado JBPM';
                saltadas.push({ id: solicitudId, req: reqNumber, motivo: msg });
                continue;
            }
        }

        selectedRendiciones.value = [];

        const hayReembolsos = procesadas.some((p) => p.isReembolso);
        const conReembolso = procesadas.filter((p) => p.isReembolso).length;
        const sinReembolso = procesadas.length - conReembolso;

        if (!procesadas.length && saltadas.length) {
            toast.add({
                severity: 'warn',
                summary: 'Sin cambios',
                detail: 'Ninguna solicitud pudo ser procesada.',
                life: 4000
            });
        }

        if (procesadas.length) {
            toast.add({
                severity: 'success',
                summary: 'Liquidación registrada',
                detail: `Procesadas: ${procesadas.length}. Con reembolso: ${conReembolso}. Sin reembolso: ${sinReembolso}.`,
                life: 4000
            });
        }

        if (saltadas.length) {
            const detalle = saltadas
                .slice(0, 5)
                .map((s) => `${s.req}: ${s.motivo}`)
                .join(' | ');
            const extra = saltadas.length > 5 ? ` (+${saltadas.length - 5} más)` : '';
            toast.add({
                severity: 'warn',
                summary: `No procesadas: ${saltadas.length}`,
                detail: detalle + extra,
                life: 6000
            });
        }

        try {
            if (hayReembolsos) {
                if (activeTab.value !== '1') {
                    activeTab.value = '1';
                    onTabChange();
                    await nextTick();
                }
                tipoGastoSeleccionado.value = Globals.tipoSolicitudGastoOptions[0].code;
                await refreshActiveScope();
            } else {
                await refreshActiveScope();
            }

            if (kpiLiquidRef.value?.reload) {
                await kpiLiquidRef.value.reload();
            }
        } catch (e) {
            console.error(e);
            toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo refrescar la vista.', life: 3000 });
        }
    } catch (error: any) {
        console.error(error);
        toast.add({ severity: 'error', summary: 'Error', detail: error?.message || 'Ocurrió un error al liquidar.', life: 4000 });
    } finally {
        isProcessing.value = false;
    }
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

const tipoSolicitudGasto = Globals.tipoSolicitudGastoOptions;
const tipoGastoSeleccionado = ref(tipoSolicitudGasto[0].code); // Reembolsable por defecto
const isReembolsable = computed(() => tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code);

const activeTab = ref<'0' | '1' | '2'>('0');
const ALLOWED_TABS = new Set(['0', '1', '2']);
const normalizeTab = (v: any) => {
    const s = String(v ?? '0');
    return (ALLOWED_TABS.has(s) ? s : '0') as '0' | '1' | '2';
};

const filtersReembolsables = computed<Filters>({
    get: () => filtersByScope[`${activeTab.value}:reemb`]?.value ?? makeFilters(),
    set: (v) => {
        const key = `${activeTab.value}:reemb`;
        if (!filtersByScope[key]) filtersByScope[key] = ref(makeFilters());
        filtersByScope[key].value = v;
    }
});
const filtersNoReembolsables = computed<Filters>({
    get: () => filtersByScope[`${activeTab.value}:noreemb`]?.value ?? makeFilters(),
    set: (v) => {
        const key = `${activeTab.value}:noreemb`;
        if (!filtersByScope[key]) filtersByScope[key] = ref(makeFilters());
        filtersByScope[key].value = v;
    }
});

// ⬇️ estado UI
const showConfirmCompletar = ref(false);
const isProcessing = ref(false);

// ⬇️ abrir confirmación
function openConfirmCompletar() {
    if (!selectedRendiciones.value.length) {
        toast.add({ severity: 'warn', summary: 'Atención', detail: 'Selecciona al menos una solicitud', life: 2500 });
        return;
    }
    showConfirmCompletar.value = true;
}

// ⬇️ refrescar el scope actual del Tab 1 sin mover de tab
async function refreshActiveScope() {
    if (tipoGastoSeleccionado.value === Globals.tipoSolicitudGastoOptions[0].code) {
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

// ⬇️ ejecutar actualización en lote con overlay y resumen
async function doCompletarReembolso() {
    showConfirmCompletar.value = false;
    if (!selectedRendiciones.value.length) return;

    isProcessing.value = true;
    try {
        // Procesar en paralelo (con control de errores)
        const ops = selectedRendiciones.value.map((sol) => SolicitudServices.updatePartial(sol.id, { is_reembolso: false }));
        const results = await Promise.allSettled(ops);
        const successfulUpdates = results
            .filter((result, index) => result.status === 'fulfilled')
            .map((result, index) => ({
                sol: selectedRendiciones.value[index],
                result: result.value
            }));
        const payload = {
            obs: 'Reembolso procesado.'
        };
        const statusUpdateOps = successfulUpdates.map(({ sol }) =>
            updateStatusRequest(sol.id, 'completed', payload, user?.username || 'system'));

        const statusResults = await Promise.allSettled(statusUpdateOps);

        const ok = results.filter((r) => r.status === 'fulfilled').length;
        const fail = results.length - ok;

        // Resumen final
        if (ok > 0) {
            toast.add({
                severity: 'success',
                summary: 'Operación exitosa',
                detail: `Se completaron ${ok} reembolso(s).`,
                life: 3500
            });
        }
        if (fail > 0) {
            toast.add({
                severity: 'warn',
                summary: 'Algunas solicitudes fallaron',
                detail: `${fail} reembolso(s) no se pudieron completar.`,
                life: 5000
            });
        }

        // limpiar selección y refrescar sólo el Tab 1
        selectedRendiciones.value = [];
        await refreshActiveScope();
        if (kpiLiquidRef.value?.reload) {
            await kpiLiquidRef.value.reload();
        }
    } catch (e) {
        console.error(e);
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: 'Ocurrió un error al completar reembolsos.',
            life: 4000
        });
    } finally {
        isProcessing.value = false;
    }
}

const searchText = computed({
    get() {
        return (isReembolsable.value ? filtersReembolsables.value.global.value : filtersNoReembolsables.value.global.value) || '';
    },
    set(v: string) {
        if (isReembolsable.value) {
            filtersReembolsables.value.global.value = v;
        } else {
            filtersNoReembolsables.value.global.value = v;
        }
    }
});

const scopeKey = computed(() => `${activeTab.value}:${isReembolsable.value ? 'reemb' : 'noreemb'}`);

function estadosActivos() {
    return [Globals.getEstadoNombre(0), Globals.getEstadoNombre(1), Globals.getEstadoNombre(2), Globals.getEstadoNombre(5)];
}

function estadosActivosLiquidacion() {
    return [Globals.getEstadoNombre(1)];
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

// Debounce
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

// ==============================
//      CARGAS (REEMB/NO-REEMB)
// ==============================
const cargarReembolsables = async (event: any) => {
    loadingReembolsables.value = true;
    paginationReembolsables.value = {
        rows: event.rows,
        first: event.first,
        totalRecords: event.totalRecords ?? paginationReembolsables.value.totalRecords,
        sortField: event.sortField ?? paginationReembolsables.value.sortField,
        sortOrder: typeof event.sortOrder === 'number' ? event.sortOrder : paginationReembolsables.value.sortOrder
    };
    filtersReembolsables.value = event?.filters ?? filtersReembolsables.value;

    try {
        const paging = toBackendPaging({ ...paginationReembolsables.value });
        const base: Record<string, any> = {
            expense_type: Globals.tipoSolicitudGastoOptions[0].code,
            status: Globals.estadoOptions[0].code
        };

        if (activeTab.value === '0') {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                include: ['ExpenseRequestEvents', 'client'],
                task_name: ['Registro RG en Sistema contable SAP'],
                usuario_asignado_id: user?.id,
                jbpm_instance_state: estadosActivosLiquidacion()
            });
        }

        if (activeTab.value === '1') {
            Object.assign(base, {
                is_reembolso: true,
                usuario_asignado_id: user?.id,
                include: ['ExpenseRequestEvents', 'client'],
                jbpm_instance_state: estadosActivos()
            });
        }

        if (activeTab.value === '2') {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                include: ['ExpenseRequestEvents', 'client'],
                task_name: ['Registro RG en Sistema contable SAP', 'Reembolso'],
                usuario_asignado_id: user?.id,
                jbpm_instance_state: Globals.getEstadoNombre(2),
                is_reembolso: false
            });
        }

        const params = { ...paging, ...buildFiltersQuery(filtersReembolsables.value, base) };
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

const cargarNoReembolsables = async (event: any) => {
    loadingNoReembolsables.value = true;
    paginationNoReembolsables.value = {
        rows: event.rows,
        first: event.first,
        totalRecords: event.totalRecords ?? paginationNoReembolsables.value.totalRecords,
        sortField: event.sortField ?? paginationNoReembolsables.value.sortField,
        sortOrder: typeof event.sortOrder === 'number' ? event.sortOrder : paginationNoReembolsables.value.sortOrder
    };
    filtersNoReembolsables.value = event?.filters ?? filtersNoReembolsables.value;

    try {
        const paging = toBackendPaging({ ...paginationNoReembolsables.value });
        const base: Record<string, any> = {
            expense_type: Globals.tipoSolicitudGastoOptions[1].code,
            status: Globals.estadoOptions[0].code
        };

        if (activeTab.value === '0') {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                include: ['ExpenseRequestEvents', 'client'],
                task_name: ['Registro RG en Sistema contable SAP'],
                usuario_asignado_id: user?.id,
                jbpm_instance_state: estadosActivosLiquidacion()
            });
        }

        if (activeTab.value === '1') {
            Object.assign(base, {
                is_reembolso: true,
                usuario_asignado_id: user?.id,
                include: ['ExpenseRequestEvents', 'client'],
                jbpm_instance_state: estadosActivos()
            });
        }

        if (activeTab.value === '2') {
            Object.assign(base, {
                jbpm_process_id__gt: 0,
                include: ['ExpenseRequestEvents', 'client'],
                task_name: ['Registro RG en Sistema contable SAP', 'Reembolso'],
                usuario_asignado_id: user?.id,
                jbpm_instance_state: Globals.getEstadoNombre(2),
                is_reembolso: false
            });
        }

        const params = { ...paging, ...buildFiltersQuery(filtersNoReembolsables.value, base) };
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
onUnmounted(() => {
    clearTimeout(searchDebounce);
});
// ==============================
//      WATCHERS
// ==============================
watch(
    () => route.query.tab,
    (t) => (activeTab.value = normalizeTab(t))
);
watch(
    () => route.query.tipo,
    async () => {
        paginationReembolsables.value = { ...paginationReembolsables.value, first: 0 };
        paginationNoReembolsables.value = { ...paginationNoReembolsables.value, first: 0 };

        await nextTick();
        if (activeTab.value === '0' || activeTab.value === '1' || activeTab.value === '2') {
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
    }
);

watch(activeTab, async (newVal) => {
    // 🔁 siempre que entres a Histórico o regreses a Activas, fuerza el default
    if (newVal === '0' || newVal === '1' || newVal === '2') {
        tipoGastoSeleccionado.value = DEFAULT_TIPO;
        // opcional: limpia filtros del scope activo
        filtersByScope[`${newVal}:reemb`].value = makeFilters();
        filtersByScope[`${newVal}:noreemb`].value = makeFilters();
    }

    await nextTick();

    if (newVal === '0' || newVal === '1' || newVal === '2') {
        await cargarReembolsables({
            rows: paginationReembolsables.value.rows,
            first: 0,
            sortField: paginationReembolsables.value.sortField,
            sortOrder: paginationReembolsables.value.sortOrder,
            filters: filtersByScope[`${newVal}:reemb`].value
        });
        await cargarNoReembolsables({
            rows: paginationNoReembolsables.value.rows,
            first: 0,
            sortField: paginationNoReembolsables.value.sortField,
            sortOrder: paginationNoReembolsables.value.sortOrder,
            filters: filtersByScope[`${newVal}:noreemb`].value
        });
    }
});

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
watch(activeTab, (newVal) => {
    if (newVal !== '0') {
        selectedRendiciones.value = [];
    }
});

async function cargaEstadosFlujo() {
    listEstadosFlujo.value = await ExpenseRulesService.getAll();
}

onMounted(async () => {
    await cargaEstadosFlujo();

    activeTab.value = normalizeTab(route.query.tab); // o route.params.tab si usas params
    if (activeTab.value === '2') {
        tipoGastoSeleccionado.value = DEFAULT_TIPO;
    }
    await cargarReembolsables({ ...paginationReembolsables.value, filters: filtersReembolsables.value });
    await cargarNoReembolsables({ ...paginationNoReembolsables.value, filters: filtersNoReembolsables.value });
});

// ==============================
//      NAV
// ==============================
function onTabChange() {
    const current = normalizeTab(route.query.tab);
    if (activeTab.value !== current) {
        router.replace({
            name: 'liquidacion-gasto-cliente',
            query: { tipo: tipoVista.value, tab: activeTab.value }
        });
    }
}
</script>
