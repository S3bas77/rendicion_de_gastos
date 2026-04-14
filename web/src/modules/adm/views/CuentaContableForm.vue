<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Cuentas Contables' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
                <!-- Código -->
                <label for="account_code" class="flex items-center col-span-12 md:col-span-2">Código</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="account_code"
                        name="account_code"
                        v-model="model.account_code"
                        placeholder="Ej: 6000"
                        fluid
                        :disabled="isEditMode"
                        @blur="normalizeCode"
                    />
                    <Message v-if="$form.account_code?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.account_code.error?.message }}
                    </Message>
                </div>

                <!-- Nombre -->
                <label for="account_name" class="flex items-center col-span-12 md:col-span-2">Nombre</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="account_name"
                        name="account_name"
                        v-model="model.account_name"
                        placeholder="Ej: Gastos Generales"
                        fluid
                    />
                    <Message v-if="$form.account_name?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.account_name.error?.message }}
                    </Message>
                </div>

                <!-- Estado -->
                <label for="status" class="flex items-center col-span-12 md:col-span-2">Estado</label>
                <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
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
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';

// @ts-ignore
import globals from '@/utils/globales';
// @ts-ignore
import CuentaContableModel from '../models/CuentaContableModel';
// @ts-ignore
import CuentaService from '../services/CuentaContableServices';

import Breadcrumb from 'primevue/breadcrumb';
import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

// ===== Validación (Zod) =====
const modelSchema = z.object({
    account_code: z.string().min(1, { message: 'El código es requerido.' }).max(20, { message: 'Máximo 20 caracteres.' }),
    account_name: z.string().min(1, { message: 'El nombre es requerido.' }).max(100, { message: 'Máximo 100 caracteres.' }),
    status: z
        .string()
        .min(1, { message: 'Debe seleccionar el estado.' })
        .refine((v) => ['A', 'I'].includes(v), { message: 'Estado inválido.' })
});

// ===== Estado base =====
const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<any>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive<CuentaContableModel>(new CuentaContableModel());
const resolver = zodResolver(modelSchema);

// Options
const estadoOptions = globals.estadoOptions; // [{name:'Activo', code:'A'}, {name:'Inactivo', code:'I'}]

// Títulos
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Cuenta Contable`);

// ===== Carga inicial =====
onMounted(async () => {
    try {
        const id = Number(route.params.id);
        if (id) {
            isEditMode.value = true;
            await cargaPorId(id);
        } else {
            inicializarModel();
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = e;
        handleError(e, 'Error al cargar datos de inicio');
    } finally {
        loading.value = false;
    }
});

function inicializarModel() {
    model.status = 'A';
    initialValues.value = toRaw(model);
}

async function cargaPorId(id: number) {
    const data = await CuentaService.getById(id);
    Object.assign(model, new CuentaContableModel(data));
    initialValues.value = toRaw(model);
}

// ===== Helpers =====
function submitForm() {
    formRef.value?.submit();
}

function onFormSubmit({ valid }: { valid: boolean }) {
    if (valid) handleSubmit();
}

// Normaliza el código a MAYÚSCULAS y sin espacios extremos
function normalizeCode() {
    if (typeof model.account_code === 'string') {
        model.account_code = model.account_code.trim().toUpperCase();
    }
}

// Validación adicional (unicidad de código en creación)
async function validateBusiness() {
    normalizeCode();
    if (!isEditMode.value && model.account_code) {
        const exists = await CuentaService.existsByCode(model.account_code);
        if (exists) {
            toast.add({
                severity: 'warn',
                summary: 'Código duplicado',
                detail: `El código ${model.account_code} ya existe.`,
                life: 4000
            });
            return false;
        }
    }
    return true;
}

// ===== Submit =====
async function handleSubmit() {
    if (!(await validateBusiness())) return;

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
            await CuentaService.update(id, payload);
        } else {
            await CuentaService.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa',
            detail: 'Los datos se guardaron correctamente.',
            life: 3500
        });

        router.push({ name: 'cuentas-contables-list' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

function onCancel() {
    router.push({ name: 'cuentas-contables-list' });
}
</script>
