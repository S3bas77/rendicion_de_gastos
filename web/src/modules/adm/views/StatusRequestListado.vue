<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{
            icon: 'pi pi-home',
            route: '/'
        }"
        :model="[{ label: 'Administración' }, { label: 'Estados de solicitud' }, { label: 'Listado' }]"
    />
    <div class="card">
        <!-- Toolbar para acciones -->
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
                            @click="openDialogDelete(false)"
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
            :globalFilterFields="['orden', 'descripcion', 'activo']"
            showGridlines
            scrollable
            scroll-height="calc(100vh - 325px)"
        >
            <template #header>
                <div class="w-full">
                    <div class="flex justify-between items-center">
                        <div class="ml-4 w-full flex items-center justify-end">
                            <span class="flex items-center gap-2">
                                <i class="pi pi-search"></i>
                                <InputText v-model="filters['global'].value" placeholder="Buscar..." />
                            </span>
                        </div>
                    </div>
                </div>
            </template>

            <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />
            <Column field="descripcion" header="Descripcón" sortable class="min-w-100">
                <template #body="{ data }">
                    {{ data.descripcion }}
                </template>
            </Column>

            <Column field="date_created" header="Fecha de creación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_created)) }}
                </template>
            </Column>

            <Column field="date_updated" header="Ultima modificación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_updated)) }}
                </template>
            </Column>

            <Column field="status" header="Estado" sortable :showFilterMenu="false" class="min-w-35">
                <template #body="{ data }">
                    <Tag :value="data.status == 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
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

import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';

import { FilterMatchMode } from '@primevue/core';
import { Column } from 'primevue';

import { useErrorHandler } from '@/composables/useErrorHandler';
import statusRequestService from '@/modules/adm/services/StatusRequestServices';
const { handleError } = useErrorHandler();

const router = useRouter();
const toast = useToast();

const listRef = ref(null);
const listado = ref([]);
const selecteds = ref([]);

const filters = ref({});
const loading = ref(true);

const showDialogDelete = ref(false);
const deletingItem = ref<any>(null);
const isSoftDelete = ref<boolean>(true);

onBeforeMount(async () => {
    try {
        initFilters();
        await cargarListado();
        loading.value = true;
    } catch (e) {
        handleError(e, 'No se pudieron cargar los estados');
    } finally {
        loading.value = false;
    }
});

const initFilters = () => {
    filters.value = {
        global: { value: null, matchMode: FilterMatchMode.CONTAINS }
    };
};

async function cargarListado() {
    const data = await statusRequestService.getAll();
    listado.value = data;
}

function openNew() {
    router.push({ name: 'status-form' });
}

function editar(param) {
    router.push({ name: 'status-form', params: { id: param.id } });
}

function openDialogDelete(item) {
    deletingItem.value = item;
    showDialogDelete.value = true;
}

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        if (soft) {
            // Dar de baja: cambiar estado a I
            await Promise.all(
                selecteds.value.map(async (model) => {
                    const payload = { ...model, estado: 'I', user_updated: 'system', date_updated: new Date().toISOString() };
                    return await statusRequestService.update(model.id, payload);
                })
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Estados dados de baja.', life: 3000 });
        } else {
            // Eliminación definitiva
            await Promise.all(selecteds.value.map(async (model) => await statusRequestService.deleteFinal(model.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Estados eliminados.', life: 3000 });
        }

        cargarListado();
        selecteds.value = [];
    } catch (e) {
        handleError(e, 'No se pudo completar la operación.');
    } finally {
        loading.value = false;
    }
}
</script>
