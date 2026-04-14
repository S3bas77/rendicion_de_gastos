<!-- modules/gastos/components/TableRendicionGastoDetalle.vue -->
<template>
    <div class="w-full">
        <DataTable
            ref="dtRef"
            v-model:filters="filters"
            v-model:selection="selected"
            :value="rowsFiltered"
            dataKey="_uid"
            :loading="loading"
            :rowClass="rowClass"
            paginator
            :first="first"
            :rows="rowsPerPage"
            :rowsPerPageOptions="[5, 10, 20, 50, 100]"
            :paginatorTemplate="'RowsPerPageDropdown  PrevPageLink PageLinks NextPageLink '"
            :globalFilterFields="[
                'concepto',
                'proveedor.supplier_name',
                'respaldo_nit',
                'nroFactura',
                'nroRecibo',
                'nroTransaccion',
                'observaciones'
            ]"
            responsiveLayout="stack"
            showGridlines
            scrollable
            :scrollHeight="'calc(100vh - 325px)'"
            @page="onPage"
            class="shadow-sm rounded-xl"
        >
            <Column header="ID" class="min-w-14">
                <template #body="{ index }">{{ first + index + 1 }}</template>
            </Column>

            <Column field="fecha" header="Fecha" sortable class="min-w-28">
                <template #body="{ data }">{{ formatFecha(data.fecha) }}</template>
            </Column>

            <Column field="concepto" header="Concepto" sortable class="min-w-96" />

            <Column field="proveedor.supplier_name" header="Proveedor" sortable class="min-w-62">
                <template #body="{ data }">
                    {{ data?.proveedor?.supplier_name || '-' }}
                </template>
            </Column>

            <Column field="respaldo_nit" header="NIT" sortable class="min-w-45" v-if="effectiveTipo === 'con-factura'">
                <template #body="{ data }">
                    {{ data?.respaldo_nit || '-' }}
                </template>
            </Column>

            <Column field="nroFactura" header="N° Fact." sortable class="min-w-40" v-if="effectiveTipo === 'con-factura'" />
            <Column field="nroRecibo" header="N° Recibo." sortable class="min-w-40" v-if="effectiveTipo === 'sin-factura'" />
            <Column
                field="nroTransaccion"
                header="N° Trans."
                sortable
                class="min-w-40"
                v-if="effectiveTipo === 'deposito-transferencia'"
            />

            <Column field="importe" header="Importe" sortable class="min-w-35 text-right">
                <template #body="{ data }">
                    <span class="font-semibold">{{ currencyPrefix }}{{ money(data.importe) }}</span>
                </template>
            </Column>

            <Column field="observaciones" header="Observaciones" class="min-w-52" />

            <Column header="Solicitudes" class="min-w-64" v-if="!props.isTesoreria">
                <template #body="{ data }">
                    <Select
                        :modelValue="data.request_number ?? null"
                        :options="solicitudesOptions"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="Buscar request #"
                        class="w-full"
                        :showClear="true"
                        :disabled="history"
                        filter
                        @change="({ value }) => onSolicitudChange(data, value)"
                    />
                </template>
            </Column>

            <Column
                header="Categoría / Subcategoría"
                class="min-w-72"
                v-if="showValidacionCols && (effectiveTipo === 'con-factura' || effectiveTipo === 'sin-factura')"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.gasto_subcategoria_id ?? null"
                        :options="subcategoriaGroupedOptions"
                        optionLabel="label"
                        optionValue="id"
                        optionGroupLabel="label"
                        optionGroupChildren="items"
                        placeholder="Selecciona subcategoría"
                        class="w-full"
                        :showClear="true"
                        :disabled="history"
                        filter
                        :filterFields="['label', 'items.label']"
                        @change="({ value }) => onSubcategoriaChange(data, value)"
                    >
                        <template #optiongroup="slotProps">
                            <div class="font-bold text-surface-800 text-sm uppercase">
                                {{ slotProps.option.label }}
                            </div>
                        </template>

                        <template #option="slotProps">
                            <div class="pl-4">
                                {{ slotProps.option.label }}
                            </div>
                        </template>
                    </Select>
                </template>
            </Column>

            <Column
                header="Impuesto"
                class="min-w-40"
                v-if="showValidacionCols && (effectiveTipo === 'con-factura' || effectiveTipo === 'sin-factura')"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.impuesto ?? null"
                        :options="impuestoOptionsPorTipo(data)"
                        optionLabel="label"
                        optionValue="id"
                        placeholder="%"
                        class="w-full"
                        :showClear="false"
                        :disabled="history"
                        @change="({ value }) => onImpuestoChange(data, value)"
                    />
                </template>
            </Column>

            <Column header="Cuenta Destino" class="min-w-72" v-if="showValidacionCols && effectiveTipo === 'deposito-transferencia'">
                <template #body="{ data }">
                    <Select
                        :modelValue="data.cuenta_destino ?? null"
                        :options="getCuentaDestinoOptions(data)"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="Selecciona cuenta"
                        class="w-full"
                        :showClear="true"
                        :disabled="history"
                        @update:modelValue="(val) => !history && onCuentaDestinoChange(data, val)"
                    />
                </template>
            </Column>

            <Column
                header="Posición principal"
                class="min-w-60"
                v-if="showValidacionCols && effectiveTipo === 'deposito-transferencia'"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.posicion_principal ?? null"
                        :options="getPosicionPrincipalOptions(data)"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="Selecciona"
                        class="w-full"
                        :showClear="true"
                        :disabled="history"
                        @update:modelValue="(val) => !history && onPosicionPrincipalChange(data, val)"
                    />
                </template>
            </Column>

            <Column header="Doc. Físico" class="min-w-32" v-if="showValidacionCols">
                <template #body="{ data }">
                    <Select
                        :modelValue="data.doc_fisico"
                        :options="docFisicoOptions"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="¿Físico?"
                        class="w-full"
                        :showClear="false"
                        :disabled="history"
                        @change="({ value }) => onDocFisicoChange(data, value)"
                    />
                </template>
            </Column>

            <Column
                header="Proyecto"
                class="min-w-72"
                v-if="showValidacionCols && showExpenseType && (effectiveTipo === 'con-factura' || effectiveTipo === 'sin-factura')"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.code_project ?? null"
                        :options="clientsProjects"
                        optionLabel="label"
                        optionValue="value"
                        optionGroupLabel="label"
                        optionGroupChildren="items"
                        placeholder="Selecciona proyecto"
                        class="w-full"
                        :showClear="true"
                        :disabled="history"
                        filter
                        :filterFields="['label', 'items.label']"
                        @change="({ value }) => onProjectChange(data, value)"
                    >
                        <template #optiongroup="slotProps">
                            <div class="font-bold text-surface-800 text-sm uppercase">
                                {{ slotProps.option.label }}
                            </div>
                        </template>

                        <template #option="slotProps">
                            <div class="pl-4">
                                {{ slotProps.option.label }}
                            </div>
                        </template>

                        <template #value="slotProps">
                            <span v-if="slotProps.value">
                                {{ slotProps.value }}
                            </span>
                            <span v-else> Seleccione un proyecto </span>
                        </template>
                    </Select>
                </template>
            </Column>

            <Column
                header="Regional"
                class="min-w-32"
                v-if="showValidacionCols && showExpenseType && (effectiveTipo === 'con-factura' || effectiveTipo === 'sin-factura')"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.code_region"
                        :options="regionales"
                        :optionLabel="(data) => (data ? `${data.code} - ${data.name}` : '')"
                        optionValue="code"
                        placeholder="¿Region?"
                        class="w-full"
                        :showClear="false"
                        :disabled="history"
                        @change="({ value }) => onRegionalChange(data, value)"
                    >
                        <template #value="slotProps">
                            <span v-if="slotProps.value">
                                {{ slotProps.value }}
                            </span>
                            <span v-else> Seleccione una regional </span>
                        </template>
                        <template #option="slotProps"> {{ slotProps.option.code }} - {{ slotProps.option.name }} </template>
                    </Select>
                </template>
            </Column>

            <Column
                header="Area Gast."
                class="min-w-32"
                v-if="showValidacionCols && showExpenseType && (effectiveTipo === 'con-factura' || effectiveTipo === 'sin-factura')"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.code_area"
                        :options="areas"
                        :optionLabel="(data) => (data ? `${data.code} - ${data.name}` : '')"
                        optionValue="code"
                        placeholder="¿Area?"
                        class="w-full"
                        :showClear="false"
                        :disabled="history"
                        @change="({ value }) => onAreaChange(data, value)"
                    >
                        <template #value="slotProps">
                            <span v-if="slotProps.value">
                                {{ slotProps.value }}
                            </span>
                            <span v-else> Seleccione una Area </span>
                        </template>
                        <template #option="slotProps"> {{ slotProps.option.code }} - {{ slotProps.option.name }} </template>
                    </Select>
                </template>
            </Column>

            <Column
                field="code_center_cost"
                header="Cent. Ref."
                class="min-w-32"
                v-if="showValidacionCols && showExpenseType && (effectiveTipo === 'con-factura' || effectiveTipo === 'sin-factura')"
            >
                <template #body="{ data }">
                    <Select
                        :modelValue="data.code_center_cost"
                        :options="eventosOptions"
                        :optionLabel="(data) => (data ? `${data.code} - ${data.name}` : '')"
                        optionValue="code"
                        placeholder="¿Centro?"
                        class="w-full"
                        :showClear="true"
                        :disabled="history"
                        filter
                        filterPlaceholder="Buscar centro de costo"
                        @change="({ value }) => onCenterCostChange(data, value)"
                    >
                        <template #value="slotProps">
                            <span v-if="slotProps.value">
                                {{ slotProps.value }}
                            </span>
                            <span v-else> Seleccione un centro de costo </span>
                        </template>
                        <template #option="slotProps"> {{ slotProps.option.code }} - {{ slotProps.option.name }} </template>
                    </Select>
                </template>
            </Column>

            <Column frozen align-frozen="right" :exportable="false" header="" class="min-w-15">
                <template #body="{ data }">
                    <Button
                        class="shadow !rounded-2xl"
                        icon="pi pi-book"
                        variant="text"
                        size="small"
                        severity="contrast"
                        @click="onViewOrEdit(data)"
                        :disabled="false"
                        v-tooltip="props.history ? 'Visualizar Respaldo' : 'Editar Respaldo'"
                    />
                </template>
            </Column>
        </DataTable>

        <Drawer v-model:visible="showEdit" modal header="Editar respaldo" :style="{ width: '900px' }" position="right">
            <RendicionGastoDetalleForm
                v-if="showEdit"
                :key="editingId ?? ''"
                @close-standalone-drawer="showEdit = false"
                edit-mode
                :contextMode="'edit-solicitud'"
                :rendicion-cabecera-id="props.rendicionCabeceraId ?? null"
                :detalle-id="editingId"
                :initial-data="editingRow"
                :currency-code="props.currencyCode || 'Bs'"
                :readonly="props.history || isTesoreria"
                @save="onSaved"
                @deleted="onDeleted"
                @delete-request="showEdit = false"
            />
        </Drawer>
    </div>
</template>

<script setup lang="ts">
import { FilterMatchMode } from '@primevue/core';
import { ref, computed, onMounted, watch } from 'vue';
import Column from 'primevue/column';
import DataTable from 'primevue/datatable';
import Button from 'primevue/button';
import Drawer from 'primevue/drawer';
import Select from 'primevue/select';
import { useToast } from 'primevue/usetoast';

// @ts-ignore
import rendicionService from '@/modules/gastos/services/RendicionServices';
import RendicionGastoDetalleForm from '@/modules/gastos/components/RendicionGastoDetalleForm.vue';
// @ts-ignore
import * as SubcatSvc from '@/modules/adm/services/GastoSubCategoriaServices';
// @ts-ignore
import SolicitudServices from '@/modules/gastos/services/SolicitudServices';
// @ts-ignore
import { tipoGastoRendicionIvaOptions } from '@/utils/globales';

// @ts-ignore
import ProjectService from '@/modules/sap/services/ProjectService';
// @ts-ignore
import RegionalService from '@/modules/sap/services/RegionalServices';
// @ts-ignore
import PracticalAreaService from '@/modules/sap/services/PracticalAreaService';
// @ts-ignore
import CenterReferenceService from '@/modules/sap/services/CenterReferenceService';
// @ts-ignore
import parametrosService from '@/modules/adm/services/ParametrosService';

type BankAccountUnit = {
    id: number | string;
    business_unit_id?: number | string | null;
    status?: string;
    bank_name?: string;
    account_number?: string;
    currency_type_id?: number | string | null;
    currency_type?: { curr_code?: string };
};

/**
 * NUEVO: se agregan 2 validaciones para deposito/transferencia:
 * - cuenta_destino
 * - posicion_principal
 */
type RequiredKind = 'subcat' | 'impuesto' | 'doc' | 'project' | 'region' | 'area' | 'center' | 'cuenta_destino' | 'posicion_principal';

type MissingRow = {
    id: number | null;
    uid: string;
    missing: RequiredKind[];
};

type MissingReport = {
    anyMissing: boolean;
    rows: MissingRow[];
};

const props = defineProps<{
    rendicionCabeceraId?: number | null;
    requestNumber?: string | null;
    respaldoTipoFilter?: 'con-factura' | 'sin-factura' | 'deposito-transferencia' | null;
    isTesoreria: boolean;
    editMode?: boolean;
    solicitudId?: number | null;
    items?: any[];
    currencyCode?: string;
    history?: boolean;
    footerText?: string;
    showLiquidacionFields?: boolean;
    expenseType: string;
    accounts?: BankAccountUnit[];
}>();

const emit = defineEmits<{
    (e: 'total-change', total: number): void;
    (e: 'refresh-all'): void;
    (e: 'required-missing', missing: boolean): void;
    (e: 'required-missing-detail', report: MissingReport): void;
}>();

const showValidacionCols = computed(() => props.isTesoreria || !!props.showLiquidacionFields);

const showExpenseType = computed(() => {
    const t = String(props.expenseType ?? '')
        .trim()
        .toLowerCase();
    return t === 'noreembolsable' || t === 'noreembolsables';
});

const dtRef = ref();
const loading = ref(false);
const rows = ref<any[]>([]);
const rowsFiltered = ref<any[]>([]);
const selected = ref<any[]>([]);
const filters = ref({ global: { value: null, matchMode: FilterMatchMode.CONTAINS } });

const showEdit = ref(false);
const editingId = ref<number | null>(null);
const editingRow = ref<any | null>(null);

const subcategoriaGroupedOptions = ref<
    {
        label: string;
        items: { id: number | string; label: string }[];
    }[]
>([]);
const impuestoOptions = ref<{ id: string | number; label: string; tipo?: string | null }[]>([]);
const solicitudesOptions = ref<{ value: string; label: string }[]>([]);
const cabeceraRequestNumber = ref<string | null>(props.requestNumber ?? null);

const docFisicoOptions = [
    { label: 'SI', value: 'SI' },
    { label: 'NO', value: 'NO' }
];

const history = computed(() => !!props.history);
const currencyPrefix = computed(() => (props.currencyCode ? props.currencyCode + ' ' : ''));

const effectiveTipo = computed(() => {
    if (props.respaldoTipoFilter) return props.respaldoTipoFilter;
    return rowsFiltered.value[0]?.respaldo_tipo ?? rows.value[0]?.respaldo_tipo ?? null;
});

const first = ref(0);
const rowsPerPage = ref(5);
function onPage(e: { first: number; rows: number }) {
    first.value = e.first;
    rowsPerPage.value = e.rows;
}

const toast = useToast();

/* =========================
   POSICION PRINCIPAL (param)
========================= */
const posicionPrincipalOptions = ref<{ value: string; label: string }[]>([]);

function parseListValue(raw: any) {
    return String(raw ?? '')
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean);
}

async function loadPosicionPrincipalOptions() {
    try {
        const resp = await parametrosService.getByCode('POSICION_PRINCIPAL_OPTIONS');
        const bruto = resp?.valor ?? resp?.value ?? resp;
        const values = parseListValue(bruto);
        posicionPrincipalOptions.value = values.map((v) => ({ value: v, label: v }));
    } catch (e) {
        console.error('Error obteniendo parámetro:', e);
        posicionPrincipalOptions.value = [
            { value: '12', label: '12' },
            { value: '13', label: '13' }
        ];
    }
}

function getPosicionPrincipalOptions(row: any) {
    const opts = [...posicionPrincipalOptions.value];
    const sel = row?.posicion_principal != null ? String(row.posicion_principal).trim() : null;

    if (sel && !opts.some((o) => o.value === sel)) {
        opts.unshift({ value: sel, label: sel });
    }
    return opts;
}

function posicionPrincipalDisplay(row: any) {
    const v = row?.posicion_principal;
    if (!v) return '-';
    const sel = String(v).trim();
    const found = posicionPrincipalOptions.value.find((o) => o.value === sel);
    return found?.label ?? sel;
}

/* =========================
   CUENTAS (accounts prop)
========================= */
type CuentaOption = { value: string; label: string; currency_type_id: string | null };

const makeCuentaLabel = (c: any) =>
    `${(c?.bank_name ?? '').trim()} • ${c?.account_number ?? ''}${c?.currency_type?.curr_code ? ` (${c.currency_type.curr_code})` : ''}`;

const cuentasByBUValue = computed(() => {
    const map: Record<string, CuentaOption[]> = {};
    for (const c of props.accounts || []) {
        if (c?.status && c.status !== 'A') continue;

        const bu = String(c?.business_unit_id ?? '');
        const acc = String(c?.account_number ?? '').trim();
        if (!bu || !acc) continue;

        (map[bu] ||= []).push({
            value: acc,
            label: makeCuentaLabel(c),
            currency_type_id: c?.currency_type_id != null ? String(c.currency_type_id) : null
        });
    }
    return map;
});

function getCuentaOptionsByRow(row: any) {
/*     const bu = String(row?.business_unit_id ?? row?.proveedor?.business_unit_id ?? row?.business_unit?.id ?? '');
    let opts = cuentasByBUValue.value[bu] || []; */

    // Obtener TODAS las cuentas (sin filtrar por BU)
    let opts = Object.values(cuentasByBUValue.value).flat();

    const curr = row?.currency_type_id ?? row?.currency_type?.id;
    if (curr != null) {
        const cs = String(curr);
        opts = opts.filter((o) => !o.currency_type_id || o.currency_type_id === cs);
    }

    return opts;
}

function getCuentaDestinoOptions(row: any) {
    const opts = getCuentaOptionsByRow(row);
    const sel = row?.cuenta_destino != null ? String(row.cuenta_destino) : null;

    if (sel && !opts.some((o) => o.value === sel)) {
        opts.unshift({ value: sel, label: sel, currency_type_id: null });
    }
    return opts;
}

function cuentaDestinoDisplay(row: any) {
    const v = row?.cuenta_destino;
    if (!v) return '-';
    const found = (props.accounts || []).find((a) => String(a.account_number ?? '').trim() === String(v).trim());
    return found ? `${found.bank_name} - ${found.account_number}` : String(v);
}

/* =========================
   REQUIRED LOGIC + REPORT
========================= */
function getTipoLower(row: any) {
    return (row?.respaldo_tipo || effectiveTipo.value || '').toString().trim().toLowerCase();
}

function isImpuestoRequired(row: any) {
    const tipo = getTipoLower(row);
    return props.isTesoreria && tipo === 'con-factura';
}

function isSubcatRequired(row: any) {
    const tipo = getTipoLower(row);
    return !!props.isTesoreria && (tipo === 'con-factura' || tipo === 'sin-factura');
}

function isDocFisicoRequired() {
    return !!props.isTesoreria;
}

function isExpenseCatalogRequired(row: any) {
    const tipo = getTipoLower(row);
    const isFacturaFlow = tipo === 'con-factura' || tipo === 'sin-factura';
    return !!props.isTesoreria && showExpenseType.value && isFacturaFlow;
}

function isProjectRequired(row: any) {
    return isExpenseCatalogRequired(row);
}
function isRegionRequired(row: any) {
    return isExpenseCatalogRequired(row);
}
function isAreaRequired(row: any) {
    return isExpenseCatalogRequired(row);
}
function isCenterRequired(row: any) {
    return false; // NO es obligatorio nunca
}

/**
 * NUEVO:
 * cuenta_destino y posicion_principal obligatorios SOLO en depósito/transferencia,
 * y SOLO cuando corresponde mostrar validaciones (tesorería o liquidación).
 */
function isDepositoTransferenciaVisible(row: any) {
    const tipo = getTipoLower(row);
    return showValidacionCols.value  && tipo === 'deposito-transferencia';
}
function isCuentaDestinoRequired(row: any) {
    return isDepositoTransferenciaVisible(row);
}

function isPosicionPrincipalRequired(row: any) {
    return isDepositoTransferenciaVisible(row);
}
function isRequiredMissing(row: any, kind: RequiredKind) {
    if (kind === 'subcat') return isSubcatRequired(row) && row?.gasto_subcategoria_id == null;
    if (kind === 'impuesto') return isImpuestoRequired(row) && row?.impuesto == null;
    if (kind === 'doc') return isDocFisicoRequired() && !row?.doc_fisico;

    if (kind === 'project') return isProjectRequired(row) && !row?.code_project;
    if (kind === 'region') return isRegionRequired(row) && !row?.code_region;
    if (kind === 'area') return isAreaRequired(row) && !row?.code_area;
    if (kind === 'center') return isCenterRequired(row) && !row?.code_center_cost;

    if (kind === 'cuenta_destino') return isCuentaDestinoRequired(row) && !row?.cuenta_destino;
    if (kind === 'posicion_principal') return isPosicionPrincipalRequired(row) && !row?.posicion_principal;

    return false;
}

function missingKindsForRow(row: any): RequiredKind[] {
    const kinds: RequiredKind[] = [];

    if (isRequiredMissing(row, 'subcat')) kinds.push('subcat');
    if (isRequiredMissing(row, 'impuesto')) kinds.push('impuesto');
    if (isRequiredMissing(row, 'doc')) kinds.push('doc');

    if (isRequiredMissing(row, 'project')) kinds.push('project');
    if (isRequiredMissing(row, 'region')) kinds.push('region');
    if (isRequiredMissing(row, 'area')) kinds.push('area');
    if (isRequiredMissing(row, 'center')) kinds.push('center');

    if (isRequiredMissing(row, 'cuenta_destino')) kinds.push('cuenta_destino');
    if (isRequiredMissing(row, 'posicion_principal')) kinds.push('posicion_principal');

    return kinds;
}

const missingReport = computed<MissingReport>(() => {
    const badRows = (rowsFiltered.value || [])
        .map((r: any) => {
            const missing = missingKindsForRow(r);
            if (!missing.length) return null;
            return {
                id: r?.id ?? null,
                uid: String(r?._uid ?? r?.id ?? ''),
                missing
            } as MissingRow;
        })
        .filter(Boolean) as MissingRow[];

    return { anyMissing: badRows.length > 0, rows: badRows };
});

function emitMissingNow() {
    const rep = missingReport.value;
    emit('required-missing', rep.anyMissing);
    emit('required-missing-detail', rep);
}

watch(
    () => missingReport.value,
    () => emitMissingNow(),
    { immediate: true, deep: true }
);

function rowClass(data: any) {
    return missingKindsForRow(data).length ? 'bg-red-50' : '';
}

/**
 * Útil para que el padre muestre lista de campos que faltan (no solo boolean).
 * Si el padre aún no lo usa, igual queda listo.
 */
function getMissingSummary() {
    const missingByField: Record<string, number> = {
        'Categoría/Subcategoría': 0,
        Impuesto: 0,
        'Doc. Físico': 0,
        Proyecto: 0,
        Regional: 0,
        Área: 0,
        'Centro de costo': 0,
        'Cuenta destino': 0,
        'Posición principal': 0
    };

    for (const row of rowsFiltered.value || []) {
        if (isRequiredMissing(row, 'subcat')) missingByField['Categoría/Subcategoría']++;
        if (isRequiredMissing(row, 'impuesto')) missingByField['Impuesto']++;
        if (isRequiredMissing(row, 'doc')) missingByField['Doc. Físico']++;

        if (isRequiredMissing(row, 'project')) missingByField['Proyecto']++;
        if (isRequiredMissing(row, 'region')) missingByField['Regional']++;
        if (isRequiredMissing(row, 'area')) missingByField['Área']++;
        if (isRequiredMissing(row, 'center')) missingByField['Centro de costo']++;

        if (isRequiredMissing(row, 'cuenta_destino')) missingByField['Cuenta destino']++;
        if (isRequiredMissing(row, 'posicion_principal')) missingByField['Posición principal']++;
    }

    const fields = Object.entries(missingByField)
        .filter(([, count]) => count > 0)
        .map(([field]) => field);

    const count = Object.values(missingByField).reduce((a, b) => a + b, 0);

    return { fields, count };
}

/* =========================
   DATA LOAD / HYDRATE
========================= */
function applyFilter() {
    const t = props.respaldoTipoFilter?.toLowerCase();
    rowsFiltered.value = t ? rows.value.filter((r) => (r.respaldo_tipo || '').trim().toLowerCase() === t) : [...rows.value];
}

function reload() {
    fetchRows();
}

defineExpose({
    reload,
    getMissingSummary
});

function removeRowLocalById(id: number) {
    const ix = rows.value.findIndex((r) => r.id === id);
    if (ix !== -1) {
        rows.value.splice(ix, 1);
        applyFilter();
    }
}

onMounted(async () => {
    await Promise.all([
        loadSubcategorias(),
        loadImpuestos(),
        loadSolicitudesOptions(),
        loadAdministrativeProjects(),
        loadRegionales(),
        loadAreas(),
        loadReferenceCenters(),
        loadPosicionPrincipalOptions()
    ]);

    if (props.rendicionCabeceraId && !cabeceraRequestNumber.value) {
        try {
            const cab = await rendicionService.getCabeceraById(props.rendicionCabeceraId);
            const cabData = cab?.data?.data ?? cab?.data ?? cab ?? null;
            const rn = cabData?.request_number ?? cabData?.RequestNumber ?? null;
            cabeceraRequestNumber.value = rn ? String(rn) : null;

            if (cabeceraRequestNumber.value && !solicitudesOptions.value.some((o) => o.value === cabeceraRequestNumber.value)) {
                solicitudesOptions.value = [
                    { value: cabeceraRequestNumber.value, label: cabeceraRequestNumber.value },
                    ...solicitudesOptions.value
                ];
            }
        } catch (e) {
            console.warn('[TableRendicionGastoDetalle] No se pudo obtener cabecera para fallback', e);
        }
    }

    await hydrateRows();
});

watch(
    () => props.rendicionCabeceraId,
    async (n) => {
        if (n) {
            try {
                const cab = await rendicionService.getCabeceraById(n);
                const cabData = cab?.data?.data ?? cab?.data ?? cab ?? null;
                const rn = cabData?.request_number ?? cabData?.RequestNumber ?? null;
                cabeceraRequestNumber.value = rn ? String(rn) : null;

                if (cabeceraRequestNumber.value && !solicitudesOptions.value.some((o) => o.value === cabeceraRequestNumber.value)) {
                    solicitudesOptions.value = [
                        { value: cabeceraRequestNumber.value, label: cabeceraRequestNumber.value },
                        ...solicitudesOptions.value
                    ];
                }

                addMissingSolicitudOptionsFromRows();
            } catch (e) {
                console.warn('[TableRendicionGastoDetalle] watcher cabecera -> getCabeceraById error', e);
            }
        }
    }
);

watch(() => [props.rendicionCabeceraId, props.solicitudId], fetchRows);
watch(() => props.items, hydrateRows, { deep: true });
watch(() => props.respaldoTipoFilter, applyFilter);
watch(solicitudesOptions, () => addMissingSolicitudOptionsFromRows());

async function hydrateRows() {
    if (Array.isArray(props.items)) {
        rows.value = mapToTableRows(props.items);
        applyFilter();
        addMissingSolicitudOptionsFromRows();
        emit('total-change', total.value);
        emitMissingNow();
        return;
    }
    await fetchRows();
}

async function fetchRows() {
    const cabId = props.rendicionCabeceraId ?? null;
    const solId = props.solicitudId ?? null;

    if (!cabId && !solId) {
        if (Array.isArray(props.items)) {
            rows.value = mapToTableRows(props.items);
            applyFilter();
            emit('total-change', total.value);
            emitMissingNow();
        } else {
            rows.value = [];
            rowsFiltered.value = [];
            emit('total-change', 0);
            emitMissingNow();
        }
        return;
    }

    try {
        loading.value = true;
        const res = await rendicionService.getDetallesByCabeceraId(cabId);
        rows.value = mapToTableRows(res?.data?.data ?? res?.data ?? res ?? []);
        applyFilter();
        addMissingSolicitudOptionsFromRows();
        emitMissingNow();
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] fetchRows error:', e);
        rows.value = [];
        rowsFiltered.value = [];
        emitMissingNow();
    } finally {
        loading.value = false;
        emit('total-change', total.value);
    }
}

/* =========================
   CHANGE HANDLERS (persist)
========================= */
async function onCuentaDestinoChange(row: any, value: string | null) {
  if (isCuentaDestinoRequired(row) &&  value == null) {
    toast.add({ severity: 'warn', summary: 'Campo requerido', detail: 'Cuenta destino es obligatoria.', life: 2200 });
    row.cuenta_destino ??= null;
    emitMissingNow();
    return;
  }
    const prev = row.cuenta_destino ?? null;

    row.cuenta_destino = value;
    if (row._formModel) row._formModel.cuenta_destino = value;

    if (!row.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2500 });
        emitMissingNow();
        return;
    }

    try {
        await rendicionService.updateDetalleSmart(row.id, { cuenta_destino: value });
        toast.add({ severity: 'success', summary: 'Actualizado', detail: 'Cuenta destino asignada.', life: 1600 });
    } catch (e: any) {
        row.cuenta_destino = prev;
        if (row._formModel) row._formModel.cuenta_destino = prev;
        toast.add({ severity: 'error', summary: 'Error', detail: e?.message || 'No se pudo actualizar.', life: 3500 });
    }

    emitMissingNow();
}

async function onPosicionPrincipalChange(row: any, value: string | null) {
  if (isPosicionPrincipalRequired(row) &&  value == null) {
    toast.add({ severity: 'warn', summary: 'Campo requerido', detail: 'Posición principal es obligatoria.', life: 2200 });
    row.posicion_principal ??= null;
    emitMissingNow();
    return;
  }
    const prev = row.posicion_principal ?? null;

    row.posicion_principal = value;
    if (row._formModel) row._formModel.posicion_principal = value;

    if (!row.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2500 });
        emitMissingNow();
        return;
    }

    try {
        let  code = value?.split('-')[0].trim() ?? null;
        await rendicionService.updateDetalleSmart(row.id, { posicion_principal: code });
        toast.add({ severity: 'success', summary: 'Actualizado', detail: 'Posición principal asignada.', life: 1600 });
    } catch (e: any) {
        row.posicion_principal = prev;
        if (row._formModel) row._formModel.posicion_principal = prev;
        toast.add({ severity: 'error', summary: 'Error', detail: e || 'No se pudo actualizar.', life: 3500 });
    }

    emitMissingNow();
}

async function onSubcategoriaChange(row: any, value: number | null) {
    if (isSubcatRequired(row) && value == null) {
        toast.add({ severity: 'warn', summary: 'Campo requerido', detail: 'La subcategoría es obligatoria.', life: 2200 });
        row.gasto_subcategoria_id ??= null;
        emitMissingNow();
        return;
    }

    const prev = row.gasto_subcategoria_id ?? null;
    row.gasto_subcategoria_id = value;

    if (!row.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2500 });
        emitMissingNow();
        return;
    }

    try {
        await rendicionService.updateDetalleSmart(row.id, { gasto_subcategoria_id: value });
        if (row._formModel) row._formModel.gasto_subcategoria_id = value;
        toast.add({ severity: 'success', summary: 'Actualizado', detail: 'Subcategoría asignada.', life: 1600 });
    } catch (e: any) {
        row.gasto_subcategoria_id = prev;
        if (row._formModel) row._formModel.gasto_subcategoria_id = prev;
        console.error('[onSubcategoriaChange] error:', e);
        toast.add({ severity: 'error', summary: 'Error', detail: e?.message || 'No se pudo actualizar.', life: 3500 });
    }

    emitMissingNow();
}

async function onImpuestoChange(row: any, value: string | null) {
    if (isImpuestoRequired(row) && value == null) {
        toast.add({
            severity: 'warn',
            summary: 'Campo requerido',
            detail: 'El impuesto es obligatorio para respaldos con factura.',
            life: 2400
        });
        row.impuesto ??= null;
        emitMissingNow();
        return;
    }

    const prev = row.impuesto ?? null;
    row.impuesto = value;

    if (!row.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2500 });
        emitMissingNow();
        return;
    }

    try {
        await rendicionService.updateDetalleSmart(row.id, { impuesto: value });
        if (row._formModel) row._formModel.impuesto = value;
        toast.add({ severity: 'success', summary: 'Actualizado', detail: 'Impuesto asignado.', life: 1600 });
    } catch (e: any) {
        row.impuesto = prev;
        if (row._formModel) row._formModel.impuesto = prev;
        console.error('[onImpuestoChange] error:', e);
        toast.add({ severity: 'error', summary: 'Error', detail: e?.message || 'No se pudo actualizar.', life: 3500 });
    }

    emitMissingNow();
}

async function onDocFisicoChange(row: any, value: string | null) {
    if (isDocFisicoRequired() && !value) {
        toast.add({
            severity: 'warn',
            summary: 'Campo requerido',
            detail: 'Debe indicar si existe documento físico (SI/NO).',
            life: 2400
        });
        row.doc_fisico ??= null;
        emitMissingNow();
        return;
    }

    const prev = row.doc_fisico ?? null;
    row.doc_fisico = value;

    if (!row.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2500 });
        emitMissingNow();
        return;
    }

    try {
        await rendicionService.updateDetalleSmart(row.id, { doc_fisico: value });
        if (row._formModel) row._formModel.doc_fisico = value;
        toast.add({ severity: 'success', summary: 'Actualizado', detail: 'Doc. Físico asignado.', life: 1600 });
    } catch (e: any) {
        row.doc_fisico = prev;
        if (row._formModel) row._formModel.doc_fisico = prev;
        console.error('[onDocFisicoChange] error:', e);
        toast.add({ severity: 'error', summary: 'Error', detail: e?.message || 'No se pudo actualizar.', life: 3500 });
    }

    emitMissingNow();
}

async function onProjectChange(row: any, value: string | null) {
    return onGenericChange({
        row,
        value,
        field: 'code_project',
        requiredCheck: isProjectRequired,
        requiredMessage: 'Debe seleccionar un proyecto.',
        successMessage: 'Proyecto asignado.'
    });
}

async function onRegionalChange(row: any, value: string | null) {
    return onGenericChange({
        row,
        value,
        field: 'code_region',
        requiredCheck: isRegionRequired,
        requiredMessage: 'Debe seleccionar una región.',
        successMessage: 'Región asignada.'
    });
}

async function onAreaChange(row: any, value: string | null) {
    return onGenericChange({
        row,
        value,
        field: 'code_area',
        requiredCheck: isAreaRequired,
        requiredMessage: 'Debe seleccionar un area.',
        successMessage: 'Area asignada.'
    });
}

async function onCenterCostChange(row: any, value: string | null) {
    return onGenericChange({
        row,
        value,
        field: 'code_center_cost',
        requiredCheck: isCenterRequired,
        requiredMessage: 'Debe seleccionar un centro de costo.',
        successMessage: 'Centro de costos asignada.'
    });
}

async function onGenericChange({
    row,
    value,
    field,
    requiredCheck,
    requiredMessage,
    successMessage
}: {
    row: any;
    value: string | null;
    field: string;
    requiredCheck: (row: any) => boolean;
    requiredMessage: string;
    successMessage: string;
}) {
    if (requiredCheck(row) && !value) {
        toast.add({ severity: 'warn', summary: 'Campo requerido', detail: requiredMessage, life: 2400 });
        row[field] ??= null;
        emitMissingNow();
        return;
    }

    const prev = row[field] ?? null;
    row[field] = value;

    if (!row.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2500 });
        emitMissingNow();
        return;
    }

    try {
        await rendicionService.updateDetalleSmart(row.id, { [field]: value });
        if (row._formModel) row._formModel[field] = value;

        toast.add({ severity: 'success', summary: 'Actualizado', detail: successMessage, life: 1600 });
    } catch (e: any) {
        row[field] = prev;
        if (row._formModel) row._formModel[field] = prev;

        toast.add({ severity: 'error', summary: 'Error', detail: e?.message || 'No se pudo actualizar.', life: 3500 });
    }

    emitMissingNow();
}

/* =========================
   SOLICITUD CHANGE (linking)
========================= */
async function onSolicitudChange(row: any, requestNumber: string | null) {
    if (!row?.id) {
        toast.add({ severity: 'info', summary: 'Pendiente', detail: 'El registro aún no tiene ID.', life: 2200 });
        return;
    }

    const prevRN = row.request_number ?? null;
    const prevCab = row.rendicion_cabecera_id ?? null;
    row.request_number = requestNumber ?? null;

    try {
        if (!requestNumber) {
            await rendicionService.updateDetalleSmart(row.id, { rendicion_cabecera_id: null });
            row.rendicion_cabecera_id = null;

            if (row._formModel) {
                row._formModel.rendicion_cabecera_id = null;
                row._formModel.request_number = null;
            }

            toast.add({ severity: 'success', summary: 'Listo', detail: 'Solicitud desvinculada.', life: 1600 });
            emit('refresh-all');
            return;
        }

        const cab = await rendicionService.ensureCabeceraForRequest(requestNumber);
        const cabId = cab?.id ?? cab?.data?.id;
        if (!cabId) throw new Error('No se pudo obtener/crear la cabecera.');

        await rendicionService.updateDetalleSmart(row.id, { rendicion_cabecera_id: cabId });

        row.rendicion_cabecera_id = cabId;
        row.request_number = requestNumber;

        if (row._formModel) {
            row._formModel.rendicion_cabecera_id = cabId;
            row._formModel.request_number = requestNumber;
        }

        toast.add({ severity: 'success', summary: 'Listo', detail: 'Solicitud vinculada.', life: 1600 });
        emit('refresh-all');
        return;
    } catch (e: any) {
        row.request_number = prevRN;
        row.rendicion_cabecera_id = prevCab;

        if (row._formModel) {
            row._formModel.request_number = prevRN;
            row._formModel.rendicion_cabecera_id = prevCab;
        }

        toast.add({ severity: 'error', summary: 'Error', detail: e?.message || 'No se pudo actualizar.', life: 3800 });
        console.error('[onSolicitudChange] error:', e);
    }
}

/* =========================
   NORMALIZATION / MAPPING
========================= */
const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const userBu = user?.business_unit_id ?? null;

function toProveedorObj(r: any, userBu?: number | string) {
    let p = r.proveedor ?? r.Proveedor ?? null;
    if (typeof p === 'string') {
        p = {
            id: r.proveedor_id ?? r.SupplierId ?? null,
            supplier_name: p,
            business_unit_id: r.proveedor_business_unit_id ?? r.business_unit_id ?? userBu ?? null,
            supplier_sap_code: r.supplier_sap_code ?? null
        };
    }
    if (p && p.business_unit_id == null) {
        p.business_unit_id = r.proveedor_business_unit_id ?? r.business_unit_id ?? userBu ?? null;
    }
    return p;
}

function impuestoOptionsPorTipo(row: any) {
    const tipo = getTipoLower(row);

    if (tipo === 'con-factura') return impuestoOptions.value.filter((opt: any) => opt.tipo === 'con-factura');
    if (tipo === 'sin-factura') return impuestoOptions.value.filter((opt: any) => opt.tipo === 'sin-factura');

    return [];
}

function normalizeAcc(v: any) {
    if (v == null) return null;
    const s = String(v).trim();
    return s.length ? s : null;
}

function normalizeCode(v: any) {
    if (v == null) return null;
    const s = String(v).trim();
    return s.length ? s : null;
}

function mapToTableRows(list: any[]) {
    return (list || []).map((r: any) => {
        const idNum = Number(r.id ?? r.ID ?? 0) || null;
        const uid = idNum ? `det-${idNum}` : `tmp-${crypto?.randomUUID?.() ?? Math.random().toString(36).slice(2)}`;

        const proveedor = toProveedorObj(r, userBu);

        const cuentaDestino = normalizeAcc(r.cuenta_destino ?? r.CuentaDestino ?? r.cuentaDestino ?? null);
        const posicionPrincipal = normalizeAcc(r.posicion_principal ?? r.PosicionPrincipal ?? r.posicionPrincipal ?? null);

        const rnRaw = r.request_number ?? r.RequestNumber ?? props.requestNumber ?? cabeceraRequestNumber.value ?? null;
        const rn = rnRaw != null ? String(rnRaw) : null;

        const nitValue = r.respaldo_nit ?? r.nit ?? '';

        const codeProject = normalizeCode(
            r.code_project ?? r.CodeProject ?? r.codeProject ?? r.project_code ?? r.ProjectCode ?? r.codigo_proyecto ?? null
        );
        const codeRegion = normalizeCode(r.code_region ?? r.CodeRegion ?? r.codeRegion ?? r.region_code ?? r.RegionCode ?? null);
        const codeArea = normalizeCode(r.code_area ?? r.CodeArea ?? r.codeArea ?? r.area_code ?? r.AreaCode ?? null);
        const codeCenterCost = normalizeCode(
            r.code_center_cost ??
                r.CodeCenterCost ??
                r.codeCenterCost ??
                r.center_cost_code ??
                r.CenterCostCode ??
                r.center_code ??
                r.CenterCode ??
                null
        );

        return {
            _uid: uid,
            id: idNum,
            fecha: r.fecha ?? r.respaldo_fecha ?? r.RespaldoFecha ?? null,
            concepto: r.concepto ?? r.respaldo_concepto ?? r.RespaldoConcepto ?? '',
            proveedor,
            nit: nitValue,
            respaldo_nit: nitValue,
            nroFactura: r.nroFactura ?? r.respaldo_numero_factura ?? r.RespaldoNumeroFactura ?? '',
            nroRecibo: r.nroRecibo ?? r.respaldo_numero_recibo ?? r.RespaldoNumeroRecibo ?? '',
            nroTransaccion: r.nroTransaccion ?? r.respaldo_numero_transaccion ?? r.RespaldoNumeroTransaccion ?? '',
            importe: Number(r.importe ?? r.respaldo_importe ?? r.RespaldoImporte ?? 0),
            observaciones: r.observaciones ?? r.respaldo_observacion ?? r.RespaldoObservacion ?? '',
            gasto_subcategoria_id: r.gasto_subcategoria_id ?? r.subcategoria_id ?? r.GastoSubcategoriaId ?? r.SubcategoriaId ?? null,
            impuesto_id: r.impuesto_id ?? null,
            doc_fisico: r.doc_fisico ?? 'NO',
            respaldo_tipo: (r.respaldo_tipo ?? r.RespaldoTipo ?? '').toString().toLowerCase(),
            rendicion_cabecera_id: r.rendicion_cabecera_id ?? r.rendicion_cabezera_id ?? r.RendicionCabeceraId ?? null,
            request_number: rn,
            impuesto: r.impuesto ?? null,
            parent_tipo: r.parent_tipo ?? r.ParentTipo ?? null,

            cuenta_destino: cuentaDestino,
            posicion_principal: posicionPrincipal,

            code_project: codeProject,
            code_region: codeRegion,
            code_area: codeArea,
            code_center_cost: codeCenterCost,

            _formModel: {
                id: idNum,
                cuenta_destino: cuentaDestino,
                posicion_principal: posicionPrincipal,
                respaldo_fecha: r.fecha ?? r.respaldo_fecha ?? null,
                respaldo_concepto: r.concepto ?? r.respaldo_concepto ?? '',
                proveedor,
                nit: nitValue,
                respaldo_numero_factura: r.nroFactura ?? '',
                respaldo_numero_recibo: r.nroRecibo ?? '',
                respaldo_numero_transaccion: r.nroTransaccion ?? '',
                respaldo_importe: Number(r.importe ?? 0),
                respaldo_observacion: r.observaciones ?? '',
                gasto_subcategoria_id:
                    r.gasto_subcategoria_id ?? r.subcategoria_id ?? r.GastoSubcategoriaId ?? r.SubcategoriaId ?? null,
                impuesto_id: r.impuesto_id ?? null,
                doc_fisico: r.doc_fisico ?? 'NO',
                respaldo_tipo: r.respaldo_tipo ?? null,
                rendicion_cabecera_id: r.rendicion_cabecera_id ?? r.rendicion_cabezera_id ?? r.RendicionCabeceraId ?? null,
                request_number: rn,
                impuesto: r.impuesto ?? null,
                parent_tipo: r.parent_tipo ?? r.ParentTipo ?? null,

                code_project: codeProject,
                code_region: codeRegion,
                code_area: codeArea,
                code_center_cost: codeCenterCost
            }
        };
    });
}

function addMissingSolicitudOptionsFromRows() {
    const have = new Set((solicitudesOptions.value || []).map((o) => String(o.value)));
    const missing = (rows.value || [])
        .map((r) => (r?.request_number != null ? String(r.request_number) : null))
        .filter((v): v is string => v !== null && !have.has(v))
        .map((v) => ({ value: v, label: v }));

    if (missing.length) {
        solicitudesOptions.value = [...missing, ...solicitudesOptions.value];
    }
}

/* =========================
   SUBCATS / IMPUESTOS / SOLICITUDES
========================= */
function buildGroupedSubcats(rowsIn: any[]) {
    const map = new Map<string, { label: string; items: { id: number | string; label: string; cuenta_contable_nro?: string }[] }>();

    for (const s of rowsIn || []) {
        const subId = s?.id ?? s?.ID;
        const nombre = s?.name ?? s?.nombre ?? s?.label ?? `Subcat ${s?.id ?? s?.ID}`;
        const cuenta = s?.cuenta_contable_nro ?? s?.CuentaContableNro ?? null;

        const subName = cuenta ? `${cuenta} · ${nombre}` : nombre;
        const catName = s?.gasto_categoria?.name ?? s?.gasto_categoria?.nombre ?? 'Sin categoría';

        if (!map.has(catName)) map.set(catName, { label: catName, items: [] });

        map.get(catName)!.items.push({ id: subId, label: subName, cuenta_contable_nro: cuenta ?? '' });
    }

    return Array.from(map.values())
        .map((g) => ({ ...g, items: g.items.sort((a, b) => a.label.localeCompare(b.label, 'es')) }))
        .sort((a, b) => a.label.localeCompare(b.label, 'es'));
}

async function loadSubcategorias() {
    try {
        const { rows } = await SubcatSvc.list({ status: 'A', size: 1000 });
        subcategoriaGroupedOptions.value = buildGroupedSubcats(rows || []);
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] loadSubcategorias error:', e);
        subcategoriaGroupedOptions.value = [];
    }
}

async function loadImpuestos() {
    impuestoOptions.value = tipoGastoRendicionIvaOptions.map((opt: { name: string; code: string; tipo?: string }) => ({
        id: opt.code,
        label: opt.name,
        tipo: opt.tipo ?? null
    }));
}

async function loadSolicitudesOptions() {
    try {
        const u = JSON.parse(localStorage.getItem('app-user-info') || 'null');
        const params: any = {
            page: 1,
            pageSize: 20,
            sortBy: 'id',
            sortDesc: true,
            status: 'A',
            jbpm_process_id__gt: 0,
            include: ['ExpenseRequestEvents', 'client'],
            task_name: ['Registro de Gastos', 'Rendicion de Gastos'],
            usuario_asignado_id: u?.id,
            jbpm_instance_state: ['STATE_PENDING', 'STATE_ACTIVE', 'STATE_COMPLETED', 'EDIT']
        };

        const { data } = await SolicitudServices.getAllPaginated(params);
        const opts = (data || [])
            .map((row: any) => {
                const v = row?.request_number != null ? String(row.request_number) : null;
                return v ? { value: v, label: v } : null;
            })
            .filter(Boolean) as { value: string; label: string }[];

        if (props.requestNumber && !opts.some((o: any) => o.value === props.requestNumber))
            opts.unshift({ value: props.requestNumber, label: props.requestNumber });
        if (cabeceraRequestNumber.value && !opts.some((o: any) => o.value === cabeceraRequestNumber.value))
            opts.unshift({ value: cabeceraRequestNumber.value, label: cabeceraRequestNumber.value });

        solicitudesOptions.value = opts;
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] loadSolicitudesOptions error:', e);
        solicitudesOptions.value = [];
    } finally {
        addMissingSolicitudOptionsFromRows();
    }
}

/* =========================
   TOTAL / HELPERS
========================= */
const total = computed(() => rowsFiltered.value.reduce((acc, r) => acc + (Number(r.importe) || 0), 0));
watch(total, (t) => emit('total-change', t), { immediate: true });

function money(n: number) {
    return new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(n || 0);
}
function formatFecha(v: any) {
    if (!v) return '';
    const d = new Date(v);
    if (isNaN(d.getTime())) return '';
    const dd = String(d.getDate()).padStart(2, '0');
    const mm = String(d.getMonth() + 1).padStart(2, '0');
    const yyyy = d.getFullYear();
    return `${dd}/${mm}/${yyyy}`;
}

/* =========================
   EDIT DRAWER
========================= */
const prevTipoEdit = ref<string | null>(null);

function toDate(v: any) {
    if (!v) return null;
    return v instanceof Date ? v : new Date(v);
}

function onViewOrEdit(row: any) {
    editingId.value = row.id ?? null;

    const fm = row._formModel ? { ...row._formModel } : null;
    if (fm && fm.respaldo_fecha) fm.respaldo_fecha = toDate(fm.respaldo_fecha);

    editingRow.value = fm;
    prevTipoEdit.value = row.respaldo_tipo ?? row._formModel?.respaldo_tipo ?? null;

    showEdit.value = true;

    if (props.history) {
        editingRow.value = { ...editingRow.value, __readonly: true };
        return;
    }
}

async function onDeleted({ id }: { id: number }) {
    showEdit.value = false;
    editingId.value = null;
    editingRow.value = null;

    const ix = rows.value.findIndex((r) => r.id === id);
    if (ix !== -1) rows.value.splice(ix, 1);
    applyFilter();

    const pageCount = Math.ceil(rowsFiltered.value.length / rowsPerPage.value);
    const currentPage = Math.floor(first.value / rowsPerPage.value);
    if (currentPage >= pageCount && currentPage > 0) first.value = (currentPage - 1) * rowsPerPage.value;

    selected.value = (selected.value || []).filter((s: any) => s.id !== id);
    removeRowLocalById(id);

    if (props.rendicionCabeceraId) await fetchRows();

    emit('refresh-all');
}

async function onSaved(updated: any) {
    showEdit.value = false;

    const newTipo = updated?.respaldo_tipo ?? rows.value.find((r) => r.id === updated?.id)?.respaldo_tipo ?? null;
    const oldTipo = prevTipoEdit.value ?? null;

    const tipoCambio = oldTipo && newTipo && oldTipo !== newTipo;

    if (tipoCambio) {
        if (props.respaldoTipoFilter && props.respaldoTipoFilter !== newTipo) {
            removeRowLocalById(updated.id);
        } else {
            const ix = rows.value.findIndex((r) => r.id === updated.id);
            if (ix !== -1) {
                const keepUid = rows.value[ix]._uid;
                rows.value[ix] = { ...rows.value[ix], ...updated, _uid: keepUid, respaldo_tipo: newTipo };
            }
            applyFilter();
        }

        emit('refresh-all');
        emitMissingNow();
        return;
    }

    if (props.rendicionCabeceraId) {
        await fetchRows();
    } else {
        const ix = rows.value.findIndex((r) => r.id === updated.id);
        if (ix !== -1) {
            const keepUid = rows.value[ix]._uid;
            rows.value[ix] = { ...rows.value[ix], ...updated, _uid: keepUid };
        }
        applyFilter();
        emitMissingNow();
    }

    emit('refresh-all');
}

/* =========================
   REGIONES / PROYECTOS / AREAS / CENTROS
========================= */
const regionales = ref<{ code: string; name: string }[]>([]);

function mapRegionalToOption(r: any) {
    const code = r.code ?? r.codigo ?? r.Codigo ?? r.id;
    const name = r.name ?? r.nombre ?? r.Nombre ?? '';
    if (!code) return null;
    return { code: String(code), name: name || String(code) };
}

async function loadRegionales() {
    try {
        const result = await RegionalService.getAll();
        const list = Array.isArray(result) ? result : result ? [result] : [];

        regionales.value = list
            .map(mapRegionalToOption)
            .filter((o): o is { code: string; name: string } => !!o)
            .sort((a, b) => a.code.localeCompare(b.code, 'es'));
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] loadRegionales error:', e);
        regionales.value = [];
    }
}

const clientsProjects = ref<{ label: string; items: { label: string; value: string }[] }[]>([]);

function buildClientProjectOptions(projects: any[]) {
    const map = new Map<string, { label: string; items: { label: string; value: string }[] }>();

    for (const p of projects || []) {
        const clientCode = p.u_clien_code ?? p.UClienCode ?? p.clientCode ?? '';
        const clientName = p.u_clien_nom ?? p.UClienNom ?? p.clientName ?? p.name ?? '';
        const projectCode = p.code ?? p.Code ?? p.codigo_proyecto ?? '';
        const projectName = p.name ?? p.Name ?? p.nombre_proyecto ?? '';

        if (!projectCode) continue;

        const visibleLabel = [clientCode, clientName].filter(Boolean).join(' ').trim() || 'Sin cliente';
        const groupKey = visibleLabel.toUpperCase();

        if (!map.has(groupKey)) map.set(groupKey, { label: visibleLabel, items: [] });

        const group = map.get(groupKey)!;
        if (!group.items.some((i) => i.value === projectCode))
            group.items.push({ label: `${projectCode} - ${projectName}`.trim(), value: projectCode });
    }

    return Array.from(map.values())
        .map((g) => ({ ...g, items: g.items.sort((a, b) => a.label.localeCompare(b.label, 'es')) }))
        .sort((a, b) => a.label.localeCompare(b.label, 'es'));
}

async function loadAdministrativeProjects() {
    try {
        const projects = await ProjectService.getAdministrative();
        const list = Array.isArray(projects) ? projects : [];
        clientsProjects.value = buildClientProjectOptions(list);
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] loadAdministrativeProjects error:', e);
        clientsProjects.value = [];
    }
}

const areas = ref<{ code: string; name: string }[]>([]);

function mapPracticalAreaToOption(pa: any) {
    const code = pa.area_code ?? pa.areaCode ?? pa.code ?? pa.Codigo ?? pa.id;
    const name = pa.area_name ?? pa.areaName ?? pa.name ?? pa.Nombre ?? '';
    if (!code) return null;
    return { code: String(code), name: name || String(code) };
}

async function loadAreas() {
    try {
        const result = await PracticalAreaService.getAll();
        const list = Array.isArray(result) ? result : result ? [result] : [];

        areas.value = list
            .map(mapPracticalAreaToOption)
            .filter((o): o is { code: string; name: string } => !!o)
            .sort((a, b) => a.code.localeCompare(b.code, 'es'));
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] loadAreas error:', e);
        areas.value = [];
    }
}

const eventosOptions = ref<{ code: string; name: string }[]>([]);

type CenterDto = {
    center_code: string;
    center_name: string;
};

async function loadReferenceCenters() {
    try {
        const centers = (await CenterReferenceService.getAll()) as CenterDto[];
        eventosOptions.value = (centers || []).map((c: CenterDto) => ({ code: c.center_code, name: c.center_name }));
    } catch (e) {
        console.error('[TableRendicionGastoDetalle] loadReferenceCenters error:', e);
        eventosOptions.value = [];
    }
}
</script>
