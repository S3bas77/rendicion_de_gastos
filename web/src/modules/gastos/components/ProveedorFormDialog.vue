<template>
    <Dialog
        v-model:visible="localVisible"
        modal
        :header="dialogTitle"
        class="w-[95vw] sm:w-[640px]"
        :breakpoints="{ '960px': '75vw', '640px': '95vw' }"
        @hide="onCancel"
        @show="onDialogShow"
    >
        <Skeleton v-if="loading" width="100%" height="160px" />
        <div v-else-if="errorLoading" class="p-4 text-red-600">
            Ocurrió un error al cargar. <br />
            {{ errorMessage }}
        </div>

        <Form
            v-else
            ref="formRef"
            v-slot="$form"
            :resolver="resolver"
            :initialValues="initialValues"
            @submit="onFormSubmit"
            class="grid grid-cols-6 gap-2 mt-2"
        >
            <!-- Nombre -->
            <label for="supplier_name" class="flex items-center col-span-12 md:col-span-2">Nombre</label>
            <div class="col-span-12 md:col-span-10">
                <InputText
                    id="supplier_name"
                    name="supplier_name"
                    v-model="model.supplier_name"
                    placeholder="Nombre del proveedor"
                    fluid
                    :invalid="$form.supplier_name?.invalid"
                />
                <small v-if="$form.supplier_name?.invalid" class="text-red-500 mt-1 block">
                    {{ $form.supplier_name.error?.message }}
                </small>
            </div>

            <!-- NIT -->
            <label for="supplier_nit" class="flex items-center col-span-12 md:col-span-2">NIT</label>
            <div class="col-span-12 md:col-span-10">
                <InputText
                    id="supplier_nit"
                    name="supplier_nit"
                    v-model="model.supplier_nit"
                    placeholder="NIT del proveedor"
                    fluid
                    @blur="normalizeNIT"
                    :invalid="$form.supplier_nit?.invalid"
                />
                <small v-if="$form.supplier_nit?.invalid" class="text-red-500 mt-1 block">
                    {{ $form.supplier_nit.error?.message }}
                </small>
            </div>

            <!-- Estado
            <label for="status" class="flex items-center col-span-12 md:col-span-2">Estado</label>
            <div class="col-span-12 md:col-span-10">
                <Select
                    name="status"
                    v-model="model.status"
                    optionLabel="name"
                    optionValue="code"
                    :options="estadoOptions"
                    placeholder="Seleccione estado"
                    class="w-full"
                    :invalid="$form.status?.invalid"
                />
                <small v-if="$form.status?.invalid" class="text-red-500 mt-1 block">
                    {{ $form.status.error?.message }}
                </small>
            </div>-->

            <!-- Footer -->
            <div class="col-span-12 flex justify-end gap-2 pt-2">
                <Button label="Guardar" icon="pi pi-save" severity="success" @click="submitForm" />
                <Button label="Cancelar" icon="pi pi-times" severity="danger" @click="onCancel" />
            </div>
        </Form>
    </Dialog>
</template>

<script setup lang="ts">
// @ts-ignore
const user = JSON.parse(localStorage.getItem('app-user-info'));

import { nextTick, computed, ref, watch, toRaw } from 'vue';

import { z } from 'zod';
import { useToast } from 'primevue/usetoast';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

// @ts-ignore
import utils from '@/utils/utils';
// @ts-ignore
import globals from '@/utils/globales';
// @ts-ignore
import Proveedor from '@/modules/adm/models/ProveedorModel';
// @ts-ignore
import supplierService from '@/modules/sap/services/SupplierService';
// import service from '@/modules/gastos/services/ProveedorServices';
// @ts-ignore
import SupplierModel from '@/modules/sap/models/SupplierModel';

// ===== Props & Emits =====
const props = defineProps<{
    visible: boolean;
    editId?: number | null;
    title?: string;
    presetNit?: string; // <-- NUEVO
    presetNombre?: string; // <-- opcional
    businesUnit?: string
}>();

const emit = defineEmits<{
    (e: 'update:visible', v: boolean): void;
    (e: 'saved', payload: any): void;
    (e: 'canceled'): void;
}>();

// Sincroniza v-model:visible localmente
const localVisible = ref<boolean>(props.visible);

watch(
    () => props.visible,
    async (v) => {
        if (v) {
            // Resetear inmediatamente cuando se abre
            await nextTick();
            onDialogShow();
        }
        localVisible.value = v;
    }
);

watch(localVisible, (v) => emit('update:visible', v));

// Modo edición si existe editId
const isEditMode = computed(() => !!props.editId);

// ===== Estado base =====
const toast = useToast();
const loading = ref(false);
const errorLoading = ref(false);
const errorMessage = ref<any>(null);

const formRef = ref();
const initialValues = ref({});
const model = ref<SupplierModel>(new SupplierModel({ status: 'A' }));

// ===== Validación Zod =====
const schema = z.object({
    supplier_name: z
        .string()
        .trim()
        .min(1, { message: 'El nombre es requerido.' })
        .max(150, { message: 'Máximo 150 caracteres.' })
        .default(''),
    supplier_nit: z
        .string()
        .trim()
        .min(1, { message: 'El NIT es requerido.' })
        .max(50, { message: 'Máximo 50 caracteres.' })
        .default('')
});

const resolver = zodResolver(schema);
const estadoOptions = globals.estadoOptions;

// Título dialog
const dialogTitle = computed(() => props.title ?? (isEditMode.value ? 'Editar Proveedor' : 'Nuevo Proveedor'));

function normalizeNIT() {
    if (typeof model.value.nit === 'string') model.value.nit = model.value.nit.trim();
}

async function validateBusiness() {
    normalizeNIT();
    if (!isEditMode.value && model.value.supplier_nit) {
        const exists = await supplierService.existsByNIT(model.value.supplier_nit);
        if (exists) {
            toast.add({
                severity: 'warn',
                summary: 'NIT duplicado',
                detail: `El NIT ${model.value.supplier_nit} ya existe.`,
                life: 4000
            });
            return false;
        }
    }

    return true;
}

function resetFormState() {
    // Reemplazar completamente la referencia del modelo
    model.value = new Proveedor({ status: 'A' });

    // Crear nuevos initialValues
    initialValues.value = { ...toRaw(model.value) };

    // Resetea estados de error
    errorLoading.value = false;
    errorMessage.value = null;
}

// Evento cuando el diálogo se muestra
async function onDialogShow() {
    // Siempre resetea primero
    resetFormState();

    // Esperar que Vue procese los cambios
    await nextTick();

    if (isEditMode.value && props.editId) {
        await loadIfEdit();
    } else {
        // Para modo creación, forzar reset del form
        // precargar NIT / nombre si vienen
        if (props.presetNit) model.value.supplier_nit = props.presetNit;
        if (props.presetNombre) model.value.supplier_name = props.presetNombre;

        if (formRef.value) {
            formRef.value.reset?.();
            formRef.value.resetValidation?.();
        }
    }
}

async function loadIfEdit() {
    if (!props.editId) return;

    /*loading.value = true;
    errorLoading.value = false;

    try {
        const data = await service.getById(props.editId);
        model.value = new Proveedor(data);
        initialValues.value = { ...toRaw(model.value) };

        await nextTick();
        formRef.value?.reset?.();
        formRef.value?.resetValidation?.();
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = e;
        handleError(e, 'Error al cargar proveedor');
    } finally {
        loading.value = false;
    }*/
}

function onCancel() {
    emit('canceled');
    localVisible.value = false;
    // El reseteo se maneja en onDialogShow
}

// ===== Form events =====
function submitForm() {
    formRef.value?.submit();
}

async function onFormSubmit({ valid }: { valid: boolean }) {
    if (!valid) return;
    if (!(await validateBusiness())) return;

    try {
        const ts = new Date().toISOString();

        // Normalizar NIT una sola vez
        const nit = (model.value.supplier_nit || '').toString().trim() || null;

        const basePayload: any = {
            ...toRaw(model.value),

            // Forzamos que el nuevo campo lleve el valor normalizado
            supplier_nit: nit,

            // Si quieres mantener compatibilidad con el campo viejo:
            identification_number: nit
        };

        const payload = {
            ...basePayload,
            ...(isEditMode.value
                ? {
                      user_updated: user.username,
                      date_updated: ts
                  }
                : {
                      user_created: user.username,
                      date_created: ts,
                      business_unit_id: props.businesUnit,
                      supplier_sap_code: utils.generatePrefixedId('pro-ext-', 6)
                  })
        };

        const result = isEditMode.value
            ? await supplierService.update(props.editId as number, payload)
            : await supplierService.create(payload);

        toast.add({ severity: 'success', summary: 'Guardado', detail: 'Proveedor guardado correctamente.', life: 3000 });
        emit('saved', result);

        localVisible.value = false;
    } catch (e) {
        handleError(e, 'Error al guardar proveedor');
    }
}

// ===== Expose: para abrir desde template ref programáticamente
function open(id?: number | null) {
    emit('update:visible', true);
}

function close() {
    localVisible.value = false;
}

defineExpose({ open, close });
</script>
