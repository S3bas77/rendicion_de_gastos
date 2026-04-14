<template>
    <DataTable
        dataKey="id"
        :value="processList"
        :loading="loading"
        lazy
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
        @lazyLoad="$emit('lazy-load', $event)"
    >
        <template #header>
            <div class="w-full">
                <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
            </div>
        </template>

        <!-- ID -->
        <Column field="request_number" header="ID" sortable class="min-w-42" />

        <!-- Fecha -->
        <Column field="respaldo_fecha" header="Fecha" sortable class="min-w-38">
            <template #body="{ data }">
                {{ fmtDate(data.respaldo_fecha ?? data.register_date) }}
            </template>
        </Column>

        <!-- Concepto -->
        <Column field="respaldo_concepto" header="Concepto" sortable class="min-w-60" />

        <!-- Proveedor -->
        <Column header="Proveedor" class="min-w-60" sortable>
            <template #body="{ data }">
                {{ data.proveedor?.supplier_name ?? data.proveedor_name ?? '-' }}
            </template>
        </Column>

        <!-- NIT / N. Recibo / N. Transacción (según tipo) -->
        <Column field="nit" header="NIT" sortable class="min-w-40" :hidden="tipoList !== 'con-factura'" />
        <Column field="respaldo_numero_recibo" header="N. Recibo" sortable class="min-w-40" :hidden="tipoList !== 'sin-factura'" />
        <Column
            field="respaldo_numero_transaccion"
            header="N. Transacción"
            sortable
            class="min-w-40"
            :hidden="tipoList !== 'deposito-transferencia'"
        />

        <!-- Importe -->
        <Column field="respaldo_importe" header="Importe" sortable class="min-w-48">
            <template #body="{ data }">
                {{ fmtMoney(data.respaldo_importe) }}
            </template>
        </Column>

        <!-- Footer con total local de la página (opcional si tu backend no lo envía) -->
        <ColumnGroup type="footer">
            <Row>
                <Column class="!pr-0 font-black" :colspan="5" footerStyle="text-align:right">
                    <template #footer> Total: </template>
                </Column>
                <Column class="!pl-3 font-black">
                    <template #footer>
                        {{ fmtMoney(pageTotal) }}
                    </template>
                </Column>
            </Row>
        </ColumnGroup>
    </DataTable>
</template>

<script setup>
import { computed } from 'vue';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';

const props = defineProps({
    tableId: String,
    processList: { type: Array, default: () => [] },
    loading: Boolean,
    rows: Number,
    first: Number,
    totalRecords: Number,
    filters: Object,
    sortField: String,
    sortOrder: Number,
    tipoList: String // 'con-factura' | 'sin-factura' | 'deposito-transferencia'
});

const emit = defineEmits(['lazy-load', 'clear-filters']);

/** Helpers */
function fmtDate(raw) {
    if (!raw) return '-';
    const d = new Date(raw);
    if (isNaN(+d)) return '-';
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    const hh = String(d.getHours()).padStart(2, '0');
    const mm = String(d.getMinutes()).padStart(2, '0');
    return `${day}/${m}/${y} ${hh}:${mm}`;
}

function toNum(v) {
    if (v === '' || v === null || typeof v === 'undefined') return 0;
    if (typeof v === 'number') return isFinite(v) ? v : 0;
    const s = String(v).replace(/\./g, '').replace(',', '.');
    const n = Number(s.replace(/[^\d.-]/g, ''));
    return isFinite(n) ? n : 0;
}

function fmtMoney(v) {
    const n = toNum(v);
    return `Bs. ${n.toFixed(2)}`;
}

/** Total de la página actual (sobre processList ya filtrado/paginado por servidor si es lazy) */
const pageTotal = computed(() => (props.processList || []).reduce((acc, it) => acc + toNum(it?.respaldo_importe), 0));
</script>
