<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Categorías' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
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
                <label for="name" class="flex items-center col-span-12 md:col-span-2">Nombre</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText id="name" name="name" maxlength="50" v-model="model.name" placeholder="Nombre de categoría" fluid />
                    <Message v-if="$form.name?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.name.error?.message }}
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
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';

// @ts-ignore
import globals from '@/utils/globales';
import { useErrorHandler } from '@/composables/useErrorHandler';

// @ts-ignore
import GastoCategoria from '../models/GastoCategoriaModel';

// @ts-ignore
import servicesGastoCategoria from '../services/GastoCategoriaServices';

const { handleError } = useErrorHandler();

const modelSchema = z.object({
    name: z.string().min(1, { message: 'El nombre es requerido.' }).default(''),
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

const model = reactive<GastoCategoria>(new GastoCategoria());
const resolver = zodResolver(modelSchema);

const estadoOptions = globals.estadoOptions;

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Gasto - Categoría`);

onMounted(async () => {
    const id = Number(route.params.id);
    if (id) {
        isEditMode.value = true;
        try {
            const data = await servicesGastoCategoria.getById(id);
            Object.assign(model, new GastoCategoria(data));
            initialValues.value = toRaw(model);
        } catch (e: any) {
            errorLoading.value = true;
            errorMessage.value = e?.message || e;
            handleError(e, 'Error al cargar categoría');
        }
    } else {
        model.status = estadoOptions[0]?.code || 'A';
        initialValues.value = toRaw(model);
    }
    loading.value = false;
});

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

        if (isEditMode.value) {
            await servicesGastoCategoria.update(Number(route.params.id), payload);
        } else {
            await servicesGastoCategoria.create(payload);
        }

        toast.add({ severity: 'success', summary: 'OK', detail: 'Datos guardados correctamente.', life: 3000 });
        router.push({ name: 'gastos-categoria-list' });
    } catch (e) {
        handleError(e, 'Error al guardar categoría');
    }
}

function onCancel() {
    router.push({ name: 'gastos-categoria-list' });
}
</script>
