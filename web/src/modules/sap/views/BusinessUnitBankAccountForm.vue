<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Ctas Bancarias' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />

    <div class="flex flex-col md:flex-row gap-2">
        <Card class="order-last md:order-first flex flex-col md:w-8/10 xl:w-8/10 2xl:w-8/10">
            <template #title>
                <div class="fixed-buttons-form">
                    <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
                        <template #start>
                            <span class="inline-block md:hidden ml-1">{{ titleShort }}</span>
                            <span class="hidden md:inline-block ml-1">{{ titleFull }}</span>
                        </template>
                        <template #end>
                            <div class="flex gap-2">
                                <Button
                                    class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                    label="Guardar"
                                    icon="pi pi-save"
                                    severity="success"
                                    @click="submitForm"
                                />
                                <Button
                                    type="button"
                                    class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                    label="Cancelar"
                                    icon="pi pi-times"
                                    severity="danger"
                                    @click="onCancel"
                                />
                            </div>
                        </template>
                    </Toolbar>
                </div>
            </template>

            <template #content>
                <Skeleton v-if="loading" width="100%" height="200px" />
                <div v-else-if="errorLoading" class="p-4 text-red-600">
                    Ocurrió un error al cargar el formulario. <br />
                    {{ errorMessage }}
                </div>

                <Form
                    v-else
                    ref="formRef"
                    v-slot="$form"
                    :resolver="resolver"
                    :initialValues="initialValues"
                    @submit="onFormSubmit"
                    class="grid grid-cols-12 gap-4 xs:mt-20 md:mt-0"
                >
                    <!-- Número de cuenta -->
                    <label for="account_number" class="flex items-center col-span-12 md:col-span-2">N° Cuenta</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="account_number"
                            name="account_number"
                            v-model="model.account_number"
                            maxlength="50"
                            class="w-10/12"
                        />
                        <Message v-if="$form.account_number?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.account_number.error.message }}
                        </Message>
                    </div>

                    <!-- Banco -->
                    <label for="bank_name" class="flex items-center col-span-12 md:col-span-2">Banco</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText id="bank_name" name="bank_name" v-model="model.bank_name" class="w-10/12" maxlength="100" />
                        <Message v-if="$form.bank_name?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.bank_name.error.message }}
                        </Message>
                    </div>

                    <!-- Tipo de cuenta -->
                    <label for="account_type" class="flex items-center col-span-12 md:col-span-2">Tipo de cuenta</label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="account_type"
                            v-model="model.account_type"
                            :options="accountTypeOptions"
                            optionLabel="label"
                            optionValue="value"
                            placeholder="Seleccione"
                            class="w-10/12"
                        />
                        <Message v-if="$form.account_type?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.account_type.error.message }}
                        </Message>
                    </div>

                    <!-- Moneda -->
                    <label for="currency_type_id" class="flex items-center col-span-12 md:col-span-2">Moneda</label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="currency_type_id"
                            v-model="model.currency_type_id"
                            :options="currencies"
                            optionLabel="curr_name"
                            optionValue="id"
                            placeholder="Seleccione moneda"
                            class="w-10/12"
                        />
                        <Message v-if="$form.currency_type_id?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.currency_type_id.error.message }}
                        </Message>
                    </div>

                    <!-- Unidad de negocio -->
                    <label for="business_unit_id" class="flex items-center col-span-12 md:col-span-2">Unidad de negocio</label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="business_unit_id"
                            v-model="model.business_unit_id"
                            :options="businessUnits"
                            optionLabel="company_db"
                            optionValue="id"
                            placeholder="Seleccione UN"
                            class="w-10/12"
                        />
                        <Message v-if="$form.business_unit_id?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.business_unit_id.error.message }}
                        </Message>
                    </div>

                    <!-- Código de cuenta asociada (nullable) -->
                    <label for="associated_account_code" class="flex items-center col-span-12 md:col-span-2"
                        >Código cuenta asociada</label
                    >
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="associated_account_code"
                            name="associated_account_code"
                            maxlength="50"
                            v-model="model.associated_account_code"
                            class="w-10/12"
                        />
                         <Message v-if="$form.associated_account_code?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.associated_account_code.error.message }}
                        </Message>
                    </div>

                    <!-- ¿Por defecto? -->
                    <label for="is_default" class="flex items-center col-span-12 md:col-span-2">¿Cuenta por defecto?</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputSwitch v-model="model.is_default" />
                    </div>

                    <!-- Estado -->
                    <label for="status" class="flex items-center col-span-12 md:col-span-2">Estado</label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="status"
                            v-model="model.status"
                            :options="estadoOptions"
                            optionLabel="name"
                            optionValue="code"
                            placeholder="Seleccione estado"
                            class="w-10/12"
                        />
                        <Message v-if="$form.status?.invalid" severity="error" size="small" variant="simple" class="mt-1">
                            {{ $form.status.error.message }}
                        </Message>
                    </div>
                </Form>
            </template>
        </Card>
    </div>
</template>

<script setup>
import { computed, reactive, ref, onMounted, toRaw } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import Globals from '@/utils/globales';
import BankAccountModel from '@/modules/sap/models/BankAccountsModel';
import bankAccountService from '@/modules/sap/services/BankAccountService';
import businessUnitService from '@/modules/sap/services/BusinessUnitService';
import currencyTypeService from '@/modules/adm/services/CurrencyService'; // ajústalo si cambia

// Validación con Zod (JS)
const modelSchema = z.object({
    account_number: z.string().min(1, { message: 'N° de cuenta es requerido.' }).default(''),
    bank_name: z.string().min(1, { message: 'Banco es requerido.' }).default(''),
    account_type: z.string().min(1, { message: 'Tipo de cuenta es requerido.' }).default(''),
    currency_type_id: z.number({ required_error: 'Moneda es requerida.' }),
    business_unit_id: z.number({ required_error: 'Unidad de negocio es requerida.' }),
    status: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default(''),
    associated_account_code: z.string().min(1, { message: 'Código cuenta asociada es requerido.' }).default(''),
});

const accountTypeOptions = [
    { label: 'Ahorros', value: 'Ahorros' },
    { label: 'Corriente', value: 'Corriente' }
];

const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive(new BankAccountModel());
const resolver = zodResolver(modelSchema);

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Cuenta Bancaria`);

const estadoOptions = Globals.estadoOptions;
const businessUnits = ref([]);
const currencies = ref([]);

onMounted(async () => {
    const id = Number(route.params.id);
    try {
        const [bus, curr] = await Promise.all([businessUnitService.getAll(), currencyTypeService.getAll()]);
        businessUnits.value = bus;
        currencies.value = curr;

        if (id) {
            isEditMode.value = true;
            await loadData(id);
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = e?.message;
        toast.add({ severity: 'error', summary: 'Error', detail: 'Error al cargar formulario', life: 3000 });
    } finally {
        loading.value = false;
    }
});

async function loadData(id) {
    const data = await bankAccountService.getById(id);
    Object.assign(model, new BankAccountModel(data));
    initialValues.value = toRaw(model);
}

function submitForm() {
    formRef.value?.submit();
}

function onFormSubmit({ valid }) {
    if (valid) handleSubmit();
}

async function handleSubmit() {
    try {
        const timestamp = new Date().toISOString();
        const raw = toRaw(model);
        const payload = {
            ...raw,
            ...(isEditMode.value
                ? { user_updated: 'system', date_updated: timestamp }
                : { user_created: 'system', date_created: timestamp })
        };

        if (isEditMode.value) {
            const id = Number(route.params.id);
            await bankAccountService.update(id, payload);
        } else {
            await bankAccountService.create(payload);
        }

        toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Datos guardados.', life: 3500 });
        router.push({ name: 'configuracion-maestros-cuentas-bancarias' });
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo guardar.', life: 3000 });
    }
}

function onCancel() {
    router.push({ name: 'configuracion-maestros-cuentas-bancarias' });
}
</script>
