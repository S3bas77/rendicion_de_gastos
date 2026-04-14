<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Clientes' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
                    class="grid grid-cols-12 gap-2 xs:mt-20 md:mt-0"
                >
                    <!-- Código SAP -->
                    <label for="customer_sap_code" class="flex items-center col-span-12 md:col-span-2 mb-4"> Código SAP </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.customer_sap_code }}</span>
                    </div>

                    <!-- Nombre Cliente -->
                    <label for="customer_name" class="flex items-center col-span-12 md:col-span-2 mb-4"> Nombre </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.customer_name }}</span>
                    </div>

                    <!-- Nombre Comercial -->
                    <label for="customer_trade_name" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Nombre Comercial
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.customer_trade_name }}</span>
                    </div>

                    <!-- ID Regional -->
                    <label for="regional_id" class="flex items-center col-span-12 md:col-span-2 mb-4"> ID de la Región </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.regional_id }}</span>
                    </div>

                    <!-- Tipo de Negocio -->
                    <label for="business_type" class="flex items-center col-span-12 md:col-span-2 mb-4"> Tipo de Negocio </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.business_type }}</span>
                    </div>

                    <!-- Tipo Socio de Negocio -->
                    <label for="business_parterns_type" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Tipo Socio de Negocio
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.business_parterns_type }}</span>
                    </div>

                    <!-- Número de Identificación -->
                    <label for="identification_number" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Número de Identificación
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.identification_number }}</span>
                    </div>

                    <!-- Correo Electrónico -->
                    <label for="mail" class="flex items-center col-span-12 md:col-span-2 mb-4"> Correo Electrónico </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.mail }}</span>
                    </div>

                    <!-- Teléfono -->
                    <label for="phone_number" class="flex items-center col-span-12 md:col-span-2 mb-4"> Teléfono </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.phone_number }}</span>
                    </div>

                    <!-- Celular -->
                    <label for="cellular" class="flex items-center col-span-12 md:col-span-2 mb-4"> Celular </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.cellular }}</span>
                    </div>

                    <!-- Cuenta Asociada -->
                    <label for="associated_account" class="flex items-center col-span-12 md:col-span-2 mb-4"> Cuenta Asociada </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.associated_account }}</span>
                    </div>

                    <!-- Moneda -->
                    <label for="currency" class="flex items-center col-span-12 md:col-span-2 mb-4"> Moneda </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.currency }}</span>
                    </div>

                    <!-- Configuración de gasto y rendiciones-->
                    <div class="col-span-12 mt-6 border-t pt-4">
                        <h3 class="text-lg font-semibold col-span-12 mb-2 mb-4">Configuraciones</h3>
                    </div>

                    <!-- Banco Nombre -->
                    <label for="bank_name" class="flex items-center col-span-12 md:col-span-2"> Banco Nombre </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="bank_name"
                            name="bank_name"
                            maxlength="100"
                            v-model="model.bank_name"
                            placeholder="Ingrese nombre del banco"
                            class="w-10/12"
                        />
                    </div>

                    <!-- Banco Cuenta -->
                    <label for="bank_account" class="flex items-center col-span-12 md:col-span-2"> Banco Cuenta </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="bank_account"
                            name="bank_account"
                            v-model="model.bank_account"
                            placeholder="Ingrese cuenta bancaria"
                            class="w-10/12"
                            maxlength="50"
                        />
                    </div>

                    <!-- Contact Name -->
                    <label for="contact_name" class="flex items-center col-span-12 md:col-span-2"> Contacto Nombre </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="contact_name"
                            name="contact_name"
                            v-model="model.contact_name"
                            placeholder="Ingrese nombre del contacto"
                            class="w-10/12"
                            maxlength="100"
                        />
                    </div>

                    <!-- Contact Email -->
                    <label for="contact_email" class="flex items-center col-span-12 md:col-span-2"> Contacto Email </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="contact_email"
                            name="contact_email"
                            v-model="model.contact_email"
                            placeholder="Ingrese email del contacto"
                            class="w-10/12"
                            maxlength="255"
                        />
                    </div>

                    <!-- Unidad de Negocio -->
                    <label for="business_unit" class="flex items-center col-span-12 md:col-span-2"> Unidad de Negocio </label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="business_unit"
                            v-model="model.business_unit_id"
                            optionLabel="company_name"
                            optionValue="id"
                            :options="companies"
                            placeholder="Seleccione una Unidad de Negocio"
                            class="w-10/12"
                        />
                    </div>

                    <!-- Dias -->
                    <label for="cfg_dia_mes_rendition" class="flex items-center col-span-12 md:col-span-2">
                        Día del mes máximo para presentar la rendición
                    </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputNumber
                            name="cfg_dia_mes_rendition"
                            v-model="model.cfg_dia_mes_rendition"
                            :useGrouping="false"
                            class="w-10/12"
                            :max="99"
                        />
                        <small v-if="$form?.errors?.cfg_dia_mes_rendition" class="p-error block mt-1">
                            {{ $form.errors.cfg_dia_mes_rendition }}
                        </small>
                    </div>

                    <!-- Estado -->
                    <label for="status" class="flex items-center col-span-12 md:col-span-2"> Estado </label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="status"
                            v-model="model.status"
                            optionLabel="name"
                            optionValue="code"
                            :options="estadoOptions"
                            placeholder="Seleccione estado"
                            class="w-10/12"
                        />
                    </div>

                    <!-- Limite de gasto -->
                    <label for="cfg_expense_limit" class="flex items-center col-span-12 md:col-span-2"> Límite de gasto </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputNumber
                            id="cfg_expense_limit"
                            name="cfg_expense_limit"
                            v-model="model.cfg_expense_limit"
                            mode="currency"
                            currency="BOB"
                            locale="es-BO"
                            :min="0"
                            :max="99999999"
                            :minFractionDigits="0"
                            :maxFractionDigits="0"
                            :step="1"
                            class="w-10/12"
                        />
                    </div>
                </Form>
            </template>
        </Card>
    </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import Globals from '@/utils/globales';
import CustomerModel from '@/modules/sap/models/CustomerModel';
import customerService from '@/modules/sap/services/CustomerService';
import businessUnitService from '@/modules/sap/services/BusinessUnitService';

// Validación del formulario
const modelSchema = z.object({
    /* contact_name: z.string().min(1, { message: 'Nombre del Contacto  es requerido.' }).default(''),
    contact_email: z.string().min(1, { message: 'Email del Contacto.' }).default(''),
    bank_name: z.string().min(1, { message: 'Banco es requerido.' }).default(''),
    bank_account: z.string().min(1, { message: 'Cuenta bancaria es requerida.' }).default(''), */
    status: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default(''),
    cfg_dia_mes_rendition: z.coerce
        .number({ invalid_type_error: 'Debe ser un número.' })
        .int({ message: 'Debe ser un número entero.' })
        .min(1, { message: 'Debe ser un día válido (1 a 31).' })
        .max(31, { message: 'Debe ser un día válido (1 a 31).' })
});

const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive<CustomerModel>(new CustomerModel());
const resolver = zodResolver(modelSchema);

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Cliente`);

const estadoOptions = Globals.estadoOptions;
const companies = ref<any[]>([]);

onMounted(async () => {
    const id = Number(route.params.id);
    try {
        const data = await businessUnitService.getAll();
        companies.value = data;
        if (id) {
            isEditMode.value = true;
            await loadCustomerData(id);
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = (e as Error).message;
        toast.add({ severity: 'error', summary: 'Error', detail: 'Error al cargar cliente', life: 3000 });
    } finally {
        loading.value = false;
    }
});

async function loadCustomerData(id: number) {
    const data = await customerService.getById(id);
    Object.assign(model, new CustomerModel(data));
    initialValues.value = toRaw(model);
}

async function submitForm() {
    formRef.value?.submit();
}

function onFormSubmit({ valid, errors }: { valid: boolean; errors: any }) {
    if (!valid) {
        const diaErr = errors?.cfg_dia_mes_rendition;

        if (diaErr) {
            let detail = 'El día máximo para presentar rendición debe estar entre 1 y 31.';

            // Si ya viene como string
            if (typeof diaErr === 'string') {
                detail = diaErr;
            }
            // Si viene como array de issues de Zod
            else if (Array.isArray(diaErr) && diaErr.length) {
                detail = diaErr[0]?.message || detail;
            }
            // Si viene como objeto con message
            else if (diaErr?.message) {
                detail = diaErr.message;
            }

            toast.add({
                severity: 'warn',
                summary: 'Configuración inválida',
                detail,
                life: 4000
            });
        }

        return;
    }

    handleSubmit();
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
            const customerId = Number(route.params.id);
            await customerService.update(customerId, payload);
        } else {
            await customerService.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'configuracion-maestros-clientes' });
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Error al guardar el cliente', life: 3000 });
    }
}

function onCancel() {
    router.push({ name: 'configuracion-maestros-clientes' });
}
</script>
