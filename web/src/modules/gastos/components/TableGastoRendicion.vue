<template>
    <DataTable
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
    >
        <template #header>
            <div class="w-full">
                <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
            </div>
        </template>

        <Column field="request_number" header="ID Sol." sortable class="min-w-42"> </Column>

        <Column field="register_date" header="Fecha Sol." sortable class="min-w-40">
            <template #body="{ data }">
                {{ utils.formatDateMinutes(new Date(data.date_created)) }}
            </template>
        </Column>

        <Column header="Plazo Días" sortable class="min-w-40">
            <template #body="{ data }">
                <span
                    :class="
                        diasRestantes(data) !== '-' && Number(diasRestantes(data)) < 0
                            ? 'text-red-600 font-semibold'
                            : 'text-green-600 font-semibold'
                    "
                >
                    {{ diasRestantes(data) }}
                </span>
            </template>
        </Column>

        <Column :header="headerFechaRend" sortable class="min-w-40">
            <template #body="{ data }">
                {{ formatClientDue(data) }}
            </template>
        </Column>

        <Column field="title" header="Concepto del gasto" sortable class="min-w-80">
            <template #body="{ data }">
                <span>{{ utils.solicitudValue(data) }}</span>
            </template>
        </Column>

        <Column field="beneficiary.name" header="Beneficiario" sortable class="min-w-80">
            <template #body="{ data }">{{ data?.beneficiary?.name ?? '—' }}</template>
        </Column>

        <!--
        <Column header="Días Atraso" sortable class="min-w-40">
            <template #body="{ data }">
                <span
                    v-if="data?.client?.cfg_mora_limit_days != null"
                    :class="
                        Number(data.client.cfg_mora_limit_days) > dias_mora_maxima_cliente
                            ? 'text-red-600 font-semibold'
                            : 'text-green-600 font-semibold'
                    "
                >
                    {{ Number(data.client.cfg_mora_limit_days) }}
                    día{{ Number(data.client.cfg_mora_limit_days) === 1 ? '' : 's' }}
                </span>

                <span v-else class="text-surface-400">—</span>
            </template>
        </Column>
        -->

        <Column field="amount" header="Monto" sortable class="min-w-25">
            <template #body="{ data }">
                <span class="text-blue-500 font-semibold">
                    {{ utils.formatNumber(data.amount) }}
                </span>
            </template>
        </Column>

        <Column field="data.totals.rendido" header="Monto Rendido" sortable class="min-w-25">
            <template #body="{ data }">
                <span class="text-blue-500 font-semibold">
                    {{ utils.formatNumber(data.totals.rendido) }}
                </span>
            </template>
        </Column>

        <Column header="Estado Proceso" class="min-w-40">
            <template #body="{ data }">
                {{ getFlowStateDisplay(data) }}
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
                    @click="editRequest(data)"
                    v-tooltip="'Editar'"
                />
                <Button
                    v-else
                    class="shadow !rounded-2xl"
                    icon="pi pi-book"
                    variant="text"
                    severity="secondary"
                    @click="viewRequest(data)"
                    v-tooltip="'Visualizar'"
                />
            </template>
        </Column>
    </DataTable>

    <Dialog
        class="w-260 mt-0 md:-mt-40 xl:-mt-40"
        v-model:visible="showDialogAprobacion"
        modal
        :draggable="false"
        header="Confirmación de aprobación de gasto"
    >
        <div class="w-full overflow-hidden">
            <Form ref="formRef" v-slot="$form" class="grid grid-cols-12 gap-4">
                <!-- Titulo -->
                <div class="col-span-12 md:col-span-12 xl:col-span-12 flex justify-start items-start">
                    <p class="text-lg font-normal text-surface-700">{{ itemSelected.request_number }}</p>
                    &#160;&#160;-&#160;&#160;
                    <p class="text-lg font-normal text-surface-400">{{ itemSelected.title }}</p>
                </div>

                <!-- Fecha solicitud -->
                <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Fecha Solicitud</label>
                <div v-if="mostrarData" class="col-span-12 md:col-span-4">
                    <DatePicker
                        name="due_date"
                        v-model="itemSelected.register_date"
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
                        name="due_date"
                        v-model="itemSelected.rendition_date"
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
                    v-model="itemSelected.usuario_owner.username"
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
                            v-model="itemSelected.amount"
                            :useGrouping="false"
                            :minFractionDigits="2"
                            :maxFractionDigits="2"
                            class="flex-1 !w-25"
                        />

                        <Select
                            name="currency_type"
                            disabled
                            v-model="itemSelected.currency_type_id"
                            :options="listMoneda"
                            optionLabel="curr_code"
                            optionValue="id"
                        />
                    </InputGroup>
                </div>

                <!-- Beneficiario -->
                <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Beneficiario</label>
                <InputText
                    v-if="mostrarData"
                    name="beneficiario"
                    v-model="itemSelected.asigned_to"
                    disabled
                    class="col-span-12 md:col-span-4"
                />

                <!-- Cuenta bancaria -->
                <label v-if="mostrarData" class="col-span-12 md:col-span-2 flex items-center">Cuenta bancaria</label>
                <InputText
                    v-if="mostrarData"
                    name="beneficiario"
                    v-model="itemSelected.asigned_to.bank_account"
                    disabled
                    class="col-span-12 md:col-span-4"
                />

                <div v-if="mostrarData" class="col-span-12 md:col-span-12">
                    <label class="flex items-center max-h-[40px] pt-8 text-surface-500 font-semibold pb-4"> Gasto reembolsable </label>
                    <hr class="!p-2 !m-0 rounded-md border border-b-0 border-l-0 border-r-0 border-surface-200" />
                </div>

                <!-- Cliente -->
                <label v-if="mostrarData" for="client_id" class="col-span-12 md:col-span-2 flex items-center">Cliente</label>
                <Select
                    v-if="mostrarData"
                    v-model="itemSelected.project_id"
                    :options="projectList"
                    optionLabel="customer_name"
                    placeholder="-- Sin seleccionar --"
                    dropdown
                    disabled
                    display="chip"
                    class="col-span-12 md:col-span-4 w-full"
                />

                <!-- Proyecto / Asunto -->
                <label v-if="mostrarData" for="project_id" class="col-span-12 md:col-span-2 flex items-center">Asunto</label>
                <Select
                    v-if="mostrarData"
                    v-model="itemSelected.project_id"
                    :options="projectList"
                    optionLabel="Name"
                    optionValue="Code"
                    placeholder="-- Seleccionar --"
                    class="col-span-12 md:col-span-4"
                    disabled
                />

                <!-- Responsable -->
                <label v-if="mostrarData" for="responsible" class="col-span-12 md:col-span-2 flex items-center"> Responsable </label>
                <InputText
                    v-if="mostrarData"
                    id="responsible"
                    v-model="itemSelected.responsible"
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
            <div class="flex flex-.p-datatable-scrollable .p-datatable-frozen-column sm:flex-row justify-end gap-4">
                <Button
                    title="Cancelar"
                    label="Cancelar"
                    icon="pi pi-times"
                    variant="text"
                    severity="danger"
                    class="!px-4 !py-2 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    @click="showDialogAprobacion = false"
                />
                <Button
                    title="Observar"
                    label="Observar"
                    icon="pi pi-book"
                    severity="secondary"
                    class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    @click="Observar()"
                />
                <Button
                    title="Rechazar"
                    variant="outlined"
                    label="Rechazar"
                    icon="pi pi-times-circle"
                    severity="Danger"
                    class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200)"
                    @click="confirmAprove(false)"
                />
                <Button
                    title="Aprobar"
                    label="Aprobar"
                    icon="pi pi-check-circle"
                    severity="primary"
                    class="!px-5 !py-2.5 !rounded-lg"
                    @click="confirmAprove(true)"
                />
            </div>
        </template>
    </Dialog>
</template>

<script setup lang="ts">
// @ts-ignore
import utils from '@/utils/utils';
// @ts-ignore
import utilsSla from '@/utils/flujosla.js';

import { onMounted, ref, nextTick, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';

// @ts-ignore
import CurrencyService from '@/modules/adm/services/CurrencyService';
// @ts-ignore
import ParametrosService from '@/modules/adm/services/ParametrosService';

// @ts-ignore
import { addComentarioToSolicitud, updateStatusRequest } from '@/modules/gastos/services/ProcesosService';

// @ts-ignore
const user = JSON.parse(localStorage.getItem('app-user-info'));

const router = useRouter();
const toast = useToast();

const reglasIndex = ref({});
const excluirFinesDeSemana = ref(true);

const mostrarData = ref(false);
const itemSelected = ref<any>({});
const showDialogAprobacion = ref(false);

const observacion = ref('');
const errorContains = ref(false);
const errorContainsMessage = ref('');

const listMoneda = ref<any[]>([]);
const projectList = ref<any[]>([]);

const parametros = ref<any[]>([]);

const limite_monto_gasto_cliente_bs = ref(0);
const dias_mora_maxima_cliente = ref(0);
const plazo_dias_presentacion_rendicion = ref(0);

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
    taskNames: { type: Array, default: () => [] }
});

const headerFechaRend = computed(() => {
    if (props.tableId === 'reembolsables') {
        return 'F. Red. Cli.';
    }

    if (props.tableId === 'noReembolsables') {
        return 'F. Red. MB';
    }

    // Por defecto, lo mismo que antes
    return 'F. Red.MB';
});

const emit = defineEmits(['lazy-load', 'clear-filters', 'accion-ejecutada']);

onMounted(async () => {
    reglasIndex.value = utilsSla.buildRulesIndex(props.listEstadosFlujo);

    errorContains.value = false;
    errorContainsMessage.value = '';
    await loadCurrency();
    await loadParametros();
});

async function confirmAprove(aprobado: any) {
    if (observacion.value && observacion.value.trim() !== '') {
        await addComentarioToSolicitud(itemSelected.value.id, observacion.value);
    }

    showDialogAprobacion.value = false;

    const payload = {
        obs: observacion.value
    };
    await updateStatusRequest(itemSelected.value.id, aprobado ? 'completed' : 'observed', payload, user.username);
    toast.add({
        severity: 'success',
        summary: 'Operación exitosa.',
        detail: aprobado ? 'Se aprobo la solicitud exitosamente' : 'La solicitud ha sido rechazada.',
        life: 3500
    });

    emit('lazy-load', {
        rows: props.rows,
        first: props.first ?? 0,
        sortField: props.sortField,
        sortOrder: props.sortOrder,
        filters: props.filters
    });

    emit('accion-ejecutada');
}

function _isValidISO(iso: any) {
    if (!iso) return false;
    const d = new Date(iso);
    return !isNaN(d.getTime()) && d.getUTCFullYear() > 1900;
}

function viewRequest(data: any) {
    router.push({
        name: 'rendicion-gasto-cliente',
        params: {
            tipo: 'gasto-cliente',
            id: data.id,
            expenseType: props.tableId
        },
        query: {
            parentTipo: props.tipoVista,
            action: 'view-only',
            history: '1',
            tableId: props.tableId,
            taskNames: (props.taskNames || []).map((t: any) => String(t))
        }
    });
}

const clampDayToMonth = (year: number, month0: number, day: number) => {
    const lastDay = new Date(year, month0 + 1, 0).getDate();
    return Math.min(day, lastDay);
};

// Día de rendición configurado (cliente o employee, según la tabla)
const getCfgDiaMesRendition = (row: any): number => {
    let cfg = 0;

    if (props.tableId === 'reembolsables') {
        cfg = row?.client?.cfg_dia_mes_rendition ?? 0;
    } else if (props.tableId === 'noReembolsables') {
        // Ajusta esta ruta si tu backend devuelve el campo en otro objeto para employees
        cfg = row?.usuario_asignado?.employee?.cfg_dia_mes_rendition ?? 0;
    } else {
        cfg = row?.client?.cfg_dia_mes_rendition ?? row?.usuario_asignado?.employee?.cfg_dia_mes_rendition ?? 0;
    }

    const n = Number(cfg);
    return Number.isFinite(n) ? n : 0;
};

// Fecha de rendición MB (misma lógica para clientes y employees)
const getDueDate = (row: any): Date | null => {
    const cfgDay = getCfgDiaMesRendition(row);
    if (!cfgDay || cfgDay === 0) return null;

    const base = row?.register_date ? new Date(row.register_date) : row?.date_created ? new Date(row.date_created) : new Date();

    if (Number.isNaN(base.getTime())) return null;

    const y = base.getFullYear();
    const m = base.getMonth();
    const d = base.getDate();

    // Si aún no pasó el día configurado en este mes, usa este mes; si ya pasó, el siguiente.
    const targetMonth = d <= cfgDay ? m : m + 1;
    const targetYear = targetMonth > 11 ? y + 1 : y;
    const targetMonthNorm = (targetMonth + 12) % 12;

    const dayClamped = clampDayToMonth(targetYear, targetMonthNorm, cfgDay);
    const due = new Date(targetYear, targetMonthNorm, dayClamped, 23, 59, 59, 999);
    return due;
};

const getDeadlineDate = (row: any): Date | null => {
    // Intentamos primero desde el evento actual
    const raw =
        row?.ExpenseRequestEvent?.deadline_status ??
        row?.deadline_status ?? // por si en algún momento el backend lo sube al root
        null;

    if (!raw) return null;

    const d = new Date(raw);
    if (Number.isNaN(d.getTime())) return null;

    // Normalizamos a fecha (como ::date en Postgres)
    return new Date(d.getFullYear(), d.getMonth(), d.getDate());
};

const getLastEventForVista = (row: any) => {
    const events = row?.ExpenseRequestEvents;
    if (!Array.isArray(events) || events.length === 0) return null;

    // Normalizamos la lista de tareas válidas para ESTA vista
    const taskNamesNorm = (props.taskNames || []).map((t: any) => t?.toString().toLowerCase().trim()).filter((t: string) => !!t);

    let filtered = events;

    if (props.history && taskNamesNorm.length) {
        filtered = events.filter((ev: any) => {
            const name = (ev?.task_name ?? ev?.TaskName ?? '').toString().toLowerCase().trim();
            return taskNamesNorm.includes(name);
        });

        // Si no matcheó ninguna por nombre de tarea, caemos a todos los eventos
        if (!filtered.length) {
            filtered = events;
        }
    }

    // Ordenamos por "más nuevo primero"
    const sorted = [...filtered].sort((a: any, b: any) => {
        const aTime = new Date(a.end_date ?? a.created_at ?? a.created_date ?? a.date_created ?? 0).getTime() || Number(a.id ?? 0);

        const bTime = new Date(b.end_date ?? b.created_at ?? b.created_date ?? b.date_created ?? 0).getTime() || Number(b.id ?? 0);

        return bTime - aTime; // descendente
    });

    // Preferimos el primer evento que tenga datos de presentación
    for (const ev of sorted) {
        if (ev?.register_date_presentation_mb || ev?.plazo_dias != null) {
            return ev;
        }
    }

    // Si ninguno tiene esos campos, devolvemos el más nuevo igual
    return sorted[0];
};

const diasRestantes = (row: any) => {
    // HISTÓRICO: leemos del último evento de la vista (rendición/conciliación)
    if (props.history && Array.isArray(row?.ExpenseRequestEvents)) {
        const ev = getLastEventForVista(row);
        if (!ev || ev.plazo_dias == null) return '-';

        const n = Number(ev.plazo_dias);
        return Number.isFinite(n) ? n : ev.plazo_dias;
    }

    // ACTUAL: cálculo dinámico contra deadline_status
    const deadline = getDeadlineDate(row);
    if (!deadline) return '-';

    const today = new Date();
    const todayDate = new Date(today.getFullYear(), today.getMonth(), today.getDate());
    const msPerDay = 24 * 60 * 60 * 1000;
    const diff = (deadline.getTime() - todayDate.getTime()) / msPerDay;

    return Math.round(diff);
};

const formatClientDue = (row: any): string => {
    // HISTÓRICO: fecha de presentación desde el último evento relevante
    if (props.history && Array.isArray(row?.ExpenseRequestEvents)) {
        const ev = getLastEventForVista(row);
        const raw = ev?.register_date_presentation_mb;
        if (!raw) return '-';

        const d = new Date(raw);
        if (Number.isNaN(d.getTime())) return '-';

        if (typeof utils.formatDateMinutes === 'function') {
            return utils.formatDateMinutes(d);
        }
        return d.toLocaleString();
    }

    // ACTUAL: fecha esperada de rendición calculada por cfg_dia_mes_rendition
    const due = getDueDate(row);
    if (!due) return '-';

    if (typeof utils.formatDateMinutes === 'function') {
        return utils.formatDateMinutes(due);
    }
    return due.toLocaleString();
};

function Observar() {
    if (observacion.value.length < 10) {
        errorContains.value = true;
        errorContainsMessage.value = 'Debe ingresar un observacion de al menos 10 caracteres.';

        toast.add({
            severity: 'warn',
            summary: 'Advertencia.',
            detail: errorContainsMessage.value,
            life: 3500
        });
        return;
    }

    errorContains.value = false;
    errorContainsMessage.value = '';

    showDialogAprobacion.value = false;

    toast.add({
        severity: 'success',
        summary: 'Operación exitosa.',
        detail: 'La solicitud ha sido observada.',
        life: 3500
    });
}

async function loadCurrency() {
    try {
        const response = await CurrencyService.getAll();
        listMoneda.value = response;
    } catch (err) {
        toast.add({
            severity: 'error',
            summary: 'ERROR',
            detail: 'No se pudo carga monedas.',
            life: 3000
        });
    }
}

async function loadParametros() {
    try {
        const response = await ParametrosService.getByGroup('CONFIG_CLIENT');
        parametros.value = response;

        const limite = response.find((parametro: any) => parametro.codigo === 'limite_monto_gasto_cliente_bs');
        const dias = response.find((parametro: any) => parametro.codigo === 'dias_mora_maxima_cliente');
        const plazo = response.find((parametro: any) => parametro.codigo === 'plazo_dias_presentacion_rendicion');

        limite_monto_gasto_cliente_bs.value = limite?.valor ?? 0;
        dias_mora_maxima_cliente.value = dias?.valor ?? 0;
        plazo_dias_presentacion_rendicion.value = Number(plazo?.valor ?? 0);
    } catch (err) {
        console.log(err);
        toast.add({
            severity: 'error',
            summary: 'ERROR',
            detail: 'No se pudo cargar parámetros.',
            life: 3000
        });
    }
}

async function onPage(event: any) {
    // Se ejecuta al cambiar página o tamaño de página
    await nextTick();
    emit('lazy-load', event);
}

function editRequest(data: any) {
    router.push({
        name: 'rendicion-gasto-cliente',
        params: { tipo: 'gasto-cliente', id: data.id, expenseType: props.tableId },
        query: { parentTipo: props.tipoVista, action: 'view' ,history:utils.encodeQuery(props.history ? '0':'1')}
    });
}

function getFlowStateDisplay(row: any) {
    return utilsSla.getFlowStateDisplay(row);
}

function colPlazoEstado(row: any) {
    const due = utilsSla.computePlazoDate(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
    return utilsSla.formatDMYHM(due);
}

function colCumplimientoClass(row: any) {
    return utilsSla.cumplimientoClass(colCumplimientoEstado(row));
}

function colCumplimientoEstado(row: any) {
    return utilsSla.computeCumplimiento(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
}
</script>
