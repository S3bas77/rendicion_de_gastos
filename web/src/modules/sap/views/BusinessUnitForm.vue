<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Unidades de negocio' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
                    <!-- Nombre -->
                    <label for="company_name" class="flex items-center col-span-12 md:col-span-2"> Nombre </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="company_name"
                            name="company_name"
                            v-model="model.company_name"
                            maxlength="200"
                            placeholder="Ingrese nombre"
                            fluid
                        />
                        <Message v-if="$form.company_name?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.company_name.error?.message }}
                        </Message>
                    </div>
                    <!-- ID SAP -->
                    <label for="serie_sap" class="flex items-center col-span-12 md:col-span-2"> Serie </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="serie_sap"
                            name="serie_sap"
                            v-model="model.serie_sap"
                            maxlength="200"
                            placeholder="Ingrese series"
                            fluid
                        />
                        <Message v-if="$form.serie_sap?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.serie_sap.error?.message }}
                        </Message>
                    </div>
                    <!-- Sucursal -->
                    <label for="branch_id" class="flex items-center col-span-12 md:col-span-2">Sucursal</label>
                    <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
                        <Select
                            name="branch_id"
                            v-model="model.branch_id"
                            optionLabel="name"
                            optionValue="id"
                            :options="branchs"
                            placeholder="Seleccione tipo"
                            class="w-full"
                        />
                        <Message v-if="$form.branch_id?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.branch_id.error?.message }}
                        </Message>
                    </div>
                    <!-- End point -->
                    <label for="end_point" class="flex items-center col-span-12 md:col-span-2"> Endpoint </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="end_point"
                            name="end_point"
                            v-model="model.end_point"
                            maxlength="500"
                            placeholder="Ingrese endpoint"
                            fluid
                        />
                        <Message v-if="$form.end_point?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.end_point.error?.message }}
                        </Message>
                    </div>
                    <!-- Base de datos -->
                    <label for="company_db" class="flex items-center col-span-12 md:col-span-2"> Base de datos </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="company_db"
                            name="company_db"
                            maxlength="255"
                            v-model="model.company_db"
                            placeholder="Ingrese nombre de base de datos"
                            fluid
                        />
                        <Message v-if="$form.company_db?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.company_db.error?.message }}
                        </Message>
                    </div>
                    <!-- Usuario -->
                    <label for="user_name" class="flex items-center col-span-12 md:col-span-2"> Usuario </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="user_name"
                            name="user_name"
                            v-model="model.user_name"
                            placeholder="Ingrese usuario"
                            maxlength="50"
                            fluid
                        />
                        <Message v-if="$form.user_name?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.user_name.error?.message }}
                        </Message>
                    </div>
                    <!-- Contraseña -->
                    <label v-if="false" for="password" class="flex items-center col-span-12 md:col-span-2"> Contraseña </label>
                    <div v-if="false" class="col-span-12 md:col-span-4">
                        <InputText
                            id="password"
                            name="password"
                            type="password"
                            v-model="model.password"
                            placeholder="Ingrese contraseña"
                            fluid
                        />
                        <Message v-if="$form.password?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.password.error?.message }}
                        </Message>
                    </div>

                    <!-- Estado -->
                    <label for="tipo" class="flex items-center col-span-12 md:col-span-2">Estado</label>
                    <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
                        <Select
                            name="estado"
                            v-model="model.status"
                            optionLabel="name"
                            optionValue="code"
                            :options="estadoOptions"
                            placeholder="Seleccione estado"
                            class="w-full"
                        />
                        <Message v-if="$form.estado?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.estado.error?.message }}
                        </Message>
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

import globals from '@/utils/globales';
import empledoModel from '@/modules/sap/models/EmpleadoModel';
import businessUnitService from '@/modules/sap/services/BusinessUnitService';

import { useErrorHandler } from '@/composables/useErrorHandler';
import BusinessUnitModel from '../models/BusinessUnitModel';
const { handleError } = useErrorHandler();

// Validación del formulario principal
const modelSchema = z.object({
    serie_sap: z
        .string()
        .min(3, { message: 'La Serie de tener al menos 3 caracteres.' })
        .regex(/^([A-Z]+=\d+)(,[A-Z]+=\d+)*$/, {
            message: 'Formato inválido. Use CLAVE=VALOR separados por coma.'
        }),
    company_name: z.string().min(1, { message: 'El nombre es requerido.' }).default(''),
    company_db: z.string().min(1, { message: 'La base de datos es requerido.' }).default(''),
    branch_id: z.number().min(1, { message: 'Debe seleccionar sucursal.' }).default(0),
    user_name: z.string().min(1, { message: 'El usuario es requerido.' }).default(''),
    //password: z.string().min(1, { message: 'La contraseña es requerida.' }).default(''),
    end_point: z.string().min(1, { message: 'El endpoint es requerido.' }).default(''),
    estado: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default('')
});

// Referencias de estado
const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

// Datos del modelo y validación
const model = reactive<empledoModel>(new empledoModel());
const resolver = zodResolver(modelSchema);

const modelBusinessUnits = ref<any[]>([]);

// Permisos y selección
const treeTableData = ref<any[]>([]);

// Opciones de estado
const estadoOptions = globals.estadoOptions;

// Títulos dinámicos
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nueva'));
const titleFull = computed(() => `${titleShort.value} Unidad de negocio`);

const branchs = ref([
    { id: 1, name: 'Santa Cruz' },
    { id: 2, name: 'La Paz' },
    { id: 3, name: 'Cochabamba' }
]);

// Montaje inicial
onMounted(async () => {
    const id = Number(route.params.id);
    try {
        loadBusinessUnit();

        if (id) {
            isEditMode.value = true;
            // 2) Cargar datos del rol
            await cargaDatosPorId(id);
            // 3) Cargar permisos asociados
            // await cargaPermisosRoles(id);
        } else {
            initializarModel();
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = (e as Error).message;
        handleError(e, 'Error al cargar datos iniciales');
    } finally {
        loading.value = false;
    }
});

// Inicialización para creación
function initializarModel() {
    model.estado = estadoOptions[0].code;
    initialValues.value = toRaw(model);
}

// Carga de datos de Unidades de negocio
async function loadBusinessUnit() {
    const resp = await businessUnitService.getAll();
    modelBusinessUnits.value = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
}

// Validación extra
function validate() {
    if (!model.company_name.trim() || model.company_name.trim().length < 2) {
        toast.add({
            severity: 'warn',
            summary: 'Advertencia',
            detail: 'El nombre debe tener al menos 5 caracteres',
            life: 4000
        });
        return false;
    }
    if (!model.serie_sap.trim() || model.serie_sap.trim().length < 7) {
        toast.add({
            severity: 'warn',
            summary: 'Advertencia',
            detail: 'La serie debe tener al menos 7 caracteres',
            life: 4000
        });
        return false;
    }
    const regex = /^([A-Z]+=\d+)(,[A-Z]+=\d+)*$/;

    if (!regex.test(model.serie_sap)) {
        toast.add({
            severity: 'warn',
            summary: 'Advertencia',
            detail: '"Formato inválido. Use CLAVE=VALOR separados por coma."',
            life: 4000
        });
        return false;
    }
    return true;
}
async function cargaDatosPorId(id) {
    const data = await businessUnitService.getById(id);
    Object.assign(model, new BusinessUnitModel(data));
    initialValues.value = toRaw(model);
}

// Formularios
function submitForm() {
    formRef.value?.submit();
}
function onFormSubmit({ valid }: { valid: boolean }) {
    if (valid) handleSubmit();
}

// Guardado principal + tabla intermedia
async function handleSubmit() {
    if (!validate()) return;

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
            const businessUnitId = Number(route.params.id);
            await businessUnitService.update(businessUnitId, payload);
        } else {
            await businessUnitService.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'configuracion-maestros-unidad-negocio' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

function onCancel() {
    router.push({ name: 'configuracion-maestros-unidad-negocio' });
}
</script>
