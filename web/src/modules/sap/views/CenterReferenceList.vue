<!-- src/modules/sap/pages/CenterReferenceList.vue -->
<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[
            { label: 'Maestros' },
            { label: 'Centros de Referencia', to: '/configuracion/maestros/centro' },
            { label: 'Listado' }
        ]"
    />

    <div class="card">
        <div class="fixed-buttons-list">
            <Toolbar class="!p-2 !rounded-2xl" style="padding: 0; background: transparent">
                <template #start>
                    <Button
                        label="Nuevo"
                        icon="pi pi-plus"
                        severity="primary"
                        @click="openNew"
                        class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    />
                </template>
                <template #end>
                    <div class="flex gap-2">
                        <Button
                            label="Editar"
                            icon="pi pi-pencil"
                            severity="warn"
                            :disabled="selecteds.length !== 1"
                            @click="editar(selecteds[0])"
                        />
                        <Button
                            label="Eliminar"
                            icon="pi pi-trash"
                            severity="danger"
                            :disabled="!selecteds.length"
                            @click="openDialogDelete()"
                        />
                    </div>
                </template>
            </Toolbar>
        </div>

        <DataTable
            ref="listRef"
            responsiveLayout="stack"
            v-model:filters="filters"
            v-model:selection="selecteds"
            :value="listado"
            dataKey="id"
            :loading="loading"
            paginator
            :rows="10"
            :rowsPerPageOptions="[10, 20, 50, 100]"
            :globalFilterFields="['center_code', 'center_name', 'description', 'status']"
            showGridlines
            scrollable
            scroll-height="calc(100vh - 325px)"
        >
            <template #header>
                <div class="w-full flex justify-end items-center">
                    <span class="flex items-center gap-2 ml-4 w-full justify-end">
                        <i class="pi pi-search"></i>
                        <InputText v-model="filters['global'].value" placeholder="Buscar..." />
                    </span>
                </div>
            </template>

            <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />

            <Column field="center_code" header="Código" sortable class="min-w-40">
                <template #body="{ data }">{{ data.center_code || data.code }}</template>
            </Column>

            <Column field="center_name" header="Nombre" sortable class="min-w-60">
                <template #body="{ data }">{{ data.center_name || data.name }}</template>
            </Column>

            <Column field="date_created" header="Fecha de creación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_created)) }}
                </template>
            </Column>

            <Column field="date_updated" header="Última modificación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_updated)) }}
                </template>
            </Column>

            <Column field="status" header="Estado" sortable :showFilterMenu="false" class="min-w-35">
                <template #body="{ data }">
                    <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
                </template>
            </Column>
        </DataTable>

        <Dialog class="w-160" v-model:visible="showDialogDelete" modal header="Confirmación de eliminación">
            <span class="text-surface-500 dark:text-surface-400 text-lg block mb-2">
                ¿Desea dar de baja o eliminar definitivamente los registros seleccionados? Esta acción es irreversible para
                eliminación.
            </span>
            <template #footer>
                <div class="flex flex-col sm:flex-row justify-end gap-2">
                    <Button label="Cancelar" outlined severity="secondary" @click="showDialogDelete = false" autofocus />
                    <Button label="Dar de baja" severity="danger" icon="pi pi-ban" @click="confirmDelete(true)" />
                    <Button label="Eliminar definitivamente" icon="pi pi-trash" severity="primary" @click="confirmDelete(false)" />
                </div>
            </template>
        </Dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, onBeforeMount } from 'vue';
import { useToast } from 'primevue/usetoast';
import { useRouter } from 'vue-router';
// @ts-ignore
import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';
import Toolbar from 'primevue/toolbar';
import Button from 'primevue/button';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import InputText from 'primevue/inputtext';
import Tag from 'primevue/tag';
import Dialog from 'primevue/dialog';
import { FilterMatchMode } from '@primevue/core';
import { useErrorHandler } from '@/composables/useErrorHandler';
// @ts-ignore
import CenterReferenceService from '@/modules/sap/services/CenterReferenceService';

const router = useRouter();
const toast = useToast();
const { handleError } = useErrorHandler();

const listRef = ref(null);
const listado = ref<any[]>([]);
const selecteds = ref<any[]>([]);
const filters = ref<any>({});
const loading = ref(false);
const showDialogDelete = ref(false);

onBeforeMount(async () => {
    try {
        initFilters();
        loading.value = true;
        const data = await CenterReferenceService.getAll();
        listado.value = data;
    } catch (e) {
        handleError(e, 'No se pudieron cargar los centros de referencia');
    } finally {
        loading.value = false;
    }
});

const initFilters = () => {
    filters.value = {
        global: { value: null, matchMode: FilterMatchMode.CONTAINS }
    };
};

function openNew() {
    router.push({ name: 'configuracion-maestros-centro-form' });
}

function editar(item: any) {
    router.push({ name: 'configuracion-maestros-centro-form', params: { id: item.id } });
}

function openDialogDelete() {
    showDialogDelete.value = true;
}

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        if (soft) {
            await Promise.all(
                selecteds.value.map(async (model: any) => {
                    const payload = {
                        ...model,
                        status: 'I',
                        user_updated: 'system',
                        date_updated: new Date().toISOString()
                    };
                    return CenterReferenceService.update(model.id, payload);
                })
            );
            toast.add({
                severity: 'success',
                summary: 'Operación exitosa',
                detail: 'Centros de referencia dados de baja.',
                life: 3000
            });
        } else {
            await Promise.all(selecteds.value.map((m: any) => CenterReferenceService.deleteFinal(m.id)));
            toast.add({
                severity: 'success',
                summary: 'Operación exitosa',
                detail: 'Centros de referencia eliminados.',
                life: 3000
            });
        }
        const data = await CenterReferenceService.getAll();
        listado.value = data;
        selecteds.value = [];
    } catch (e) {
        handleError(e, 'No se pudo completar la operación.');
    } finally {
        loading.value = false;
    }
}
</script>
