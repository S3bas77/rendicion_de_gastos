<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Estados de solicitud' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
                <!-- Descripción -->
                <label for="descripcion" class="flex items-center col-span-12 md:col-span-2"> Descripción </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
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
import GrupoModel from '../models/GrupoModel';
import statusRequestService from '@/modules/adm/services/StatusRequestServices';

import { useErrorHandler } from '@/composables/useErrorHandler';

const { handleError } = useErrorHandler();

// Validación
const modelSchema = z.object({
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

const model = reactive<GrupoModel>(new GrupoModel());
const resolver = zodResolver(modelSchema);

// Options
const estadoOptions = globals.estadoOptions;

const listRoles = ref([]);
const listTempRolIds = ref<number[]>([]);

// Computados
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Estado de Solicitud`);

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
    const data = await statusRequestService.getById(id);
    Object.assign(model, new GrupoModel(data));
    initialValues.value = toRaw(model);
}

// Validación extra
function validate() {
    if (!model.descripcion.trim() || model.descripcion.trim().length < 5) {
        toast.add({
            severity: 'warn',
            summary: 'Advertencia',
            detail: 'La descripcion debe tener al menos 5 caracteres',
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
            const idGrupo = Number(route.params.id);
            await statusRequestService.update(idGrupo, payload);
        } else {
            await statusRequestService.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'status-list' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

function onCancel() {
    router.push({ name: 'status-list' });
}
</script>
