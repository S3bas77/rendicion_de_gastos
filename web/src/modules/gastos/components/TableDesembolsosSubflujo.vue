<!-- src/modules/gastos/components/TableDesembolsosSubflujo.vue -->
<template>
    <DataTable
        dataKey="id"
        :value="filteredProcessList"
        :loading="loading"
        v-model:selection="selecteds"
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
        @update:selection="onSelectionChange"
    >
        <template #header>
            <div class="w-full">
                <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
            </div>
        </template>

        <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />

        <Column field="expense_request.request_number" header="ID Sol." sortable class="min-w-42">
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type">
                    {{ data.expense_request.request_number }}
                </span>
            </template>
        </Column>

        <Column field="expense_request.register_date" header="Fecha Sol." sortable class="min-w-38">
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type">
                    {{ formatearFecha(data.expense_request.register_date) }}
                </span>
            </template>
        </Column>

        <Column field="expense_request.title" header="Concepto del gasto" sortable class="min-w-80">
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type">
                    {{ utils.solicitudValue(data.expense_request) }}
                </span>
            </template>
        </Column>

        <Column field="expense_request.beneficiary.name" header="Beneficiario" sortable class="min-w-60">
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type">
                    {{ data.expense_request.beneficiary?.name }}
                </span>
            </template>
        </Column>

        <Column field="expense_request.usuario_owner.username" header="Solicitante" sortable class="min-w-50">
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type">
                    {{ data.expense_request.usuario_owner?.nombre_completo }}
                </span>
            </template>
        </Column>

        <Column field="expense_request.amount" header="Monto" sortable>
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type">
                    {{
                        (data.expense_request.amount ?? 0).toLocaleString('es-BO', {
                            minimumFractionDigits: 2,
                            maximumFractionDigits: 2
                        })
                    }}
                </span>
            </template>
        </Column>

        <!-- Estado 1: cuentas -->
        <Column
            v-if="estado.id === 1"
            field="expense_request.bank_account_business.account_number"
            header="Cuenta Origen"
            sortable
            class="min-w-30"
        >
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type" class="w-full">
                    <Select
                        :modelValue="
                            data.expense_request.bank_account_id == null ? null : String(data.expense_request.bank_account_id)
                        "
                        :options="getAccountOptions(data)"
                        optionLabel="label"
                        optionValue="id"
                        placeholder="Selecciona cuenta"
                        class="w-full"
                        :showClear="true"
                        @update:modelValue="(val) => onBankAccountChange(data, val)"
                    />
                </span>
            </template>
        </Column>

        <Column
            v-if="estado.id === 1"
            field="expense_request.employee.associated_account"
            header="Cuenta Destino"
            sortable
            class="min-w-50"
        >
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado === data.expense_request.expense_type">
                    <!-- Si el owner y el beneficiario son el mismo (mismo sap_codigo_empleado) -->
                    <template
                        v-if="
                            data.expense_request.usuario_owner?.sap_codigo_empleado &&
                            data.expense_request.beneficiary?.code &&
                            data.expense_request.usuario_owner.sap_codigo_empleado === data.expense_request.beneficiary.code
                        "
                    >
                        {{ data.expense_request.employee?.bank_name }}
                        •
                        {{ data.expense_request.employee?.bank_account }}
                    </template>

                    <!-- Si el beneficiario es distinto al owner y existe objeto beneficiary -->
                    <template
                        v-else-if="data.expense_request.beneficiary?.bank_name || data.expense_request.beneficiary?.bank_account"
                    >
                        {{ data.expense_request.beneficiary.bank_name }}
                        •
                        {{ data.expense_request.beneficiary.bank_account }}
                    </template>

                    <!-- Fallback: por si no hubiera beneficiary, usa la cuenta del empleado -->
                    <template v-else>
                        {{ data.expense_request.employee?.bank_name }}
                        •
                        {{ data.expense_request.employee?.bank_account }}
                    </template>
                </span>
            </template>
        </Column>

        <!-- Estado 2: pago banco -->
        <Column
            v-if="estado.id === 2"
            field="bank_payment"
            header="Pago Banco"
            sortable
            class="min-w-30"
            :headerStyle="{ color: 'rgb(6,176,255)' }"
        >
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type" class="text-blue">
                    {{ data.bank_payment ? 'Pagado' : 'No Pagado' }}
                </span>
            </template>
        </Column>

        <Column
            v-if="estado.id === 2"
            field="bank_payment_date"
            header="F. Pago Banco"
            sortable
            class="min-w-30"
            :headerStyle="{ color: 'rgb(6,176,255)' }"
        >
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type" class="text-blue">
                    {{ formatearFecha(data.bank_payment_date) }}
                </span>
            </template>
        </Column>

        <!-- Estado 3: documento / asiento -->
        <Column
            v-if="estado.id === 3"
            field="payment_doc_number"
            header="Nro. Doc. Pago."
            sortable
            class="min-w-25"
            :headerStyle="{ color: 'red' }"
        >
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type" class="text-red">
                    {{ data.payment_doc_number }}
                </span>
            </template>
        </Column>

        <Column
            v-if="estado.id === 3"
            field="accounting_entry_number"
            header="Nro. Asiento"
            sortable
            class="min-w-25"
            :headerStyle="{ color: 'red' }"
        >
            <template #body="{ data }">
                <span v-if="tipoGastoSeleccionado == data.expense_request.expense_type" class="text-red">
                    {{ data.accounting_entry_number }}
                </span>
            </template>
        </Column>
    </DataTable>
</template>

<script setup>
import utils from '@/utils/utils';
import { ref, computed } from 'vue';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import Select from 'primevue/select';

const selecteds = ref([]);

const props = defineProps({
    tableId: String,
    processList: Array,
    loading: Boolean,
    rows: Number,
    first: Number,
    totalRecords: Number,
    filters: Object,
    sortField: String,
    sortOrder: Number,
    estado: Object,
    tipoGastoSeleccionado: String,
    // igual que en TableDesembolsos
    accounts: { type: Array, default: () => [] }
});

const filteredProcessList = computed(() => {
    selecteds.value = [];
    return (props.processList || []).filter((item) => item?.expense_request?.expense_type === props.tipoGastoSeleccionado);
});

function formatearFecha(fechaRaw) {
    if (!fechaRaw) return '—';
    const f = new Date(fechaRaw);
    if (isNaN(f)) return '—';
    const y = f.getFullYear();
    const m = String(f.getMonth() + 1).padStart(2, '0');
    const d = String(f.getDate()).padStart(2, '0');
    const hh = String(f.getHours()).padStart(2, '0');
    const mm = String(f.getMinutes()).padStart(2, '0');
    return `${d}/${m}/${y} ${hh}:${mm}`;
}

const emit = defineEmits(['lazy-load', 'update:selection', 'change-account']);

/* ====== cuentas (igual lógica que en TableDesembolsos, adaptada al subflujo) ====== */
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
    const req = row?.expense_request;
    const bu = String(req?.business_unit_id ?? req?.business_unit?.id ?? '');
    let opts = accountsByBU.value[bu] || [];

    const curr = req?.currency_type_id ?? req?.currency_type?.id;
    if (curr != null) {
        const cs = String(curr);
        opts = opts.filter((o) => !o.currency_type_id || o.currency_type_id === cs);
    }

    const sel = req?.bank_account_id != null ? String(req.bank_account_id) : null;
    if (sel && !opts.some((o) => o.id === sel)) {
        const found = (props.accounts || []).find((a) => String(a.id) === sel);
        if (found) {
            opts = [{ id: String(found.id), label: makeLabel(found) }, ...opts];
        }
    }

    return opts;
}

function onBankAccountChange(row, value) {
    if (value == null || value === '' || isNaN(value)) return;
    const req = row?.expense_request;
    if (!req?.id) return;

    req.bank_account_id = Number(value);

    // emitimos igual que la tabla principal: el padre puede reutilizar el mismo handler
    emit('change-account', {
        row: req,
        bank_account_id: Number(value)
    });
}

/* ====== eventos tabla ====== */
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

function onSelectionChange() {
    emit('update:selection', selecteds.value);
}
</script>

<style scoped>
.text-red {
    color: red;
}
.text-blue {
    color: rgb(6, 176, 255);
}
</style>
