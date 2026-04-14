<!-- src/modules/gastos/components/TableDesembolsos.vue -->
<template>
    <div>
        <DataTable
            dataKey="id"
            :value="filteredProcessList"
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
            :scrollHeight="'calc(100vh - 125px)'"
            @page="forwardLazy"
            @sort="forwardLazy"
            @filter="forwardLazy"
        >
            <template #header>
                <div class="w-full">
                    <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
                </div>
            </template>

            <!-- Cuenta Origen -->
            <Column v-if="history" header="Cuenta Origen" sortable class="min-w-40">
                <template #body="{ data }">
                    {{ data?.bank_account_business?.bank_name }} - {{ data?.bank_account_business?.account_number }}
                </template>
            </Column>

            <Column v-else header="Cuenta Origen" class="min-w-72">
                <template #body="{ data }">
                    <Select
                        :modelValue="data.bank_account_id == null ? null : String(data.bank_account_id)"
                        :options="getAccountOptions(data)"
                        optionLabel="label"
                        optionValue="id"
                        placeholder="Selecciona cuenta"
                        class="w-full"
                        :disabled="data.task_name === 'Desembolsar Anticipo'"
                        :showClear="true"
                        @update:modelValue="(val) => onBankAccountChange(data, val)"
                    />
                </template>
            </Column>

            <Column field="request_number" header="ID Sol." sortable class="min-w-42" />

            <Column field="register_date" header="Fecha Sol." sortable class="min-w-38">
                <template #body="{ data }">{{ formatearFecha(data.register_date) }}</template>
            </Column>

            <Column field="title" header="Concepto del gasto" sortable class="min-w-80">
                <template #body="{ data }">
                    <span>{{ utils.solicitudValue(data) }}</span>
                </template>
            </Column>

            <Column field="beneficiary_name" header="Beneficiario" sortable class="min-w-80">
                <template #body="{ data }">{{ data?.beneficiary?.name ?? '—' }}</template>
            </Column>

            <Column field="usuario_owner_nombre_completo" header="Solicitante" sortable class="min-w-40">
                <template #body="{ data }">{{ data?.usuario_owner?.nombre_completo ?? '—' }}</template>
            </Column>

            <Column field="amount" header="Monto" sortable >
                <template #body="{ data }">
                    <span class="text-blue-500 font-semibold">
                        {{ utils.formatNumber(data.amount) }}
                    </span>
                </template>
            </Column>

            <Column header="Estado" class="min-w-50">
                <template #body="{ data }">
                    {{ getFlowStateDisplay(data) }}
                </template>
            </Column>

            <Column header="Plazo Desembolso" class="min-w-40">
                <template #body="{ data }">{{ colPlazoEstado(data) }}</template>
            </Column>

            <Column header="Cumplimiento" class="min-w-35">
                <template #body="{ data }">
                    <span :class="colCumplimientoClass(data)">{{ colCumplimientoEstado(data) }}</span>
                </template>
            </Column>

            <Column v-if="history" header="Estado Pagos" class="min-w-40">
                <template #body="{ data }">
                    <span class="text-black-500 font-semibold">Pago Sap</span>
                </template>
            </Column>

            <Column v-if="history" header="N. Doc. Pago" class="min-w-35" sortable>
                <template #body="{ data }">
                    <span class="text-red-500 font-semibold">
                        <!-- Usar encadenamiento opcional para evitar el error de propiedad no definida -->
                        {{ data.desembolso?.payment_doc_number || 'Sin número de documento' }}
                    </span>
                </template>
            </Column>

            <Column v-if="history" header="N. Asiento" class="min-w-25">
                <template #body="{ data }">
                    <span class="text-red-500 font-semibold">{{ data.desembolso?.accounting_entry_number || '-' }}</span>
                </template>
            </Column>

            <Column v-if="history" header="F. Pago SAP" class="min-w-40" sortable field="sap_disbursements_date">
                <template #body="{ data }">
                    <span class="text-red-500 font-semibold">{{
                        formatearFecha(data.desembolso?.sap_disbursements_date) || '-'
                    }}</span>
                </template>
            </Column>

            <Column v-if="history" header=" Pago Banco" class="min-w-40" sortable>
                <template #body="{ data }">
                    <span class="text-blue-500 font-semibold">{{ data.desembolso?.bank_payment ? 'Pagado' : 'No Pagado' }}</span>
                </template>
            </Column>

            <Column v-if="history" header="F. Pago Banco" class="min-w-40">
                <template #body="{ data }">{{ formatearFecha(data.desembolso?.bank_payment_date) || '-' }}</template>
            </Column>

            <Column frozen align-frozen="right" :exportable="false" header="" class="min-w-35">
                <template #body="{ data }">
                    <Button
                        v-if="!props.history && data.task_name === 'Revision de la Solicitud de Anticipo' && !isSystemUser"
                        class="shadow !rounded-2xl mr-2"
                        icon="pi pi-check-circle"
                        variant="text"
                        size="small"
                        severity="success"
                        @click="openDialog(data)"
                        v-tooltip="'Aprobar'"
                    />
                    <!-- Botón Visualizar -->
                    <Button
                        class="shadow !rounded-2xl"
                        icon="pi pi-book"
                        variant="text"
                        size="small"
                        @click="editRequest(data)"
                        :v-tooltip="props.history ? 'Ver detalle (solo lectura)' : 'Visualizar'"
                    />
                </template>
            </Column>
        </DataTable>

        <!-- Diálogo -->
        <Dialog
            class="w-260 mt-0 md:-mt-40 xl:-mt-40"
            v-model:visible="showDialogAprobacion"
            modal
            :draggable="!isSubmitting"
            :closable="!isSubmitting"
            :dismissableMask="!isSubmitting"
            :closeOnEscape="!isSubmitting"
            header="Confirmación de aprobación de gasto"
        >
            <div class="w-full overflow-hidden">
                <Form ref="formRef" v-slot="$form" class="grid grid-cols-12 gap-4">
                    <div class="col-span-12 md:col-span-12 xl:col-span-12 flex justify-start items-start">
                        <p class="text-lg font-normal text-surface-700">{{ itemSelected.request_number }}</p>
                        &#160;&#160;-&#160;&#160;
                        <p class="text-lg font-normal text-surface-400">{{ itemSelected.title }}</p>
                    </div>

                    <!-- Fecha Solicitud -->
                    <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Fecha Solicitud</label>
                    <div v-if="mostrarData" class="col-span-12 md:col-span-4">
                        <DatePicker
                            name="register_date"
                            :modelValue="itemSelected.register_date"
                            dateFormat="dd/mm/yy"
                            showIcon
                            disabled
                            showButtonBar
                            class="col-span-12 md:col-span-4 w-full"
                        />
                    </div>

                    <!-- Fecha requerida -->
                    <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Fecha requerida</label>
                    <div v-if="mostrarData" class="col-span-12 md:col-span-4">
                        <DatePicker
                            name="rendition_date"
                            :modelValue="itemSelected.rendition_date"
                            dateFormat="dd/mm/yy"
                            showIcon
                            disabled
                            showButtonBar
                            class="col-span-12 md:col-span-4 w-full"
                        />
                    </div>

                    <!-- Solicitante -->
                    <label class="col-span-12 md:col-span-2 flex items-center">Solicitante</label>
                    <InputText
                        name="solicitante"
                        :modelValue="itemSelected?.usuario_owner?.username ?? ''"
                        disabled
                        class="col-span-12 md:col-span-4"
                    />

                    <!-- Importe solicitado -->
                    <label class="col-span-12 md:col-span-2 flex items-center">Importe solicitado</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputGroup class="col-span-12 md:col-span-4 flex items-center space-x-2">
                            <InputNumber
                                name="amount"
                                disabled
                                :modelValue="itemSelected.amount"
                                :useGrouping="false"
                                :minFractionDigits="2"
                                :maxFractionDigits="2"
                                class="flex-1 !w-25"
                            />
                            <Select
                                name="currency_type"
                                disabled
                                :modelValue="itemSelected.currency_type_id"
                                :options="listMoneda"
                                optionLabel="curr_code"
                                optionValue="id"
                            />
                        </InputGroup>
                    </div>

                    <!-- Beneficiario (solo mostrar) -->
                    <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Beneficiario</label>
                    <InputText
                        v-if="mostrarData"
                        name="beneficiario"
                        :modelValue="String(itemSelected?.asigned_to ?? '')"
                        disabled
                        class="col-span-12 md:col-span-4"
                    />

                    <!-- Cuenta bancaria (solo mostrar) -->
                    <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Cuenta bancaria</label>
                    <InputText
                        v-if="mostrarData"
                        name="cuenta_bancaria"
                        :modelValue="String(itemSelected?.asigned_to?.bank_account ?? '')"
                        disabled
                        class="col-span-12 md:col-span-4"
                    />

                    <div v-if="mostrarData" class="col-span-12 md:col-span-12">
                        <label class="flex items-center max-h-[40px] pt-8 text-surface-500 font-semibold pb-4">
                            Gasto reembolsable</label
                        >
                        <hr class="!p-2 !m-0 rounded-md border border-b-0 border-l-0 border-r-0 border-surface-200" />
                    </div>

                    <!-- Cliente -->
                    <label v-if="mostrarData" for="client_id" class="col-span-12 md:col-span-2 flex items-center">Cliente</label>
                    <Select
                        v-if="mostrarData"
                        :modelValue="itemSelected.project_id"
                        :options="projectList"
                        optionLabel="customer_name"
                        placeholder="-- Sin seleccionar --"
                        dropdown
                        disabled
                        display="chip"
                        class="col-span-12 md:col-span-4 w-full"
                    />

                    <!-- Asunto -->
                    <label v-if="mostrarData" for="project_id" class="col-span-12 md:col-span-2 flex items-center">Asunto</label>
                    <Select
                        v-if="mostrarData"
                        :modelValue="itemSelected.project_id"
                        :options="projectList"
                        optionLabel="Name"
                        optionValue="Code"
                        placeholder="-- Seleccionar --"
                        class="col-span-12 md:col-span-4"
                        disabled
                    />

                    <!-- Responsable -->
                    <label v-if="mostrarData" for="responsible" class="col-span-12 md:col-span-2 flex items-center">Responsable</label>
                    <InputText
                        v-if="mostrarData"
                        id="responsible"
                        :modelValue="String(itemSelected?.responsible ?? '')"
                        class="col-span-12 md:col-span-10"
                        disabled
                    />

                    <!-- Observaciones -->
                    <label for="descripcion" class="col-span-12 md:col-span-2 flex items-center">Observaciones</label>
                    <div class="col-span-12 md:col-span-10 pb-2 md:pb-0 mr-2">
                        <Textarea
                            rows="4"
                            v-model="observacion"
                            class="w-full"
                            placeholder="Ingrese alguna observación, si corresponde."
                            :auto-resize="true"
                        />
                        <Message v-if="errorContains" severity="error" size="small" variant="simple">
                            {{ errorContainsMessage }}
                        </Message>
                    </div>
                </Form>
            </div>

            <template #footer>
                <div class="flex sm:flex-row justify-end gap-4">
                    <!-- Radio Buttons -->
                    <!--  <div class="flex gap-6">
            <div class="flex items-center gap-2">
              <RadioButton inputId="aprobar" name="estado" value="completed" v-model="estadoSeleccionado" />
              <label for="aprobar">Aprobar</label>
            </div>

            <div class="flex items-center gap-2">
              <RadioButton inputId="observar" name="estado" value="observed" v-model="estadoSeleccionado" />
              <label for="observar">Observar</label>
            </div>
          </div> -->
                    <!-- Overlay de carga -->
                    <div v-if="isProcessing" class="fixed inset-0 bg-black/20 flex items-center justify-center z-50">
                        <div class="bg-white p-6 rounded-lg shadow-xl flex flex-col items-center gap-4">
                            <ProgressSpinner
                                :style="{ width: '50px', height: '50px' }"
                                strokeWidth="4"
                                :class="spinnerColor"
                                animationDuration=".8s"
                            />
                            <div class="text-center">
                                <p class="font-semibold">{{ processingTitle }}</p>
                                <p class="text-sm text-gray-600">{{ processingMessage }}</p>
                                <small class="text-gray-500">{{ elapsedTime }}s</small>
                            </div>
                        </div>
                    </div>
                    <div class="flex gap-3">
                        <!--         <Button label="Cancelar" icon="pi pi-times" @click="showDialogAprobacion = false" />
            <Button label="Rechazar" icon="pi pi-times-circle" severity="danger" @click="confirmAprove(false)" />
            <Button label="Aceptar" icon="pi pi-check-circle" severity="primary" @click="confirmAprove()" />-->

                        <!-- <Button title="Aceptar" label="Aceptar" icon="pi pi-check-circle" severity="primary"
              class="!px-5 !py-2.5 !rounded-lg" @click="confirmAprove(true)" :disabled="isSubmitting"
              :loading="isSubmitting && pendingAction === 'approve'" /> -->
                        <Button
                            label="Observar"
                            icon="pi pi-exclamation-circle"
                            severity="prymary"
                            @click="confirmAprove(false, 'observed')"
                            :disabled="isProcessing"
                            class="min-w-[100px]"
                        />

                        <Button
                            label="Aprobar"
                            icon="pi pi-check"
                            severity="prymary"
                            @click="confirmAprove(true, 'completed')"
                            :disabled="isProcessing"
                            class="min-w-[100px]"
                        />
                    </div>
                </div>
                <!--   <div class="flex sm:flex-row justify-end gap-4">
          <Button title="Cancelar" label="Cancelar" icon="pi pi-times" variant="text" severity="danger"
            class="!px-4 !py-2 !rounded-lg" @click="showDialogAprobacion = false" :disabled="isSubmitting" />
          <Button title="Rechazar" variant="outlined" label="Rechazar" icon="pi pi-times-circle" severity="danger"
            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200)"
            @click="confirmAprove(false)" :disabled="isSubmitting"
            :loading="isSubmitting && pendingAction === 'reject'" />
          <Button title="Realizar Pago" label="Realizar Pago" icon="pi pi-check-circle" severity="primary"
            class="!px-5 !py-2.5 !rounded-lg" @click="confirmAprove(true)" :disabled="isSubmitting"
            :loading="isSubmitting && pendingAction === 'approve'" />
        </div> -->
            </template>
        </Dialog>
    </div>
</template>

<script setup>
import utils from '@/utils/utils';
import utilsSla from '@/utils/flujosla.js';

import { onMounted, ref, computed, onUnmounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';

/* import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import InputText from 'primevue/inputtext';
import InputNumber from 'primevue/inputnumber';
import Textarea from 'primevue/textarea';
import DatePicker from 'primevue/datepicker';
import Select from 'primevue/select'; */

import { useToast } from 'primevue/usetoast';
import CurrencyService from '@/modules/adm/services/CurrencyService';
import DisbursementServices from '../services/DisbursementServices.js';

import { addComentarioToSolicitud, updateStatusRequest } from '@/modules/gastos/services/ProcesosService';

const user = JSON.parse(localStorage.getItem('app-user-info'));
const router = useRouter();
const route = useRoute();
const toast = useToast();

const isSubmitting = ref(false); // bloquea el diálogo y botones
const pendingAction = ref(null); // 'approve' | 'reject' | null

const mostrarData = ref(false);
const itemSelected = ref({});
const showDialogAprobacion = ref(false);

const observacion = ref('');
const errorContains = ref(false);
const errorContainsMessage = ref('');

const listMoneda = ref([]);
const reglasIndex = ref({});
const excluirFinesDeSemana = ref(true);
const isSystemUser = ref(user.id === 1);
const estadoSeleccionado = ref(null);
const props = defineProps({
    history: { type: Boolean, default: false },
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
    history: { type: Boolean, default: false },
    tipoGastoSeleccionado: String,
    accounts: { type: Array, default: () => [] }
});

const emit = defineEmits(['clear-filters', 'lazy-load', 'change-account', 'accion-ejecutada']);

function forwardLazy(e) {
    // Normaliza el payload que espera el padre
    const normalized = {
        rows: e?.rows ?? props.rows ?? 10,
        first: e?.first ?? props.first ?? 0,
        sortField: e?.sortField ?? props.sortField ?? 'id',
        sortOrder: e?.sortOrder ?? props.sortOrder ?? 1,
        filters: e?.filters ?? props.filters ?? { global: { value: '', matchMode: 'contains' } }
    };
    emit('lazy-load', normalized);
}

onMounted(async () => {
    reglasIndex.value = utilsSla.buildRulesIndex(props.listEstadosFlujo);

    errorContains.value = false;
    errorContainsMessage.value = '';
    await loadCurrency();
});

/* ====== filtro por tipo ====== */
const filteredProcessList = computed(() => (props.processList || []).filter((it) => it.expense_type === props.tipoGastoSeleccionado));

function editRequest(data) {
    const baseRoute = {
        name: 'registro-gasto',
        params: {
            tipo: props.tableId === 'reembolsables' ? 'gasto-cliente' : 'gasto-interno',
            id: data.id
        }
    };

    // Si está en histórico, enviamos tab=1; si no, tab=0
    router.push({
        ...baseRoute,
        query: {
            from: 'gasto-desembolso',
            tab: props.history ? '2' : '0',
            history:utils.encodeQuery(props.history ? '0':'1')
        }
    });
}

function formatearFecha(raw) {
  if (raw == null || raw === '') return '';

  let d;

  if (raw instanceof Date) {
    d = raw;
  } else if (typeof raw === 'number') {
    d = new Date(raw);
  } else if (typeof raw === 'string') {
    const s = raw.trim();
    if (!s) return '';

    // Si viene en "YYYY-MM-DD" o "YYYY-MM-DDTHH:mm:ss..." -> parse seguro en local/UTC según Z
    const isoLike = /^\d{4}-\d{2}-\d{2}(?:[T\s].*)?$/.test(s);
    d = isoLike ? new Date(s) : new Date(s);
  } else {
    return '';
  }

  if (!(d instanceof Date) || Number.isNaN(d.getTime())) return '';

  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const mm = String(d.getMinutes()).padStart(2, '0');

  return `${dd}/${m}/${y} ${hh}:${mm}`;
}


/* ====== cuentas (Select v4) ====== */
const makeLabel = (c) =>
    `${(c?.bank_name ?? '').trim()} • ${c?.account_number}${c?.currency_type?.curr_code ? ` (${c.currency_type.curr_code})` : ''}`;

const accountsByBU = computed(() => {
    const map = {};
    for (const c of props.accounts || []) {
        if (c?.status && c.status !== 'A') continue;
        const key = String(c?.business_unit_id ?? '');
        if (!key) continue;
        (map[key] ||= []).push({
            id: String(c.id),
            label: makeLabel(c),
            currency_type_id: c?.currency_type_id != null ? String(c.currency_type_id) : null
        });
    }
    return map;
});

function getAccountOptions(row) {
    const bu = String(row?.business_unit_id ?? row?.business_unit?.id ?? '');
    let opts = accountsByBU.value[bu] || [];
    const curr = row?.currency_type_id ?? row?.currency_type?.id;
    if (curr != null) {
        const cs = String(curr);
        opts = opts.filter((o) => !o.currency_type_id || o.currency_type_id === cs);
    }
    const sel = row?.bank_account_id != null ? String(row.bank_account_id) : null;
    if (sel && !opts.some((o) => o.id === sel)) {
        const found = (props.accounts || []).find((a) => String(a.id) === sel);
        if (found) opts = [{ id: String(found.id), label: makeLabel(found) }, ...opts];
    }
    return opts;
}

function onBankAccountChange(row, value) {
    if (isNaN(value) || value == null || value === '') return;
    if (!row?.id) return;
    row.bank_account_id = Number(value);
    emit('change-account', { row, bank_account_id: Number(value) });
}

/* ====== diálogo ====== */
function openDialog(item) {
    itemSelected.value = item;
    showDialogAprobacion.value = true;
}

const isProcessing = ref(false);
const currentAction = ref('');
const lastAction = ref('');
const startTime = ref(null);
const elapsedTime = ref(0);
let timer = null;
const processingTitle = computed(() => {
    return (
        {
            aprobar: 'Aprobando solicitud',
            observar: 'Agregando observaciones',
            rechazar: 'Rechazando solicitud'
        }[currentAction.value] || 'Procesando'
    );
});

const processingMessage = computed(() => {
    return (
        {
            aprobar: 'Validando y aprobando la solicitud...',
            observar: 'Redactando observaciones detalladas...',
            rechazar: 'Verificando motivos de rechazo...'
        }[currentAction.value] || 'Por favor espere'
    );
});

const spinnerColor = computed(() => {
    return {
        aprobar: 'text-green-500',
        observar: 'text-yellow-500',
        rechazar: 'text-red-500'
    }[currentAction.value];
});

async function confirmAprove(aprobado, action = '') {
    currentAction.value = action;
    isProcessing.value = true;
    startTime.value = Date.now();
    elapsedTime.value = 0;
    timer = setInterval(() => {
        elapsedTime.value = Math.floor((Date.now() - startTime.value) / 1000);
    }, 1000);
    /*  if (isSubmitting.value) return; // evita doble click
    isSubmitting.value = true;
    pendingAction.value = aprobado ? 'approve' : 'rejected'; */

    try {
        if (observacion.value?.trim()) {
            await addComentarioToSolicitud(itemSelected.value.id, observacion.value);
        }
        const payload = {
            obs: observacion.value
        };

        await updateStatusRequest(itemSelected.value.id, action, payload, user.username);

        // Mantengo tu lógica original: crear desembolso siempre.
        // Si quieres que sea SOLO cuando se aprueba, envuélvelo con:
      if (aprobado) {
        const requestData = {
          expense_request_id: itemSelected.value.id,
          expense_type: itemSelected.value.expense_type,
          subflow_state_id: 1,
          bank_payment: false,
          status: 'A',
          user_created: user.username,
          usuario_asignado_id: itemSelected.value.usuario_asignado_id
        };
        await DisbursementServices.create(requestData);
      }


        const mensajePorAccion = {
            completed: 'La solicitud fue aprobada exitosamente.',
            observed: 'La solicitud fue observada. Revise los comentarios ingresados.'
        };
        lastAction.value = action;
        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: mensajePorAccion[action],
            life: 3500
        });

        observacion.value = '';

        // refresca tabla
        emit('lazy-load', {
            rows: 5,
            first: 0,
            totalRecords: 0,
            sortField: null,
            sortOrder: null,
            filters: props.filters
        });

        emit('accion-ejecutada');

        // ahora sí, cerrar el diálogo
        showDialogAprobacion.value = false;
        estadoSeleccionado.value = null;
    } catch (error) {
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: error?.message || 'Ocurrió un error inesperado.',
            life: 3500
        });
    } finally {
        isProcessing.value = false;
        currentAction.value = '';
        clearInterval(timer);
    }
}
onUnmounted(() => {
    if (timer) clearInterval(timer);
});

/* ====== datos auxiliares ====== */
const projectList = ref([]); // si corresponde
const loadCurrency = async () => {
    try {
        listMoneda.value = await CurrencyService.getAll();
    } catch (err) {
        toast.add({ severity: 'error', summary: 'ERROR', detail: 'No se pudo cargar monedas.', life: 3000 });
    }
};

function colPlazoEstado(row) {
    const due = utilsSla.computePlazoDate(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
    return utilsSla.formatDMYHM(due);
}

function getFlowStateDisplay(row) {
    return utilsSla.getFlowStateDisplay(row);
}

function colCumplimientoClass(row) {
    return utilsSla.cumplimientoClass(colCumplimientoEstado(row));
}

function colCumplimientoEstado(row) {
    return utilsSla.computeCumplimiento(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
}
</script>
<style scoped>
.blue {
    color: blue;
    /* Color verde para 'Pagado' */
}

.red {
    color: red;
    /* Color rojo para 'No Pagado' */
}
</style>
