<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Parámetros' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />
    <Card class="flex flex-col md:w-full xl:w-8/10 2xl:w-6/10">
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
                                label="Guardar"
                                icon="pi pi-save"
                                severity="success"
                                @click="submitForm"
                                class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            />
                            <Button
                                label="Cancelar"
                                icon="pi pi-times"
                                severity="danger"
                                @click="onCancel"
                                class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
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
                <!-- Grupo -->
                <label for="grupo" class="col-span-12 md:col-span-2 flex items-center">Grupo</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="grupo"
                        name="grupo"
                        v-model="model.grupo"
                        placeholder="Ingrese grupo"
                        fluid
                        :disabled="isEditMode"
                    />
                    <Message v-if="$form.grupo?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.grupo.error?.message }}
                    </Message>
                </div>

                <!-- Código -->
                <label for="codigo" class="col-span-12 md:col-span-2 flex items-center">Código</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="codigo"
                        name="codigo"
                        v-model="model.codigo"
                        placeholder="Ingrese código"
                        fluid
                        :disabled="isEditMode"
                    />
                    <Message v-if="$form.codigo?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.codigo.error?.message }}
                    </Message>
                </div>

                <!-- Descripción -->
                <label for="descripcion" class="col-span-12 md:col-span-2 flex items-center">Descripción</label>
                <div class="col-span-12 md:col-span-4">
                    <Textarea
                        id="descripcion"
                        name="descripcion"
                        v-model="model.descripcion"
                        placeholder="Ingrese descripción"
                        fluid
                        :auto-resize="true"
                        rows="2"
                    />
                    <Message v-if="$form.descripcion?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.descripcion.error?.message }}
                    </Message>
                </div>

                <!-- Valor -->
                <label for="valor" class="col-span-12 md:col-span-2 flex items-center">Valor</label>
                <div class="col-span-12 md:col-span-4">
                    <Textarea
                        id="valor"
                        name="valor"
                        v-model="model.valor"
                        placeholder="Ingrese valor"
                        fluid
                        :auto-resize="true"
                        rows="3"
                    />
                    <Message v-if="$form.valor?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.valor.error?.message }}
                    </Message>
                </div>

                <!-- Redis key -->
                <!-- Redis key -->
                <template v-if="false">
                    <label for="key" class="col-span-12 md:col-span-2 flex items-center">Redis key</label>
                    <div class="col-span-12 md:col-span-4">
                        <Textarea
                            id="key"
                            name="key"
                            v-model="model.key"
                            placeholder="Ingrese Comando Key"
                            fluid
                            :auto-resize="true"
                            rows="2"
                        />
                        <Message v-if="$form.key?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.key.error?.message }}
                        </Message>
                    </div>
                </template>

                <!-- Redis Value -->
                <template v-if="false">
                    <label for="value" class="col-span-12 md:col-span-2 flex items-center">Redis value</label>
                    <div class="col-span-12 md:col-span-4">
                        <Textarea
                            id="value"
                            name="value"
                            v-model="model.value"
                            placeholder="Ingrese Comando Value"
                            fluid
                            :auto-resize="true"
                            rows="2"
                        />
                        <Message v-if="$form.value?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.value.error?.message }}
                        </Message>
                    </div>
                </template>

                <!-- Tipo -->
                <label for="tipo" class="!hidden col-span-12 md:col-span-2 flex items-center">Tipo</label>
                <div class="!hidden col-span-12 md:col-span-4">
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="tipo"
                            v-model="model.tipo"
                            :options="tipoCampoOptions"
                            optionLabel="label"
                            optionValue="value"
                            placeholder="Seleccione"
                            class="w-full"
                        />
                        <Message v-if="$form.tipo?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.tipo.error?.message }}
                        </Message>
                    </div>
                </div>

                <!-- Editable -->
                <label for="editable" class="!hidden col-span-12 md:col-span-2 flex items-center">Editable</label>
                <div class="!hidden col-span-12 md:col-span-4">
                    <Select
                        id="editable"
                        name="editable"
                        v-model="model.editable"
                        :options="boolOptions"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="Seleccione"
                        class="w-full"
                    />
                    <Message v-if="$form.editable?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.editable.error?.message }}
                    </Message>
                </div>

                <!-- Estado -->
                <label for="estado" class="!hidden flex items-center col-span-12 md:col-span-2">Estado</label>
                <div class="!hidden col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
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

import utils from '@/utils/utils';
import globals from '@/utils/globales';
import ParametroModel from '../models/ParametroModel';
import servicesParametros from '@/modules/adm/services/ParametrosService';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

// Opciones booleanas
const boolOptions = [
    { label: 'Sí', value: 'true' },
    { label: 'No', value: 'false' }
];

const estadoOptions = globals.estadoOptions;
const tipoCampoOptions = globals.tipoCampoOptions;

// Esquema de validación
const modelSchema = z.object({
    grupo: z.string().min(1, { message: 'El grupo es requerido.' }).default(''),
    codigo: z.string().min(1, { message: 'La código es requerido.' }).default(''),
    valor: z.string().min(1, { message: 'La valor es requerido.' }).default('')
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

const model = reactive<ParametroModel>(new ParametroModel());
const resolver = zodResolver(modelSchema);

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Parámetro`);

onMounted(async () => {
    const id = Number(route.params.id);
    if (id) {
        isEditMode.value = true;
        try {
            await cargaDatosPorId(id);
        } catch (e) {
            errorLoading.value = true;
            errorMessage.value = (e as Error).message;
            handleError(e, 'Error al cargar datos de inicio');
        }
    } else {
        inicializarModel();
    }
    loading.value = false;
});

function inicializarModel() {
    // Valores por defecto
    model.tipo = 'string';
    model.editable = 'true';
    model.estado = 'A';
    initialValues.value = toRaw(model);
}

async function cargaDatosPorId(id: number) {
    const data = await servicesParametros.getById(id);
    Object.assign(model, new ParametroModel(data));
    initialValues.value = toRaw(model);
}

function submitForm() {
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
            await servicesParametros.update(Number(route.params.id), payload);
        } else {
            await servicesParametros.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });
        router.push({ name: 'configuracion-parametros-list' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

function onCancel() {
    router.push({ name: 'configuracion-parametros-list' });
}
</script>
