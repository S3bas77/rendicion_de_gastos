<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[
            { label: 'Maestros' },
            { label: 'Regionales', to: '/configuracion/maestros/regional' },
            { label: isEdit ? 'Editar Regional' : 'Nueva Regional' }
        ]"
    />

    <Card class="flex flex-col md:w-full xl:w-6/10 2xl:w-4/10">
        <template #title>
            <div class="fixed-buttons-form">
                <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
                    <template #start>
                        <span class="inline-block md:hidden ml-1">
                            {{ isEdit ? 'Editar' : 'Nueva' }}
                        </span>
                        <span class="hidden md:inline-block ml-1">
                            {{ isEdit ? 'Editar Regional' : 'Nueva Regional' }}
                        </span>
                    </template>
                    <template #end>
                        <div class="flex gap-2">
                            <Button
                                type="submit"
                                form="regionalForm"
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
            <form id="regionalForm" @submit.prevent="save" class="grid grid-cols-6 gap-2 mt-4">
                <label for="code" class="flex items-center col-span-12 md:col-span-2"> Código </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="code"
                        v-model="regional.code"
                        maxlength="50"
                        placeholder="Código de la región"
                        class="w-full"
                        required
                    />
                </div>

                <label for="name" class="flex items-center col-span-12 md:col-span-2"> Nombre </label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="name"
                        v-model="regional.name"
                        maxlength="100"
                        placeholder="Nombre de la regional"
                        class="w-full"
                        required
                    />
                </div>

                <label for="status" class="flex items-center col-span-12 md:col-span-2"> Estado </label>
                <div class="col-span-12 md:col-span-4">
                    <Select
                        id="status"
                        v-model="regional.status"
                        :options="statusOptions"
                        optionLabel="label"
                        optionValue="value"
                        placeholder="Seleccione estado"
                        class="w-full"
                        required
                    />
                </div>

                <label for="description" class="flex items-center col-span-12 md:col-span-2"> Descripción </label>
                <div class="col-span-12 md:col-span-4">
                    <InputTextarea
                        id="description"
                        v-model="regional.description"
                        rows="4"
                        maxlength="255"
                        placeholder="Descripción de la regional"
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

import serviceRegionales from '@/modules/sap/services/RegionalServices';

interface Regional {
    id?: number;
    business_unit_id?: number;
    code: string;
    name: string;
    description: string;
    status: string;
}

const router = useRouter();
const route = useRoute();
const toast = useToast();

const regional = ref<Regional>({
    code: '',
    name: '',
    description: '',
    status: 'A'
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
            const data = await serviceRegionales.getById(Number(idParam));
            // aplanar instancia de modelo a objeto plano
            regional.value = {
                code: data.code ?? '',
                name: data.name ?? '',
                description: data.description ?? '',
                status: data.status ?? 'A',
                id: data.id,
                business_unit_id: data.business_unit_id
            } as Regional;
        } catch (e) {
            toast.add({
                severity: 'error',
                summary: 'Error',
                detail: 'No se pudo cargar la regional.'
            });
            router.push({ name: 'configuracion-maestros-regional' });
        }
    }
});

async function save() {
    try {
        if (isEdit.value && regional.value.id) {
            await serviceRegionales.update(regional.value.id, regional.value);
            toast.add({
                severity: 'success',
                summary: 'Actualizado',
                detail: 'Regional actualizada correctamente.'
            });
        } else {
            await serviceRegionales.create(regional.value);
            toast.add({
                severity: 'success',
                summary: 'Creado',
                detail: 'Regional creada correctamente.'
            });
        }
        router.push({ name: 'configuracion-maestros-regional' });
    } catch (e: any) {
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: e?.message || 'No se pudo guardar la regional.'
        });
    }
}

function cancel() {
    router.back();
}
</script>
