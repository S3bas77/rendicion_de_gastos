<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Proveedores' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
                    <!-- Nombre Proveedor -->
                    <label for="supplier_sap_code" class="flex items-center col-span-12 md:col-span-2 mb-4"> Code SAP </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.supplier_sap_code }}</span>
                    </div>

                    <label for="supplier_name" class="flex items-center col-span-12 md:col-span-2 mb-4"> Nombre Proveedor </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.supplier_name }}</span>
                    </div>

                    <label for="supplier_trade_name" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Nombre Comercial del Proveedor
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.supplier_trade_name }}</span>
                    </div>

                    <label for="regional_id" class="flex items-center col-span-12 md:col-span-2 mb-4"> ID Regional </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.regional_id }}</span>
                    </div>

                    <label for="business_type" class="flex items-center col-span-12 md:col-span-2 mb-4"> Tipo de Negocio </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.business_type }}</span>
                    </div>

                    <label for="business_parterns_type" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Tipo de Socio de Negocio
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.business_parterns_type }}</span>
                    </div>

                    <label for="email" class="flex items-center col-span-12 md:col-span-2 mb-4"> Correo Electrónico </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.email }}</span>
                    </div>

                    <label for="phone_number" class="flex items-center col-span-12 md:col-span-2 mb-4"> Número de Teléfono </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.phone_number }}</span>
                    </div>

                    <label for="cellular" class="flex items-center col-span-12 md:col-span-2 mb-4"> Celular </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.cellular }}</span>
                    </div>

                    <label for="associated_account" class="flex items-center col-span-12 md:col-span-2 mb-4"> Cuenta Asociada </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.associated_account }}</span>
                    </div>

                    <label for="currency" class="flex items-center col-span-12 md:col-span-2 mb-4"> Moneda </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.currency }}</span>
                    </div>

                    <!-- Configuración de gasto y rendiciones-->
                    <div class="col-span-12 mt-6 border-t pt-4">
                        <h3 class="text-lg font-semibold col-span-12 mb-2 mb-4">Configuraciones</h3>
                    </div>
                    <!-- Límite de gasto -->
                    <label for="spending_limit" class="flex items-center col-span-12 md:col-span-2">Banco Nombre</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="bank_name"
                            name="bank_name"
                            v-model="model.bank_name"
                            placeholder="Ingrese nombre del banco"
                            class="w-10/12"
                            maxlength="255"
                        />
                    </div>

                    <!-- Límite de gasto responsable proyecto -->

                    <label for="bank_account" class="flex items-center col-span-12 md:col-span-2">Banco Cuenta</label>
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

                    <!-- Nit proveedor -->
                    <label for="identification_number" class="flex items-center col-span-12 md:col-span-2">Nit proveedor</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="identification_number"
                            name="identification_number"
                            v-model="model.identification_number"
                            placeholder="Ingrese el nit"
                            class="w-10/12"
                            maxlength="50"
                        />
                    </div>

                    <!-- Unidad de negocio  -->
                    <label for="business_unit" class="flex items-center col-span-12 md:col-span-2">Unidad de Negocio</label>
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

                    <!-- Estado
                    <label for="status" class="flex items-center col-span-12 md:col-span-2">Estado</label>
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
                    </div>-->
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

// @ts-ignore
import Globals from '@/utils/globales';
// @ts-ignore
import SupplierModel from '@/modules/sap/models/SupplierModel';
// @ts-ignore
import supplierService from '@/modules/sap/services/SupplierService';
// @ts-ignore
import businessUnitService from '@/modules/sap/services/BusinessUnitService'; // Asegúrate de importar correctamente el servicio

const route = useRoute();
const router = useRouter();
const toast = useToast();

// Validación del formulario
const modelSchema = z.object({
    /*bank_name: z.string().min(1, { message: 'Banco es requerido.' }).default(''),
    bank_account: z.string().min(1, { message: 'Cuenta bancaria es requerida.' }).default(''),*/
    status: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default('')
});

// Estado
const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive<SupplierModel>(new SupplierModel());
const resolver = zodResolver(modelSchema);

const estadoOptions = Globals.estadoOptions;

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Proveedor`);

// Variable para almacenar las empresas
const companies = ref<any[]>([]);
// Variable para la empresa seleccionada
const selectedCompany = ref<number | null>(null);

onMounted(async () => {
    const id = Number(route.params.id);
    try {
        const data = await businessUnitService.getAll(); // Obtener datos del servicio
        companies.value = data; // Asignar los datos a la variable 'companies'
        if (id) {
            isEditMode.value = true;
            await loadSupplierData(id);
        }
    } catch (e) {
        errorLoading.value = true;
        // @ts-ignore"
        errorMessage.value = `Error al cargar los datos de proveedores: ${e.message || 'Error desconocido'}`;

        toast.add({ severity: 'error', summary: 'Error', detail: errorMessage.value, life: 3000 });
    } finally {
        loading.value = false;
    }
});

async function loadSupplierData(id: number) {
    const data = await supplierService.getById(id);
    Object.assign(model, new SupplierModel(data)); // Usamos el modelo
    initialValues.value = toRaw(model);
}

async function submitForm() {
    console.log('handleSubmit');
    formRef.value?.submit();
}

function onFormSubmit({ valid }: { valid: boolean }) {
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
            const supplierId = Number(route.params.id);
            await supplierService.update(supplierId, payload);
        } else {
            await supplierService.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'configuracion-maestros-proveedores' });
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Error al guardar el proveedor', life: 3000 });
    }
}

function onCancel() {
    router.push({ name: 'configuracion-maestros-proveedores' });
}
</script>
