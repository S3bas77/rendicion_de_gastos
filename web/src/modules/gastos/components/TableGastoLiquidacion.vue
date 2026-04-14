<template>
    <DataTable
        v-bind="$attrs"
        dataKey="id"
        :value="processList"
        :loading="loading"
        lazy
        :ref="tableId"
        :paginator="true"
        :rows="rows"
        :first="first"
        :totalRecords="totalRecords"
        :filters="filters"
        :sortField="sortField"
        :sortOrder="sortOrder"
        responsiveLayout="stack"
        :rowHover="true"
        :rowsPerPageOptions="[5, 10, 20, 50]"
        paginatorTemplate="RowsPerPageDropdown CurrentPageReport PrevPageLink NextPageLink"
        currentPageReportTemplate="Mostrando {first} a {last} de {totalRecords} solicitudes"
        scrollable
        scroll-height="calc(100vh - 125px)"
        @page="onPage"
        v-model:selection="innerSelection"
    >
        <template #header>
            <div class="w-full">
                <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
            </div>
        </template>

        <!-- ✅ checkboxes -->
        <Column selectionMode="multiple" headerStyle="width:3rem" />

        <Column field="request_number" header="ID Sol." sortable class="min-w-42" />

         <!-- ✅ Número de asiento SAP -->
        <Column v-if="props.history" field="nro_asiento_sap" header="Nro. Asiento SAP" class="min-w-40" sortable>
            <template #body="{ data }">
                <span v-if="data.nro_asiento_sap">{{ data.nro_asiento_sap }}</span>
                <span v-else class="text-gray-400 italic">—</span>
            </template>
        </Column>
        <!-- ✅ Número de pago SAP -->
        <Column v-if="props.history" field="nro_pago_sap" header="Nro. Pago SAP" class="min-w-40" sortable>
            <template #body="{ data }">
                <span v-if="data.nro_pago_sap">{{ data.nro_pago_sap }}</span>
                <span v-else class="text-gray-400 italic">—</span>
            </template>
        </Column>

        <!-- ✅ Fecha Creación SAP -->
        <Column v-if="props.history" field="f_create_sap" header="Fecha SAP" class="min-w-40" sortable>
            <template #body="{ data }">
                <span v-if="data.f_create_sap">
                    {{ utils.formatDateMinutes(new Date(data.f_create_sap)) }}
                </span>
                <span v-else class="text-gray-400 italic">—</span>
            </template>
        </Column>

        <Column field="register_date" header="Fecha Sol." sortable class="min-w-40">
            <template #body="{ data }">
                {{ utils.formatDateMinutes(new Date(data.date_created)) }}
            </template>
        </Column>

        <Column field="rendicion_cabecera.rendicion_number" header="ID Rendición" sortable class="min-w-42">
            <template #body="{ data }">
                <span v-if="data.rendicion_cabecera?.rendicion_number">
                    {{ data.rendicion_cabecera.rendicion_number }}
                </span>
                <span v-else class="text-gray-400 italic">—</span>
            </template>
        </Column>

        <Column :header="headerFechaRend" sortable class="min-w-40">
            <template #body="{ data }">
                <span v-if="getFechaRendicion(data)">
                    {{ utils.formatDateMinutes(new Date(getFechaRendicion(data))) }}
                </span>
                <span v-else class="text-gray-400 italic">—</span>
            </template>
        </Column>
        <Column field="title" header="Concepto del gasto" sortable class="min-w-80">
            <template #body="{ data }">
                <span>{{ utils.solicitudValue(data) }}</span>
            </template>
        </Column>

        <Column field="usuario_owner.nombre_completo" header="Solicitante" sortable class="min-w-42">
            <template #body="{ data }">
                <span v-if="data.usuario_owner?.nombre_completo">
                    {{ data.usuario_owner.nombre_completo }}
                </span>
                <span v-else class="text-gray-400 italic">—</span>
            </template>
        </Column>

        <Column field="amount" header="Monto" sortable class="min-w-25">
            <template #body="{ data }"> {{ utils.formatNumber(data.amount) }}</template>
        </Column>

        <Column field="monto_rendido" header="Monto Rendido" sortable class="min-w-45">
            <template #body="{ data }">
                <span v-if="getMontoRendido(data) !== null">
                    {{ utils.formatNumber(getMontoRendido(data)) }}
                </span>
                <i v-else class="pi pi-spin pi-spinner" />
            </template>
        </Column>

        <Column field="reembolso" header="Reembolso" sortable class="min-w-35">
            <template #body="{ data }">
                <template v-if="getReembolso(data) !== null">
                    <span
                        :class="
                            getReembolso(data) > 0
                                ? 'text-green-700 font-semibold'
                                : getReembolso(data) < 0
                                  ? 'text-red-600 font-semibold'
                                  : ''
                        "
                    >
                        {{ utils.formatNumber(getReembolso(data)) }}
                    </span>
                </template>
                <i v-else class="pi pi-spin pi-spinner" />
            </template>
        </Column>

        <Column header="Estado Proceso" class="min-w-45">
            <template #body="{ data }">
                {{ getFlowState(data) }}
            </template>
        </Column>

        <Column header="Cumplimiento Plazo" class="min-w-50">
            <template #body="{ data }">
                <span :class="colCumplimientoClass(data)">{{ colCumplimientoEstado(data) }}</span>
            </template>
        </Column>

        <Column frozen align-frozen="right" :exportable="false" header="" class="min-w-35">
            <template #body="{ data }">
                <Button
                    v-if="!props.history"
                    class="shadow !rounded-2xl"
                    icon="pi pi-book"
                    variant="text"
                    size="small"
                    severity="warn"
                    @click="editRequest(data)"
                    v-tooltip="'Editar'"
                />
                <Button
                    v-else
                    class="shadow !rounded-2xl"
                    icon="pi pi-book"
                    variant="text"
                    size="small"
                    severity="secondary"
                    @click="viewRequest(data)"
                    v-tooltip="'Visualizar'"
                />
            </template>
        </Column>
    </DataTable>

    <!-- Dialog -->
    <Dialog
        class="w-260 mt-0 md:-mt-40 xl:-mt-40"
        v-model:visible="showDialogAprobacion"
        modal
        :draggable="false"
        header="Confirmación de aprobación de gasto"
    >
        <div class="w-full overflow-hidden">
            <div class="text-sm text-surface-600">¿Confirmas la aprobación de la(s) solicitud(es) seleccionada(s)??</div>
            <div class="mt-4 flex gap-2 justify-end">
                <Button label="Cancelar" severity="secondary" @click="showDialogAprobacion = false" />
                <Button label="Confirmar" severity="success" @click="showDialogAprobacion = false" />
            </div>
        </div>
    </Dialog>
</template>

<script setup>
import utils from '@/utils/utils';
import utilsSla from '@/utils/flujosla.js';

import { ref, nextTick, watch, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';

import { getCabeceraByRequestNumber, getDetallesByCabeceraId } from '@/modules/gastos/services/RendicionServices';
import { addComentarioToSolicitud, updateStatusRequest } from '@/modules/gastos/services/ProcesosService';

defineOptions({ inheritAttrs: false }); // dejamos pasar attrs manualmente con v-bind="$attrs"

const user = JSON.parse(localStorage.getItem('app-user-info'));
const router = useRouter();
const toast = useToast();

const mostrarData = ref(false);
const itemSelected = ref({});
const showDialogAprobacion = ref(false);

const observacion = ref('');
const errorContains = ref(false);
const errorContainsMessage = ref('');

const listMoneda = ref([]);
const projectList = ref([]);
const parametros = ref([]);

const limite_monto_gasto_cliente_bs = ref(0);
const dias_mora_maxima_cliente = ref(0);
const plazo_dias_presentacion_rendicion = ref(0);

const reglasIndex = ref({});
const excluirFinesDeSemana = ref(true);

const headerFechaRend = computed(() => {
    if (props.tableId === 'reembolsos-reembolsables') {
        return 'F. Red. Cli.';
    }

    if (props.tableId === 'reembolsos-no-reembolsables') {
        return 'F. Red. MB';
    }

    if (props.tableId === 'reembolsables') {
        return 'F. Red. Cli.';
    }

    if (props.tableId === 'noReembolsables') {
        return 'F. Red. MB';
    }

    // Por defecto, lo mismo que antes
    return 'F. Red.MB';
});

const props = defineProps({
    tableId: String,
    processList: Array,
    listEstadosFlujo: { type: Array, default: () => [] },
    loading: Boolean,
    rows: Number,
    first: Number,
    totalRecords: Number,
    filters: Object,
    sortField: String,
    sortOrder: Number,
    history: Boolean,
    tipoVista: String,
    asign:Boolean,

    // ✅ selección controlada por el padre (v-model:selection)
    selection: {
        type: Array,
        default: () => []
    }
});

onMounted(async () => {
    reglasIndex.value = utilsSla.buildRulesIndex(props.listEstadosFlujo);
});

function getFechaRendicion(row) {
    // 1) Obtenemos los eventos en array (si no hay, array vacío)
    const eventsArray = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];

    // 2) Normalizamos el nombre del task a minúsculas y buscamos el de "Validar Rendicion de Gastos y Documentos"
    const matchTask = (ev) => {
        if (!ev || !ev.task_name) return false;
        const name = String(ev.task_name).toLowerCase().trim();
        return name.includes('validar rendicion de gastos y documentos');
    };

    // 3) Candidatos: primero los eventos del task deseado que tengan end_date válido
    let candidatos = eventsArray.filter((ev) => matchTask(ev) && ev.end_date && _isValidISO(ev.end_date));

    // 4) Si no encontramos en el array, revisamos también ExpenseRequestEvent (singular)
    if (!candidatos.length && row?.ExpenseRequestEvent && matchTask(row.ExpenseRequestEvent)) {
        const ev = row.ExpenseRequestEvent;
        if (ev.end_date && _isValidISO(ev.end_date)) {
            candidatos = [ev];
        }
    }

    // 5) Si seguimos sin candidatos, como fallback usamos cualquier evento con end_date o register_date_presentation_mb
    if (!candidatos.length && eventsArray.length) {
        candidatos = eventsArray.filter(
            (ev) =>
                (ev.end_date && _isValidISO(ev.end_date)) ||
                (ev.register_date_presentation_mb && _isValidISO(ev.register_date_presentation_mb))
        );
    }

    if (!candidatos.length) {
        return null;
    }

    // 6) Tomamos el "más reciente" de los candidatos
    const ultimo = candidatos.reduce((acc, ev) => {
        const currStr = ev.end_date || ev.register_date_presentation_mb;
        if (!currStr) return acc;

        if (!acc) return ev;

        const prevStr = acc.end_date || acc.register_date_presentation_mb;
        const currDate = new Date(currStr);
        const prevDate = new Date(prevStr);

        return currDate > prevDate ? ev : acc;
    }, null);

    if (!ultimo) return null;

    // 7) Preferimos end_date, si no, register_date_presentation_mb
    return ultimo.end_date || ultimo.register_date_presentation_mb || null;
}

const totalsByReq = ref({}); // { [request_number]: { rendido: number, reembolso: number } }
const loadingReqs = ref(new Set());

const nToNumber = (v) => (v == null ? 0 : Number(v) || 0);
const cents = (n) => Math.round(nToNumber(n) * 100);

/** Carga totales para las filas que aún no están en caché (concurrencia 4) */
async function loadTotalsForRows(rows = []) {
    const items = rows
        .filter((r) => r?.request_number)
        .map((r) => ({ rn: String(r.request_number), amount: nToNumber(r.amount) }))
        .filter(({ rn }) => totalsByReq.value[rn] === undefined && !loadingReqs.value.has(rn));

    const chunk = 4;
    for (let i = 0; i < items.length; i += chunk) {
        const batch = items.slice(i, i + chunk).map(async ({ rn, amount }) => {
            loadingReqs.value.add(rn);
            try {
                let rendido = 0;
                const cab = await getCabeceraByRequestNumber(rn);
                if (cab?.id) {
                    const dets = await getDetallesByCabeceraId(cab.id);
                    rendido = (dets || []).reduce((acc, d) => acc + nToNumber(d?.respaldo_importe), 0);
                }
                // reembolso = rendido - amount (con redondeo a centavos para evitar float)
                const diff = (cents(rendido) - cents(amount)) / 100;
                totalsByReq.value = { ...totalsByReq.value, [rn]: { rendido, reembolso: diff } };
            } catch {
                totalsByReq.value = { ...totalsByReq.value, [rn]: { rendido: 0, reembolso: -amount } };
            } finally {
                loadingReqs.value.delete(rn);
            }
        });
        await Promise.all(batch);
    }
}

// Cargar cuando cambia la página/lista
watch(
    () => props.processList,
    (rows) => {
        if (Array.isArray(rows) && rows.length) loadTotalsForRows(rows);
    },
    { immediate: true }
);

// Helpers para el template
const getMontoRendido = (row) => totalsByReq.value[row?.request_number]?.rendido ?? null;
const getReembolso = (row) => totalsByReq.value[row?.request_number]?.reembolso ?? null;
const innerSelection = ref([...(props.selection ?? [])]);

watch(
    () => props.selection,
    (v) => {
        innerSelection.value = Array.isArray(v) ? v : [];
    }
);

// cuando el usuario selecciona/deselecciona en la tabla (vía checkboxes)
watch(innerSelection, (v) => emit('update:selection', v), { deep: true });
const emit = defineEmits(['lazy-load', 'clear-filters', 'update:selection']);

// ✅ Reenvía el cambio de selección al padre
function onSelectionChange(e) {
    emit('update:selection', e.value ?? []);
}

async function onPage(event) {
    await nextTick();
    emit('lazy-load', event);
}

const resolveExpenseType = () => {
    const t = String(props.tableId ?? '')
        .trim()
        .toLowerCase();

    if (t.includes('no-reembolsable') || t.includes('noreembolsable') || t === 'noreembolsables' || t === 'noreembolsable') {
        return 'noReembolsables';
    }

    return 'reembolsables';
};

function viewRequest(data) {
    router.push({
        name: 'rendicion-gasto-cliente',
        params: {
            tipo: 'gasto-cliente',
            id: data.id,
            expenseType: resolveExpenseType()
        },
        query: {
            parentTipo: props.tipoVista,
            action: 'view-only',
            history: '1',
            tableId: props.tableId,
            asign: utils.encodeQuery(props.asign)
        }
    });
}

function editRequest(data) {
    router.push({
        name: 'rendicion-gasto-cliente',
        params: { tipo: 'gasto-cliente', id: data.id },
        query: { parentTipo: props.tipoVista, action: 'view',history:utils.encodeQuery(props.history ? '0':'1') }
    });
}

// Si cambia la lista (paginación/búsqueda), puedes limpiar selección si quieres:
watch(
    () => props.processList,
    () => {
        // Descomenta si deseas limpiar la selección al refrescar datos.
        // emit('update:selection', []);
    }
);

// === helpers de fechas/labels ===
function _isValidISO(iso) {
    if (!iso) return false;
    const d = new Date(iso);
    return !isNaN(d.getTime()) && d.getUTCFullYear() > 1900;
}
function _deadlineDate(row) {
    const evs = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
    const firstValid = evs.find((ev) => _isValidISO(ev?.deadline_status));
    if (firstValid) return firstValid.deadline_status;
    if (_isValidISO(row?.ExpenseRequestEvent?.deadline_status)) return row.ExpenseRequestEvent.deadline_status;
    if (_isValidISO(row?.due_date)) return row.due_date;
    if (_isValidISO(row?.rendition_date)) return row.rendition_date;
    return null;
}
const remainingDays = (row) => {
    const deadline = _deadlineDate(row);
    return utils.getRemainingDays(deadline);
};
function _cumplimientoLabel(row) {
    const d = _deadlineDate(row);
    if (!d) return '—';
    const atrasoDias = Number(utils.getDelayDays(d)) || 0;
    return atrasoDias > 0 ? 'Plazo Vencido' : 'Plazo en Tiempo';
}
function _cumplimientoClass(row) {
    const lbl = _cumplimientoLabel(row);
    return lbl === 'Plazo Vencido' ? 'text-red-600 font-semibold' : 'text-green-600 font-semibold';
}

function getFlowState(row) {
    return utilsSla.getFlowStateDisplay(row);
}

function colPlazoEstado(row) {
    const due = utilsSla.computePlazoDate(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
    return utilsSla.formatDMYHM(due);
}

function colCumplimientoClass(row) {
    return utilsSla.cumplimientoClass(colCumplimientoEstado(row));
}

function colCumplimientoEstado(row) {
    return utilsSla.computeCumplimiento(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
}
</script>

<style scoped>
.estado {
    padding: 0.4em 0.8em;
    border-radius: 0.5em;
    font-weight: bold;
    color: white;
    display: inline-block;
    text-align: center;
}
</style>
