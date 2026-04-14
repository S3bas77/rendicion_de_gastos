<template>
  <DataTable dataKey="id" :value="processList" :loading="loading" lazy :ref="tableId" :paginator="true" :rows="rows"
    :first="first" :totalRecords="totalRecords" :filters="filters" :sortField="sortField" :sortOrder="sortOrder"
    responsiveLayout="stack" :rowHover="true" :rowsPerPageOptions="[5, 10, 20, 50]"
    paginatorTemplate="RowsPerPageDropdown CurrentPageReport PrevPageLink NextPageLink"
    currentPageReportTemplate="Mostrando {first} a {last} de {totalRecords} solicitudes" scrollable
    scroll-height="calc(100vh - 125px)" @page="forwardLazy" @sort="forwardLazy" @filter="forwardLazy">
    <template #header>
      <div class="w-full">
        <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
      </div>
    </template>

    <Column field="request_number" header="ID Sol." sortable class="min-w-42" />

    <Column field="register_date" header="Fecha Sol." sortable class="min-w-40">
      <template #body="{ data }">{{ fmtRegDate(data) }}</template>
    </Column>

    <Column field="title" header="Concepto del gasto" sortable class="min-w-80">
      <template #body="{ data }">
        <span>{{ utils.solicitudValue(data) }}</span>
      </template>
    </Column>

    <!-- Mora Gastos (depende de client) -->
    <Column v-if="showColDiasAtraso" field="client.cfg_mora_limit_amount" header="Mora Gastos" sortable
      class="min-w-40">
      <template #body="{ data }">
        <span v-if="pickClient(data)?.cfg_mora_limit_amount != null" :class="Number(pickClient(data).cfg_mora_limit_amount) > limite_monto_gasto_cliente_bs
            ? 'text-red-600 font-semibold'
            : 'text-green-600 font-semibold'
          ">
          Bs.
          {{
            Number(pickClient(data).cfg_mora_limit_amount).toLocaleString('es-BO', {
              minimumFractionDigits: 2,
              maximumFractionDigits: 2
            })
          }}
        </span>
        <span v-else class="text-surface-400">—</span>
      </template>
    </Column>

    <!-- Mora Gastos (depende de client) -->
    <Column v-if="showColDiasAtraso" field="client.cfg_mora_limit_days" header="Días atraso" sortable class="min-w-32">
      <template #body="{ data }">
        <span v-if="pickClient(data)?.cfg_mora_limit_days != null" :class="Number(pickClient(data).cfg_mora_limit_days) > Number(dias_mora_maxima_cliente)
            ? 'text-red-600 font-semibold'
            : 'text-green-600 font-semibold'
          ">
          {{
            Number(pickClient(data).cfg_mora_limit_days).toLocaleString('es-BO', {
              minimumFractionDigits: 0,
              maximumFractionDigits: 0
            })
          }}
          días
        </span>
        <span v-else class="text-surface-400">—</span>
      </template>
    </Column>

    <Column field="employee.full_name" header="Solicitante" sortable class="min-w-80" />

    <Column field="amount" header="Monto" sortable class="min-w-25">
      <template #body="{ data }">
        <span class="text-blue-500 font-semibold">
          {{ utils.formatNumber(data.amount) }}
        </span>
      </template>
    </Column>

    <Column header="Estado flujo" class="min-w-62">
      <template #body="{ data }">
        {{ getFlowStateDisplay(data) }}
      </template>
    </Column>

    <Column header="Plazo Aprobación" class="min-w-62">
      <template #body="{ data }">{{ colPlazoEstado(data) }}</template>
    </Column>

    <Column header="Cumplimiento Aprobaciones" class="min-w-62">
      <template #body="{ data }">
        <span :class="colCumplimientoClass(data)">{{ colCumplimientoEstado(data) }}</span>
      </template>
    </Column>

    <Column frozen align-frozen="right" :exportable="false" header="" class="min-w-35">
      <template #body="{ data }">
        <Button v-if="!props.history && !isSystemUser" class="shadow !rounded-2xl mr-2" icon="pi pi-check-circle"
          variant="text" size="small" severity="success" @click="openDialog(data)" v-tooltip="'Aprobar'" />

        <Button class="shadow !rounded-2xl" icon="pi pi-book" variant="text" size="small" @click="editRequest(data)"
          :v-tooltip="props.history ? 'Ver detalle (solo lectura)' : 'Visualizar'" />
      </template>
    </Column>
  </DataTable>

  <Dialog v-if="!props.history" class="w-260 mt-0 md:-mt-40 xl:-mt-40" v-model:visible="showDialogAprobacion" modal
    :draggable="!isSubmitting" :closable="!isSubmitting" :dismissableMask="!isSubmitting" :closeOnEscape="!isSubmitting"
    header="Confirmación de aprobación de gasto">
    <div class="w-full overflow-hidden">
      <Form ref="formRef" v-slot="$form" class="grid grid-cols-12 gap-4">
        <div class="col-span-12 md:col-span-12 xl:col-span-12 flex justify-start items-start">
          <p class="text-lg font-normal text-surface-700">{{ itemSelected.request_number }}</p>
          &#160;&#160;-&#160;&#160;
          <p class="text-lg font-normal text-surface-400">{{ itemSelected.title }}</p>
        </div>

        <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Fecha Solicitud</label>
        <div v-if="mostrarData" class="col-span-12 md:col-span-4">
          <DatePicker name="register_date" v-model="itemSelected.register_date" dateFormat="dd/mm/yy" showIcon disabled
            showButtonBar class="col-span-12 md:col-span-4 w-full" />
        </div>

        <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Fecha requerida</label>
        <div v-if="mostrarData" class="col-span-12 md:col-span-4">
          <DatePicker name="rendition_date" v-model="itemSelected.rendition_date" dateFormat="dd/mm/yy" showIcon
            disabled showButtonBar class="col-span-12 md:col-span-4 w-full" />
        </div>

        <label class="col-span-12 md:col-span-2 flex items-center">Solicitante</label>
        <InputText name="solicitante" v-model="itemSelected.usuario_owner.username" disabled
          class="col-span-12 md:col-span-4" />

        <label class="col-span-12 md:col-span-2 flex items-center">Importe solicitado</label>
        <div class="col-span-12 md:col-span-4">
          <InputGroup class="col-span-12 md:col-span-4 flex items-center space-x-2">
            <InputNumber name="amount" disabled v-model="itemSelected.amount" :useGrouping="false"
              :minFractionDigits="2" :maxFractionDigits="2" class="flex-1 !w-25" />
            <Select name="currency_type" disabled v-model="itemSelected.currency_type_id" :options="listMoneda"
              optionLabel="curr_code" optionValue="id" />
          </InputGroup>
        </div>

        <div class="col-span-12 md:col-span-12">
          <label class="flex items-center max-h-[40px] pt-8 text-surface-500 font-semibold pb-4"> Comentario</label>
          <Textarea rows="4" v-model="observacion" class="w-full"
            placeholder="Ingrese alguna observación, si corresponde." :auto-resize="true" />
          <Message v-if="errorContains" severity="error" size="small" variant="simple">
            {{ errorContainsMessage }}
          </Message>
        </div>
      </Form>
    </div>

    <template #footer>
      <div class="flex sm:flex-row justify-end gap-4">

        <!-- Radio Buttons -->
        <!--   <div class="flex gap-6">
          <div class="flex items-center gap-2">
            <RadioButton inputId="aprobar" name="estado" value="completed" v-model="estadoSeleccionado" />
            <label for="aprobar">Aprobar</label>
          </div>

          <div class="flex items-center gap-2">
            <RadioButton inputId="observar" name="estado" value="observed" v-model="estadoSeleccionado" />
            <label for="observar">Observar</label>
          </div>

          <div class="flex items-center gap-2">
            <RadioButton inputId="rechazar" name="estado" value="rejected" v-model="estadoSeleccionado" />
            <label for="rechazar">Rechazar</label>
          </div>
        </div> -->
        <div class="flex gap-3">
          <!--             <Button label="Cancelar" icon="pi pi-times" @click="showDialogAprobacion = false" />
            <Button label="Rechazar" icon="pi pi-times-circle" severity="danger" @click="confirmAprove(false)" /> -->
          <div class="flex flex-column gap-4">
            <!-- Overlay de carga -->
            <div v-if="isProcessing" class="fixed inset-0 bg-black/20 flex items-center justify-center z-50">
              <div class="bg-white p-6 rounded-lg shadow-xl flex flex-col items-center gap-4">
                <ProgressSpinner :style="{ width: '50px', height: '50px' }" strokeWidth="4" :class="spinnerColor"
                  animationDuration=".8s" />
                <div class="text-center">
                  <p class="font-semibold">{{ processingTitle }}</p>
                  <p class="text-sm text-gray-600">{{ processingMessage }}</p>
                  <small class="text-gray-500">{{ elapsedTime }}s</small>
                </div>
              </div>
            </div>
            <!--  <Button label="Aceptar" icon="pi pi-check-circle" severity="primary" @click="confirmAprove(true,'')"
              :disabled="isSubmitting" :loading="isSubmitting && pendingAction === 'approve'" /> -->

            <Button label="Cancelar" icon="pi pi-times-circle" variant="text" severity="danger" outlined
              @click="showDialogAprobacion = false"
              class="!px-4 !py-2 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block" />

            <!-- Grupo de acciones principales -->
            <div class="flex gap-2 flex-1 justify-content-end">
              <Button label="Rechazar" icon="pi pi-ban" severity="prymary" @click="confirmAprove(true, 'rejected')"
                :disabled="isProcessing" class="min-w-[100px]" />

              <Button label="Observar" icon="pi pi-exclamation-circle" severity="prymary"
                @click="confirmAprove(true, 'observed')" :disabled="isProcessing" class="min-w-[100px]" />

              <Button label="Aprobar" icon="pi pi-check" severity="prymary" @click="confirmAprove(true, 'completed')"
                :disabled="isProcessing" class="min-w-[100px]" />
            </div>
          </div>
        </div>
      </div>
    </template>
  </Dialog>
</template>

<script setup>
import utils from '@/utils/utils';
import utilsSla from '@/utils/flujosla.js';

import { ref, onMounted, computed, onUnmounted } from 'vue';
import { useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';

import CurrencyService from '@/modules/adm/services/CurrencyService';
import ParametrosService from '@/modules/adm/services/ParametrosService';

import { addComentarioToSolicitud, updateStatusRequest } from '@/modules/gastos/services/ProcesosService';
import Badge from 'primevue/badge';
const user = JSON.parse(localStorage.getItem('app-user-info'));

const router = useRouter();
const toast = useToast();

const isSubmitting = ref(false); // bloquea UI del diálogo
const pendingAction = ref(null); // 'approve' | 'reject' | null

const reglasIndex = ref({});
const excluirFinesDeSemana = ref(true);

const mostrarData = ref(false);
const itemSelected = ref({});
const showDialogAprobacion = ref(false);

const observacion = ref('');
const errorContains = ref(false);
const errorContainsMessage = ref('');

const listMoneda = ref([]);
const projectList = ref([]); // (si lo usas más adelante)

const limite_monto_gasto_cliente_bs = ref(0);
const dias_mora_maxima_cliente = ref(0);
const isSystemUser = ref(user.id === 1);
const estadoSeleccionado = ref(null);

// Props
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
  history: { type: Boolean, default: false }
});

const showColDiasAtraso = computed(() => {
  // Si la tabla es explícitamente de reembolsables, muéstrala.
  if (props.tableId === 'reembolsables') return true;
  // Si hay mezcla, muéstrala solo si existe al menos una fila reembolsable.
  return Array.isArray(props.processList) ? props.processList.some((r) => r?.expense_type === 'Reembolsable') : false;
});

// Emits
const emit = defineEmits(['clear-filters', 'lazy-load', 'accion-ejecutada']);

function forwardLazy(e) {
  const normalized = {
    rows: e?.rows ?? props.rows ?? 10,
    first: e?.first ?? props.first ?? 0,
    sortField: e?.sortField ?? props.sortField ?? 'id',
    sortOrder: e?.sortOrder ?? props.sortOrder ?? 1,
    filters: e?.filters ?? props.filters ?? { global: { value: '', matchMode: 'contains' } }
  };
  emit('lazy-load', normalized);
}

/** ========= Helpers de eventos / fechas (clave) ========= **/
function pickLatestEvent(row) {
  if (row?.ExpenseRequestEvent) return row.ExpenseRequestEvent;

  const arr = row?.ExpenseRequestEvents || row?.expenseRequestEvents;
  if (Array.isArray(arr) && arr.length) {
    const norm = arr
      .filter(Boolean)
      .slice()
      .sort((a, b) => {
        const da = new Date(a.created_date ?? a.end_date ?? a.start_date ?? 0).getTime();
        const db = new Date(b.created_date ?? b.end_date ?? b.start_date ?? 0).getTime();
        if (!isNaN(da) && !isNaN(db)) return da - db;
        return (a.id ?? 0) - (b.id ?? 0);
      });
    return norm[norm.length - 1];
  }
  return null;
}

function pickClient(row) {
  return row?.client || row?.Client || row?.cliente || null;
}

function isZeroDate(v) {
  return v && String(v).startsWith('0001-01-01');
}

function fmtDateMaybe(v) {
  if (!v || isZeroDate(v)) return '—';
  const d = new Date(v);
  return isNaN(d) ? '—' : utils.formatDateMinutes(d);
}

function fmtRegDate(row) {
  return fmtDateMaybe(row?.register_date ?? row?.date_created);
}

function compliance(ev) {
  if (!ev) return '—';
  if (ev.compliance_status) return ev.compliance_status; // backend ya lo trae
  return utils.getDelayDays(ev.deadline_status) === 'Plazo Vencido' ? 'Plazo Vencido' : 'Plazo en Tiempo';
}

/** ========= Acciones ========= **/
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
  return {
    aprobar: 'Aprobando solicitud',
    observar: 'Agregando observaciones',
    rechazar: 'Rechazando solicitud'
  }[currentAction.value] || 'Procesando';
});

const processingMessage = computed(() => {
  return {
    aprobar: 'Validando y aprobando la solicitud...',
    observar: 'Redactando observaciones detalladas...',
    rechazar: 'Verificando motivos de rechazo...'
  }[currentAction.value] || 'Por favor espere';
});

const spinnerColor = computed(() => {
  return {
    aprobar: 'text-green-500',
    observar: 'text-yellow-500',
    rechazar: 'text-red-500'
  }[currentAction.value];
});

onUnmounted(() => {
  if (timer) clearInterval(timer);
});


async function confirmAprove(aprobado, action = '') {
  currentAction.value = action;
  isProcessing.value = true;
  startTime.value = Date.now();
  elapsedTime.value = 0;

  // Iniciar temporizador
  timer = setInterval(() => {
    elapsedTime.value = Math.floor((Date.now() - startTime.value) / 1000);
  }, 1000);
/*   if (isSubmitting.value) return;
  isSubmitting.value = true;
  pendingAction.value = aprobado ? 'approve' : 'reject'; */

  try {
    if (observacion.value && observacion.value.trim() !== '') {
      await addComentarioToSolicitud(itemSelected.value.id, observacion.value);
    }
    const payload = {
      obs: observacion.value
    };



    await updateStatusRequest(itemSelected.value.id, action, payload, user.username);

    const mensajePorAccion = {
      completed: "La solicitud fue aprobada exitosamente.",
      observed: "La solicitud fue observada. Revise los comentarios ingresados.",
      rejected: "La solicitud fue rechazada correctamente."
    };
  lastAction.value = action;
    toast.add({
      severity: 'success',
      summary: 'Operación exitosa',
      detail: mensajePorAccion[action],
      life: 3500
    });

    observacion.value = '';
    //estadoSeleccionado.value = null;
    // refresca tabla
    emit('lazy-load', { rows: 5, first: 0, totalRecords: 0, sortField: null, sortOrder: null });

    emit('accion-ejecutada');
    // ahora sí, cierra el diálogo
    showDialogAprobacion.value = false;
  } catch (error) {
    toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Ocurrió un error durante el proceso.',
      life: 3000
    });
  } finally {
    isProcessing.value = false;
    currentAction.value = '';
    clearInterval(timer);

/*       isSubmitting.value = false;
    pendingAction.value = null; */
  }
}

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
      from: 'gasto-aprobaciones',
      tab: props.history ? '1' : '0',
      history:utils.encodeQuery(props.history ? '0':'1')
    }
  });
}

/** ========= Cargar catálogos/params ========= **/
onMounted(async () => {
  reglasIndex.value = utilsSla.buildRulesIndex(props.listEstadosFlujo);

  try {
    const monedas = await CurrencyService.getAll();
    listMoneda.value = monedas;
  } catch {
    toast.add({ severity: 'error', summary: 'ERROR', detail: 'No se pudo cargar monedas.', life: 3000 });
  }
  try {
    const response = await ParametrosService.getByGroup('CONFIG_CLIENT');
    const limite = response.find((p) => p.codigo === 'limite_monto_gasto_cliente_bs');
    const dias = response.find((p) => p.codigo === 'dias_mora_maxima_cliente');
    limite_monto_gasto_cliente_bs.value = limite?.valor ?? 0;
    dias_mora_maxima_cliente.value = dias?.valor ?? 0;
  } catch {
    toast.add({ severity: 'error', summary: 'ERROR', detail: 'No se pudo cargar parámetros.', life: 3000 });
  }
});

function getFlowStateDisplay(row) {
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
