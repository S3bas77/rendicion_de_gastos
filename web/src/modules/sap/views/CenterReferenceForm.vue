<!-- src/modules/sap/pages/CenterReferenceForm.vue -->
<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[
            { label: 'Maestros' },
            { label: 'Centros de Referencia', to: '/configuracion/maestros/centro' },
            { label: isEdit ? 'Editar Centro' : 'Nuevo Centro' }
        ]"
    />

    <Card class="flex flex-col md:w-full xl:w-6/10 2xl:w-4/10">
        <template #title>
            <div class="fixed-buttons-form">
                <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
                    <template #start>
                        <span class="inline-block md:hidden ml-1">
                            {{ isEdit ? 'Editar' : 'Nuevo' }}
                        </span>
                        <span class="hidden md:inline-block ml-1">
                            {{ isEdit ? 'Editar Centro de Referencia' : 'Nuevo Centro de Referencia' }}
                        </span>
                    </template>
                    <template #end>
                        <div class="flex gap-2">
                            <Button
                                type="submit"
                                form="centerRefForm"
                                class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                label="Guardar"
                                icon="pi pi-save"
                                severity="success"
                            />
                            <Button
                                type="button"
                                class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                label="Cancelar"
                                icon="pi pi-times"
                                severity="danger"
                                @click="cancel"
                            />
                        </div>
                    </template>
                </Toolbar>
            </div>
        </template>

        <template #content>
            <form id="centerRefForm" @submit.prevent="save" class="grid grid-cols-6 gap-2 mt-4">
                <label for="center_code" class="flex items-center col-span-12 md:col-span-2"> Código </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="center_code"
                        v-model="center.center_code"
                        maxlength="50"
                        placeholder="Código del centro"
                        class="w-full"
                        required
                    />
                </div>

                <label for="center_name" class="flex items-center col-span-12 md:col-span-2"> Nombre </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="center_name"
                        v-model="center.center_name"
                        maxlength="150"
                        placeholder="Nombre del centro"
                        class="w-full"
                        required
                    />
                </div>

                <label for="status" class="flex items-center col-span-12 md:col-span-2"> Estado </label>
                <div class="col-span-12 md:col-span-4">
                    <Select
                        id="status"
                        v-model="center.status"
                        :options="statusOptions"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="Seleccione estado"
                        class="w-full"
                        required
                    />
                </div>
            </form>
        </template>
    </Card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useToast } from 'primevue/usetoast';

import Breadcrumb from 'primevue/breadcrumb';
import Card from 'primevue/card';
import Toolbar from 'primevue/toolbar';
import InputText from 'primevue/inputtext';
import Select from 'primevue/select';
import InputTextarea from 'primevue/textarea';
import Button from 'primevue/button';
// @ts-ignore
import CenterReferenceService from '@/modules/sap/services/CenterReferenceService';

// @ts-ignore
const user = JSON.parse(localStorage.getItem('app-user-info'));

interface CenterReference {
    id?: number;
    business_unit_id?: number | null;
    center_code: string;
    center_name: string;
    description: string;
    status: string;
}

const router = useRouter();
const route = useRoute();
const toast = useToast();

const center = ref<CenterReference>({
    center_code: '',
    center_name: '',
    description: '',
    status: 'A',
    business_unit_id: null
});

const statusOptions = [
    { label: 'Activo', value: 'A' },
    { label: 'Inactivo', value: 'I' }
];

const isEdit = ref(false);

onMounted(async () => {
    const idParam = route.params.id;
    if (idParam) {
        isEdit.value = true;
        try {
            const data = await CenterReferenceService.getById(Number(idParam));

            center.value = {
                id: data.id,
                business_unit_id: (data as any).business_unit_id ?? null,
                center_code: data.center_code ?? data.code ?? '',
                center_name: data.center_name ?? data.name ?? '',
                description: data.description ?? '',
                status: data.status ?? 'A'
            };
        } catch (e) {
            toast.add({
                severity: 'error',
                summary: 'Error',
                detail: 'No se pudo cargar el centro de referencia.'
            });
            router.push({ name: 'configuracion-maestros-centro' });
        }
    }
});

async function save() {
    try {
        if (isEdit.value && center.value.id) {
            center.value.business_unit_id = user.business_unit_id;
            await CenterReferenceService.update(center.value.id, center.value);
            toast.add({
                severity: 'success',
                summary: 'Actualizado',
                detail: 'Centro de referencia actualizado correctamente.'
            });
        } else {
            center.value.business_unit_id = user.business_unit_id;
            await CenterReferenceService.create(center.value);
            toast.add({
                severity: 'success',
                summary: 'Creado',
                detail: 'Centro de referencia creado correctamente.'
            });
        }
        router.push({ name: 'configuracion-maestros-centro' });
    } catch (e: any) {
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: e?.message || 'No se pudo guardar el centro de referencia.'
        });
    }
}

function cancel() {
    router.back();
}
</script>
