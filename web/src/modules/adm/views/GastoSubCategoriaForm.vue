<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Subcategorías' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />
    <Card class="flex flex-col md:w-full xl:w-7/10 2xl:w-5/10">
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
            <Skeleton v-if="loading" width="100%" height="240px" />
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
                <!-- Categoría -->
                <label for="gasto_categoria_id" class="flex items-center col-span-12 md:col-span-2">Categoría</label>
                <div class="col-span-12 md:col-span-4">
                    <Select
                        v-model="model.gasto_categoria_id"
                        name="gasto_categoria_id"
                        :options="categoriaOptions"
                        optionLabel="name"
                        optionValue="id"
                        placeholder="Seleccione categoría"
                        class="w-full"
                        filter
                    />
                    <Message v-if="$form.gasto_categoria_id?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.gasto_categoria_id.error?.message }}
                    </Message>
                </div>

                <!-- Nombre de subcategoría -->
                <label for="name" class="flex items-center col-span-12 md:col-span-2">Nombre</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="name" name="name" maxlength="50" v-model="model.name" placeholder="Nombre de subcategoría" fluid />
                    <Message v-if="$form.name?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.name.error?.message }}
                    </Message>
                </div>

                <!-- Nombre de subcategoría -->
                <label for="cuenta_contable_nro" class="flex items-center col-span-12 md:col-span-2">Nro. Cuenta Contable</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="cuenta_contable_nro"
                        name="cuenta_contable_nro"
                        maxlength="20"
                        v-model="model.cuenta_contable_nro"
                        placeholder="Nro Cuenta Contable ej: 111111201"
                        fluid
                    />
                    <Message v-if="$form.cuenta_contable_nro?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.cuenta_contable_nro.error?.message }}
                    </Message>
                </div>

                <!-- Cuenta Contable
                <label for="cuenta_contable_id" class="flex items-center col-span-12 md:col-span-2">Cuenta Contable</label>
                <div class="col-span-12 md:col-span-4">
                    <Select
                        v-model="model.cuenta_contable_id"
                        name="cuenta_contable_id"
                        :options="cuentaOptions"
                        optionLabel="account_name"
                        optionValue="id"
                        placeholder="Seleccione cuenta"
                        class="w-full"
                        filter
                        @change="onCuentaChange"
                    />
                    <Message v-if="$form.cuenta_contable_id?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.cuenta_contable_id.error?.message }}
                    </Message>
                </div>
                -->
                <!-- Nro Cuenta Contable
                <label class="flex items-center col-span-12 md:col-span-2">Nro. Cuenta Contable</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText :modelValue="selectedAccountCode" disabled fluid placeholder="—" />
                </div>
                -->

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
import { computed, reactive, ref, onMounted, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';
// @ts-ignore
import globals from '@/utils/globales';
import { useErrorHandler } from '@/composables/useErrorHandler';

// @ts-ignore
import GastoSubcategoria from '../models/GastoSubCategoriaModel';
// @ts-ignore
import servicesGastoSubcategoria from '../services/GastoSubCategoriaServices';
// @ts-ignore
import servicesGastoCategoria from '../services/GastoCategoriaServices';
// @ts-ignore
import servicesCuentaContable from '../services/CuentaContableServices';

const { handleError } = useErrorHandler();

const modelSchema = z.object({
    gasto_categoria_id: z
        .number({ invalid_type_error: 'Seleccione una categoría.' })
        .min(1, { message: 'La categoría es requerida.' }),
    /*cuenta_contable_id: z
        .number({ invalid_type_error: 'Seleccione una cuenta contable.' })
        .min(1, { message: 'La cuenta contable es requerida.' }),*/
    name: z.string().min(1, { message: 'El nombre es requerido.' }).default(''),
    cuenta_contable_nro: z.string().min(1, { message: 'Debe ingresar una cuenta contable.' }).default(''),
    status: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default('A')
});

const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string | undefined>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

// Modelo
const model = reactive<GastoSubcategoria>(new GastoSubcategoria());

// Resolver
const resolver = zodResolver(modelSchema);

// Options
const estadoOptions = globals.estadoOptions;
const categoriaOptions = ref<any[]>([]);
const cuentaOptions = ref<any[]>([]);

// Código de cuenta seleccionado (deshabilitado)
const selectedAccountCode = ref<string>('');

// Títulos
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Gasto - Subcategoría`);

onMounted(async () => {
    try {
        await cargarCombos();

        const id = Number(route.params.id);
        if (id) {
            isEditMode.value = true;
            const data = await servicesGastoSubcategoria.getById(id);
            Object.assign(model, new GastoSubcategoria(data));
            // hidratar código cuenta
            hydrateAccountCode();
            initialValues.value = toRaw(model);
        } else {
            model.status = estadoOptions[0]?.code || 'A';
            initialValues.value = toRaw(model);
        }
    } catch (e: any) {
        errorLoading.value = true;
        errorMessage.value = e?.message || e;
        handleError(e, 'Error al iniciar formulario');
    } finally {
        loading.value = false;
    }
});

async function cargarCombos() {
    const cats = await servicesGastoCategoria.getActive(); // categorías activas
    const cuentasRes = await servicesCuentaContable.list(); // { rows, meta }
    categoriaOptions.value = Array.isArray(cats) ? cats : [];
    cuentaOptions.value = Array.isArray(cuentasRes?.rows) ? cuentasRes.rows : [];
}

// Cuando cambia la cuenta contable, buscamos su account_code
function onCuentaChange() {
    hydrateAccountCode();
}

function hydrateAccountCode() {
    const sel = cuentaOptions.value.find((x: any) => x.id === model.cuenta_contable_id);
    selectedAccountCode.value = sel?.account_code || '';
}

/*
// También si el ID cambia por programación
watch(
    () => model.cuenta_contable_id,
    () => hydrateAccountCode()
);*/

// Submit helpers
function submitForm() {
    formRef.value?.submit();
}
function onFormSubmit({ valid }: { valid: boolean }) {
    if (valid) handleSubmit();
}

async function handleSubmit() {
    try {
        const ts = new Date().toISOString();
        const payload: any = {
            ...toRaw(model),
            ...(isEditMode.value ? { user_updated: 'system', date_updated: ts } : { user_created: 'system', date_created: ts })
        };

        delete payload.gasto_categoria; // quita asociación anidada

        delete payload.cuenta_contable; // quita asociación anidada
        delete payload.cuenta_contable_id; // quita asociación anidada

        if (isEditMode.value) {
            await servicesGastoSubcategoria.update(Number(route.params.id), payload);
        } else {
            await servicesGastoSubcategoria.create(payload);
        }

        toast.add({ severity: 'success', summary: 'OK', detail: 'Datos guardados correctamente.', life: 3000 });
        router.push({ name: 'gastos-subcategoria-list' });
    } catch (e) {
        handleError(e, 'Error al guardar subcategoría');
    }
}

function onCancel() {
    router.push({ name: 'gastos-subcategoria-list' });
}
</script>
