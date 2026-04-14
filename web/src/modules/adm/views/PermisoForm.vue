<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Permisos' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />
    <Card class="flex flex-col md:w-full xl:w-6/10 2xl:w-4/10">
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
                class="grid grid-cols-6 gap-2 mt-4"
                aria-busy="loading"
            >
                <!-- Nombre -->
                <label for="nombre" class="flex items-center col-span-12 md:col-span-2"> Nombre </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="nombre" name="nombre" v-model="model.nombre" placeholder="Ingrese nombre" fluid />
                    <Message v-if="$form.nombre?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.nombre.error?.message }}
                    </Message>
                </div>

                <!-- Descripción -->
                <label for="descripcion" class="flex items-center col-span-12 md:col-span-2"> Descripción </label>
                <div class="col-span-12 md:col-span-4">
                    <Textarea
                        id="descripcion"
                        name="descripcion"
                        v-model="model.descripcion"
                        placeholder="Ingrese descripción"
                        fluid
                        rows="3"
                    />
                    <Message v-if="$form.descripcion?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.descripcion.error?.message }}
                    </Message>
                </div>

                <!-- Tipo de Permiso -->
                <label for="tipo" class="flex items-center col-span-12 md:col-span-2"> Tipo de Permiso</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="tipo" name="tipo" v-model="model.tipo" placeholder="Ingrese el tipo de permisos " fluid />
                    <Message v-if="$form.tipo?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.tipo.error?.message }}
                    </Message>
                </div>

                <!-- Ruta -->
                <label for="Ruta/Path" class="flex items-center col-span-12 md:col-span-2"> Ruta / Path </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="ruta" name="ruta" v-model="model.ruta" placeholder="Ingrese ruta" fluid />
                    <Message v-if="$form.ruta?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.ruta.error?.message }}
                    </Message>
                </div>

                <!-- Icono -->
                <label for="Icono" class="flex items-center col-span-12 md:col-span-2"> Icono </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="icono" name="icono" v-model="model.icono" placeholder="Ingrese icono" fluid />
                    <Message v-if="$form.icono?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.icono.error?.message }}
                    </Message>
                </div>

                <!-- orden -->
                <label for="orden" class="flex items-center col-span-12 md:col-span-2"> Orden </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="orden" name="orden" v-model="model.orden" placeholder="Ingrese el orden " fluid />
                    <Message v-if="$form.orden?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.orden.error?.message }}
                    </Message>
                </div>

                <!-- IdPade -->
                <label for="IdPadre" class="flex items-center col-span-12 md:col-span-2"> Id Padre </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="id_padre" name="icono" v-model="model.id_padre" placeholder="Ingrese id padre" fluid />
                    <Message v-if="$form.icono?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.icono.error?.message }}
                    </Message>
                </div>

                <!-- Estado -->
                <label for="tipo" class="flex items-center col-span-12 md:col-span-2">Estado</label>
                <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
                    <Select
                        name="estado"
                        v-model="model.estado"
                        optionLabel="name"
                        optionValue="code"
                        :options="estadoOptions"
                        placeholder="Seleccione tipo"
                        class="w-full"
                    />
                    <Message v-if="$form.estado?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.estado.error?.message }}
                    </Message>
                </div>
            </Form>
        </template>
    </Card>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import globals from '@/utils/globales';
import PermisosModel from '../models/PermisoModel';
import servicesPermiso from '@/modules/adm/services/PermisosServices';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

// Validación
const modelSchema = z.object({
    nombre: z.string().min(1, { message: 'El nombre es requerido.' }).default(''),
    descripcion: z.string().min(1, { message: 'La descripción es requerida.' }).default(''),
    estado: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default('')
});

// Estado y referencias
const route = useRoute();
const router = useRouter();

const toast = useToast();
const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive<PermisosModel>(new PermisosModel());
const resolver = zodResolver(modelSchema);

// Options
const estadoOptions = globals.estadoOptions;

// Computados
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Permisos`);

// Carga inicial
onMounted(async () => {
    const id = Number(route.params.id);
    if (id) {
        isEditMode.value = true;
        try {
            await cargaDatosPorId(id);
        } catch (e) {
            errorLoading.value = true;
            errorMessage.value = e;
            handleError(e, 'Error al cargar datos de inicio');
        }
    } else {
        initializarModel();
    }

    loading.value = false;
});

function initializarModel() {
    model.estado = globals.estadoOptions[0].code; // Asignar estado por defecto
    initialValues.value = toRaw(model);
}

async function cargaDatosPorId(id) {
    const data = await servicesPermiso.getById(id);
    Object.assign(model, new PermisosModel(data));
    initialValues.value = toRaw(model);
}

// Validación extra
function validate() {
    if (!model.nombre.trim() || model.nombre.trim().length < 5) {
        toast.add({
            severity: 'warn',
            summary: 'Advertencia',
            detail: 'El nombre debe tener al menos 5 caracteres',
            life: 4000
        });
        return false;
    }
    return true;
}

// Helpers de formulario
function submitForm() {
    formRef.value?.submit();
}

function onFormSubmit({ valid }) {
    if (valid) handleSubmit();
}

// Submit final e interacciones con el servicio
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
            await servicesPermiso.update(Number(route.params.id), payload);
        } else {
            await servicesPermiso.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'permisos-list' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

function onCancel() {
    router.push({ name: 'permisos-list' });
}
</script>
