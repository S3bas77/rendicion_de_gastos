<template>
    <!-- FORMULARIO EN 4 COLUMNAS -->
    <div class="grid grid-cols-12 gap-4">
              <!-- Sociedad (solo gasto interno) -->
        <label v-if="tipoGastoFormulario === 'gasto-interno'" class="col-span-12 md:col-span-2 flex items-center"> Sociedad </label>

        <Select
            name="business_unit"
            v-if="tipoGastoFormulario === 'gasto-interno'"
            v-model="model.business_unit_id"
            optionLabel="company_name"
            optionValue="id"
            :disabled="props.readonly"
            :options="listBusinessUnits"
            placeholder="Seleccione una Unidad de Negocio"
            class="col-span-12 md:col-span-4"
            @change="onSelectBusinessUnit"
        />


        <label class="col-span-12 md:col-span-2 flex !text-end items-center">Estado</label>
        <Chip class="col-span-12 md:col-span-4 text-lg font-normal !p-2 !pl-4">{{ statusRequest }}</Chip>
        <label class="col-span-12 md:col-span-2 flex items-center">Fecha solicitud</label>
        <div class="col-span-12 md:col-span-4">
            <DatePicker
                name="register_date"
                v-model="model.register_date"
                dateFormat="dd/mm/yy"
                showTime
                hourFormat="24"
                showIcon
                showButtonBar
                class="w-full"
                :disabled="true || props.readonly"
            />
        </div>

        <!-- Solicitante -->
        <label class="col-span-12 md:col-span-2 flex items-center">Solicitante</label>
        <InputText
            id="solicitante"
            name="solicitante"
            :modelValue="empleadoSolicitante?.full_name || ''"
            :disabled="true || props.readonly"
            class="col-span-12 md:col-span-4"
        />
        <Message v-if="form?.solicitante?.invalid" severity="error" size="small" variant="simple">
            {{ form?.solicitante?.error?.message }}
        </Message>


        <Message v-if="form?.sociedad_id?.invalid" severity="error" size="small" variant="simple">
            {{ form?.sociedad_id?.error?.message }}
        </Message>

        <!-- Beneficiario -->
        <label class="col-span-12 md:col-span-2 flex items-center">Beneficiario</label>
        <div class="col-span-12 md:col-span-4">
    <AutoComplete
        v-model="beneficiarioValue"
        :suggestions="beneficiarioFiltered"
        optionLabel="label"
        placeholder="-- Seleccionar --"
        dropdown
        showClear
        :forceSelection="false"
        :autoHighlight="false"
        class="w-full"
        :disabled="props.readonly || (isEditMode && props.statusId != 1)"
        @complete="onSearchBeneficiarios"
        @item-select="onSelectBeneficiario"
        @clear="onBeneficiarioClear"
        @update:modelValue="onBeneficiarioModelUpdate"
    />
    <Message v-if="form?.business_partners_id?.invalid" severity="error" size="small" variant="simple">
        {{ form?.business_partners_id?.error?.message }}
    </Message>
</div>

        <!-- Cuenta bancaria -->
        <label for="bank_account" class="col-span-12 md:col-span-2 flex items-center">Cuenta bancaria</label>
        <div class="col-span-12 md:col-span-4">
            <InputText id="bank_account" name="bank_account" v-model="model.bank_show" disabled class="w-full" />
            <Message v-if="form?.bank_account?.invalid" severity="error" size="small" variant="simple">
                {{ form?.bank_account?.error?.message }}
            </Message>
        </div>

        <!-- Importe -->
        <label class="col-span-12 md:col-span-2 flex items-center">Importe</label>
        <div class="col-span-12 md:col-span-4">
            <InputGroup class="flex items-center space-x-2">
                <InputNumber
                    ref="amountRef"
                    name="amount"
                    v-model="model.amount"
                    :useGrouping="false"
                    :allowEmpty="false"
                    :minFractionDigits="2"
                    :maxFractionDigits="2"
                    :min="0"
                    :max="9999999999999.99"
                    :step="0.01"
                    class="flex-1 !w-25"
                    :disabled="props.readonly || (isEditMode && props.statusId != 1)"
                    @input="selectAllIfZero"
                    @focus="selectAll"
                />
                <Select
                    name="currency_type_id"
                    v-model="model.currency_type_id"
                    :options="listMoneda"
                    optionLabel="curr_code"
                    optionValue="id"
                    :disabled="true || props.readonly || (isEditMode && props.statusId != 1)"
                />
            </InputGroup>
            <Message v-if="form?.amount?.invalid" severity="error" size="small" variant="simple">
                {{ form?.amount?.error?.message }}
            </Message>
        </div>

        <!-- Medio de pago (oculto, pero validable) -->
        <label class="hidden col-span-12 md:col-span-2 items-center">Medio de pago</label>
        <Select
            id="payment_type_id"
            name="payment_type_id"
            v-model="model.payment_type_id"
            :options="paymentType"
            optionLabel="name"
            optionValue="id"
            class="!hidden col-span-12 md:col-span-4"
            :disabled="props.readonly || (isEditMode && props.statusId != 1)"
        />
        <Message v-if="form?.payment_type_id?.invalid" severity="error" size="small" variant="simple">
            {{ form?.payment_type_id?.error?.message }}
        </Message>

        <!-- Tipo de Gasto (solo lectura, oculto) -->
        <label for="expense_type" class="!hidden col-span-12 md:col-span-2 items-center">Tipo de gasto</label>
        <InputText id="expense_type" v-model="model.expense_type" disabled class="!hidden col-span-12 md:col-span-4" />
    </div>
</template>

<script setup lang="ts">
import { z } from 'zod';
import { inject, ref, onMounted, onBeforeUnmount, nextTick, toRefs, watch } from 'vue';

// PrimeVue
import InputText from 'primevue/inputtext';
import AutoComplete from 'primevue/autocomplete';
import Message from 'primevue/message';
import InputNumber from 'primevue/inputnumber';
import InputGroup from 'primevue/inputgroup';
import DatePicker from 'primevue/datepicker';

// servicios
// @ts-ignore
import employeeService from '@/modules/sap/services/EmpleadoService';
// @ts-ignore
import businessPartnersService from '@/modules/sap/services/BusinessPartnerService';
// @ts-ignore
import businessUnitService from '@/modules/sap/services/BusinessUnitService.js';
// @ts-ignore
import Globals from '@/utils/globales';

const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const registerSchema = inject<(s: any | null) => void>('formSchema:informacion', () => {});

const amountRef = ref<any>(null);

function selectAll() {
    const el = amountRef.value?.$el?.querySelector('input') as HTMLInputElement | null;
    if (!el) return;
    nextTick(() => el.select());
}
function selectAllIfZero() {
    const inputEl = amountRef.value?.$el?.querySelector('input') as HTMLInputElement | null;
    if (!inputEl) return;

    const rawValue = inputEl.value.replace(/[.,]/g, '');
    if (rawValue === '0' || rawValue === '000' || rawValue === '') {
        setTimeout(() => inputEl.select(), 0);
    }
}

type Moneda = { curr_code: string };
type PaymentType = { id: number; name: string };
type Beneficiario = {
    id: number | string;
    sap_code: string | number;
    name: string;
    bank_name: string;
    bank_account?: string;
    label?: string;
    source_table?: string;
    [key: string]: any;
};
type Empleado = {
    employee_sap_code?: string | number;
    sap_code?: string | number;
    full_name?: string;
    bank_account?: string;
    bank_name?: string;
};

const empleadoSolicitante: any = ref(null);

const beneficiariosAll = ref<Beneficiario[]>([]);
const beneficiarioFiltered = ref<Beneficiario[]>([]);
const selectedBeneficiario = ref<Beneficiario | null>(null);

const listBusinessUnits = ref<any[]>([]);
const beneficiarioValue = ref<Beneficiario | string | null>(null);

const props = defineProps<{
    form: any;
    isEditMode?: boolean;
    statusId?: number | null;
    statusRequest?: string | null;
    listMoneda: Moneda[];
    paymentType: PaymentType[];
    tipoGastoFormulario: string;
    readonly?: boolean;
}>();

const { form } = toRefs(props);

type Modelo = {
    bank_account?: string;
    amount?: number | null;
    currency_type?: string;
    rendition_date?: Date | string | null;
    register_date?: Date | string | null;
    payment_type_id?: number | string | null;
    expense_type?: string;
    business_unit_id?: number | null;
    business_partners_id?: string | number | null;
    business_partners_account?: string;
    bank_show?: string;
    title?: string;
    employee_id?: number | null;
};

const model: any = defineModel<Modelo>('model', { local: true });

// esquema del hijo
const localSchema = z.object({
    amount: z
        .number({
            required_error: 'El importe es obligatorio',
            invalid_type_error: 'El importe debe ser un número'
        })
        .min(0.01, 'El importe debe ser mayor a 0'),
    payment_type_id: z.coerce.number().int().min(1, 'Selecciona un medio de pago')
});

// #region BENEFICIARIOS
function clearBeneficiarioDerived(resetAutocomplete: boolean) {
  if (resetAutocomplete) {
    beneficiarioValue.value = null;
    selectedBeneficiario.value = null;
  } else {
    selectedBeneficiario.value = null;
  }

  model.value.business_partners_id = null;
  model.value.business_partners_account = '';
  model.value.bank_account = '';
  model.value.bank_show = '';

  props.form?.setValue?.('business_partners_id', '');
}
function onBeneficiarioClear() {
    clearBeneficiarioDerived(true);
}
function onBeneficiarioModelUpdate(val: Beneficiario | string | null) {
    if (val === null) {
        clearBeneficiarioDerived(true);
        return;
    }

    if (typeof val === 'string') {
        clearBeneficiarioDerived(false);
        return;
    }
}
async function onSearchBeneficiarios(event: { query?: string }) {
    const query = (event?.query ?? '').toLowerCase().trim();
    const base: Beneficiario[] = Array.isArray(beneficiariosAll.value) ? beneficiariosAll.value : [];

    const matches = query
        ? base.filter((c) => (c.label ?? c.name ?? '').toLowerCase().includes(query))
        : base;

    beneficiarioFiltered.value = matches.slice(0, 10);
}
function onSelectBeneficiario(e: { value: Beneficiario }) {
    const b = e.value;

    selectedBeneficiario.value = b;
    beneficiarioValue.value = b;

    model.value.business_partners_id = b.sap_code ?? null;

    props.form?.setValue?.('business_partners_id', b.sap_code ?? '');

    if (b.bank_account) {
        model.value.business_partners_account = b.bank_account;
        model.value.bank_account = b.bank_account;
        model.value.bank_show = `${b.bank_name?.trim() || 'N/A'} - ${b.bank_account.trim()}`;
    } else {
        model.value.business_partners_account = '';
        model.value.bank_account = '';
        model.value.bank_show = '';
    }
/*
    if (props.tipoGastoFormulario === 'gasto-interno') {
        const nombre = b.name ?? '';
        if (props.isEditMode) {
            model.value.title = nombre + ' - ' + (model.value.title || '');
        } else {
            model.value.title = nombre + ' - ';
        }
        props.form?.setValue?.('title', nombre);
        form.value?.title?.setValue?.(nombre);
    } */
}
function hydrateBeneficiarioFromModel() {
    const sapCode = model.value.business_partners_id;
    if (!sapCode) {
        return;
    }

    const base: Beneficiario[] = Array.isArray(beneficiariosAll.value) ? beneficiariosAll.value : [];
    const found = base.find((b) => (b.sap_code ?? '') === sapCode);

    if (!found) {
        return;
    }

    selectedBeneficiario.value = found;
    beneficiarioValue.value = found;

    if (found.bank_account) {
        model.value.business_partners_account = found.bank_account;
        model.value.bank_account = found.bank_account;
        model.value.bank_show = `${found.bank_name?.trim() || 'N/A'} - ${found.bank_account.trim()}`;
    } else {
        model.value.business_partners_account = model.value.business_partners_account || '';
        model.value.bank_account = model.value.bank_account || '';
        model.value.bank_show = model.value.bank_show || '';
    }

    props.form?.setValue?.('business_partners_id', found.sap_code ?? '');
}
watch(
    () => beneficiariosAll.value,
    () => {
        if (props.isEditMode) {
            hydrateBeneficiarioFromModel();
        }
    },
    { deep: true }
);

watch(
    () => model.value.business_partners_id,
    (newVal, oldVal) => {
        if (!props.isEditMode) {
            return;
        }
        if (!newVal || newVal === oldVal) {
            return;
        }
        hydrateBeneficiarioFromModel();
    }
);
// #endregion

onMounted(async () => {
    registerSchema?.(localSchema);

    await loadBusinessUnit();
    await loadEmployeeRequest();

    // CREACIÓN: beneficiario = solicitante
    if (!props.isEditMode && empleadoSolicitante.value) {
        await loadBeneficiarios(user?.business_unit_id ?? null);

        const asBenefBase = empleadoToBeneficiario(empleadoSolicitante.value);
            beneficiarioValue.value = asBenefBase;

        // buscar en lista ya cargada (para reutilizar label)
        let asBenef = beneficiariosAll.value.find((b) => String(b.sap_code) === String(asBenefBase.sap_code)) ?? null;


        if (!asBenef) {
            asBenef = {
                ...asBenefBase,
                label: `${asBenefBase.sap_code ?? ''} - ${asBenefBase.name ?? ''}`
            };
            beneficiariosAll.value.push(asBenef);
        }

        beneficiarioFiltered.value = beneficiariosAll.value.slice(0, 10);
        selectedBeneficiario.value = asBenef;

        model.value.business_partners_id = asBenef.sap_code;
        model.value.business_partners_account = asBenef.bank_account;
        model.value.bank_show = asBenef.bank_account
            ? `${asBenef.bank_name || 'N/A'} - ${asBenef.bank_account}`
            : `${asBenef.bank_name || 'N/A'} - N/A`;

        props.form?.setValue?.('business_partners_id', String(asBenef.sap_code));

        if (props.tipoGastoFormulario === 'gasto-interno') {
            model.value.business_unit_id = user?.business_unit_id ?? null;
        }
    }

    // EDICIÓN: cargar beneficiario desde business_partners_id
    if (props.isEditMode) {
      await loadBeneficiarios(user?.business_unit_id ?? null);
        hydrateBeneficiarioFromModel();
        const sap_code = model.value?.business_partners_id;

        if (sap_code) {
            const found = beneficiariosAll.value.find((b) => String(b.sap_code) === String(sap_code)) ?? null;

            if (found) {
                selectedBeneficiario.value = found;

                model.value.bank_show = found.bank_account
                    ? `${found.bank_name?.trim() || 'N/A'} - ${found.bank_account.trim()}`
                    : `${found.bank_name?.trim() || 'N/A'} - N/A`;

                props.form?.setValue?.('business_partners_id', String(found.sap_code));
            }
        }
    }
});

onBeforeUnmount(() => registerSchema?.(null));

function empleadoToBeneficiario(emp: Empleado): Beneficiario {
    const sap = emp.employee_sap_code ?? emp.sap_code ?? '';
    const name = emp.full_name ?? '';
    const bankName = emp.bank_name ?? '';
    const bankAccount = emp.bank_account ?? '';

    return {
        id: sap,
        sap_code: sap,
        name,
        bank_name: bankName,
        bank_account: bankAccount,
        label: `${sap} - ${name}`
    };
}

// Carga empleados
const empleadoSolicitanteLoadErrorFallback = { full_name: '' };

const loadEmployeeRequest = async () => {
    try {
        if (props.isEditMode && model.value?.employee_id) {
            const emp = await employeeService.getById(model.value.employee_id);
            empleadoSolicitante.value = emp;
        } else if (model.value.employee_id) {
            const emp = await employeeService.getById(model.value.employee_id);
            empleadoSolicitante.value = emp;
        } else if (user?.employee) {
            empleadoSolicitante.value = user.employee;
        } else {
            empleadoSolicitante.value = empleadoSolicitanteLoadErrorFallback;
        }
    } catch {
        empleadoSolicitante.value = empleadoSolicitante.value ?? empleadoSolicitanteLoadErrorFallback;
    }
};

const onSelectBusinessUnit = async (event: any) => {
    try {
        const buID = event.value;
        selectedBeneficiario.value = null;
        beneficiarioFiltered.value = [];

        await loadBeneficiarios(buID);
    } catch (error) {
        console.error('Error cargando beneficiarios:', error);
    }
};

// Unidades de negocio
async function loadBusinessUnit() {
    const resp = await businessUnitService.getAll();
    listBusinessUnits.value = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
}

// Beneficiarios: empleados solo para gasto-interno, empleados+proveedores para otros
async function loadBeneficiarios(businessUnitId: number | null = null) {
    const params: any = {
        pageSize: Globals.maximoPaginado
    };

    if (props.tipoGastoFormulario === 'gasto-interno') {
        if (businessUnitId) {
            params.business_unit_id = businessUnitId;
        }
        params.source_table = 'employees';
    }
    // Otros tipos: sin source_table => empleados + proveedores

    const headers = {
        'Content-Type': 'application/json'
    };

    const response = await businessPartnersService.getViewBusinessParnertsPaginated(params, headers);

    const lista: Beneficiario[] = (response.data || []).map((item: any) => {
        const isEmployee = item.source_table === 'employees';

        const nombre = isEmployee ? item.name : item.supplier_name || item.name;

        const codigo = item.sap_code || item.id;

        return {
            ...item,
            name: nombre,
            label: `${codigo} - ${nombre}`
        };
    });

    beneficiariosAll.value = lista;
    beneficiarioFiltered.value = lista.slice(0, 10);

    selectedBeneficiario.value = null;
    props.form?.setValue?.('business_partners_id', '');
}
</script>
