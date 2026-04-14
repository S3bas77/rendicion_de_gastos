<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Proveedores' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
            >
                <!-- Nombre -->
                <label for="nombre" class="flex items-center col-span-12 md:col-span-2">Nombre</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="nombre" name="nombre" v-model="model.nombre" placeholder="Nombre del proveedor" fluid />
                    <Message v-if="$form.nombre?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.nombre.error?.message }}
                    </Message>
                </div>

                <!-- NIT -->
                <label for="nit" class="flex items-center col-span-12 md:col-span-2">NIT</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="nit" name="nit" v-model="model.nit" placeholder="NIT del proveedor" fluid @blur="normalizeNIT" />
                    <Message v-if="$form.nit?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.nit.error?.message }}
                    </Message>
                </div>

                <!-- Estado -->
                <label for="status" class="flex items-center col-span-12 md:col-span-2">Estado</label>
                <div class="col-span-12 md:col-span-4">
                    <Select
                        name="status"
                        v-model="model.status"
                        optionLabel="name"
                        optionValue="code"
                        :options="estadoOptions"
                        placeholder="Seleccione estado"
                        class="w-full"
                    />
                    <Message v-if="$form.status?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.status.error?.message }}
                    </Message>
                </div>
            </Form>
        </template>
    </Card>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { z } from 'zod';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { toRaw } from 'vue';
import Breadcrumb from 'primevue/breadcrumb';
import { useToast } from 'primevue/usetoast';
// @ts-ignore
import globals from '@/utils/globales';
// @ts-ignore
import Proveedor from '../models/ProveedorModel';
// @ts-ignore
import service from '../services/ProveedorServices';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<any>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive<Proveedor>(new Proveedor());

// Zod
const modelSchema = z.object({
    nombre: z.string().min(1, { message: 'El nombre es requerido.' }).max(150, { message: 'Máximo 150 caracteres.' }),
    nit: z.string().min(1, { message: 'El NIT es requerido.' }).max(50, { message: 'Máximo 50 caracteres.' }),
    status: z
        .string()
        .min(1, { message: 'Debe seleccionar el estado.' })
        .refine((v) => ['A', 'I'].includes(v), { message: 'Estado inválido.' })
});
const resolver = zodResolver(modelSchema);

// options
const estadoOptions = globals.estadoOptions;

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Proveedor`);

onMounted(async () => {
    try {
        const id = Number(route.params.id);
        if (id) {
            isEditMode.value = true;
            const data = await service.getById(id);
            Object.assign(model, new Proveedor(data));
            initialValues.value = toRaw(model);
        } else {
            model.status = 'A';
            initialValues.value = toRaw(model);
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = e;
        handleError(e, 'Error al cargar datos de inicio');
    } finally {
        loading.value = false;
    }
});

function normalizeNIT() {
    if (typeof model.nit === 'string') model.nit = model.nit.trim();
}

function submitForm() {
    formRef.value?.submit();
}

function onFormSubmit({ valid }: { valid: boolean }) {
    if (valid) handleSubmit();
}

// Chequeo de unicidad del NIT en modo creación
async function validateBusiness() {
    normalizeNIT();
    if (!isEditMode.value && model.nit) {
        const exists = await service.existsByNIT(model.nit);
        if (exists) {
            toast.add({ severity: 'warn', summary: 'NIT duplicado', detail: `El NIT ${model.nit} ya existe.`, life: 4000 });
            return false;
        }
    }
    return true;
}

async function handleSubmit() {
    if (!(await validateBusiness())) return;

    try {
        const ts = new Date().toISOString();
        const raw = toRaw(model);
        const payload = {
            ...raw,
            ...(isEditMode.value ? { user_updated: 'system', date_updated: ts } : { user_created: 'system', date_created: ts })
        };

        if (isEditMode.value) {
            const id = Number(route.params.id);
            await service.update(id, payload);
        } else {
            await service.create(payload);
        }

        toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Proveedor guardado.', life: 3500 });
        router.push({ name: 'proveedor-list' });
    } catch (e) {
        handleError(e, 'Error al guardar proveedor');
    }
}

function onCancel() {
    router.push({ name: 'proveedor-list' });
}
</script>
