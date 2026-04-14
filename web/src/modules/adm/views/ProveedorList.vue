<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Proveedores' }, { label: 'Listado' }]"
    />
    <div class="card">
        <div class="fixed-buttons-list">
            <Toolbar class="!p-2 !rounded-2xl" style="padding: 0; background: transparent">
                <template #start>
                    <Button
                        label="Nuevo"
                        icon="pi pi-plus"
                        severity="primary"
                        class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                        @click="openNew"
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
            :globalFilterFields="['nombre', 'nit', 'status']"
            showGridlines
            scrollable
            scroll-height="calc(100vh - 325px)"
        >
            <template #header>
                <div class="w-full flex justify-end items-center gap-2 pr-2">
                    <i class="pi pi-search" />
                    <InputText v-model="filters['global'].value" placeholder="Buscar nombre, NIT o estado..." />
                </div>
            </template>

            <Column frozen selectionMode="multiple" headerStyle="width:3rem" :exportable="false" />

            <Column field="nombre" header="Nombre" sortable class="min-w-80" />
            <Column field="nit" header="NIT" sortable class="min-w-40">
                <template #body="{ data }">
                    <span class="font-mono">{{ data.nit }}</span>
                </template>
            </Column>

            <Column field="date_created" header="Creación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_created)) }}
                </template>
            </Column>

            <Column field="date_updated" header="Última modificación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_updated)) }}
                </template>
            </Column>

            <Column field="status" header="Estado" sortable class="min-w-35">
                <template #body="{ data }">
                    <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
                </template>
            </Column>
        </DataTable>

        <ProveedorFormDialog v-model:visible="showForm" :editId="editId" @saved="onSaved" />

        <Dialog class="w-160" v-model:visible="showDialogDelete" modal header="Confirmación de eliminación">
            <span class="text-surface-500 dark:text-surface-400 text-lg block mb-2">
                ¿Desea eliminar definitivamente los proveedores seleccionados? Esta acción es irreversible.
            </span>
            <template #footer>
                <div class="flex justify-end gap-2">
                    <Button label="Cancelar" outlined severity="secondary" @click="showDialogDelete = false" autofocus />
                    <Button label="Eliminar" severity="danger" icon="pi pi-trash" @click="confirmDelete()" />
                </div>
            </template>
        </Dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, onBeforeMount } from 'vue';
import { useToast } from 'primevue/usetoast';
// @ts-ignore
import { useRouter } from 'vue-router';
import { FilterMatchMode } from '@primevue/core';
import { Column } from 'primevue';
import Breadcrumb from 'primevue/breadcrumb';

// @ts-ignore
import utils from '@/utils/utils';
// @ts-ignore
import service from '../services/ProveedorServices';

import ProveedorFormDialog from '@/modules/gastos/components/ProveedorFormDialog.vue';
import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

const router = useRouter();
const toast = useToast();

const listRef = ref(null);

const showForm = ref(false);
const editId = ref<number | null>(null);
const listado = ref<any[]>([]);

const selecteds = ref<any[]>([]);
const filters = ref<any>({});
const loading = ref(true);

const showDialogDelete = ref(false);

onBeforeMount(async () => {
    try {
        initFilters();
        await cargarListado();
    } catch (e) {
        handleError(e, 'No se pudieron cargar los proveedores');
    } finally {
        loading.value = false;
    }
});

const initFilters = () => {
    filters.value = { global: { value: null, matchMode: FilterMatchMode.CONTAINS } };
};

async function reload() {
    listado.value = await service.list();
}

function editar(item: any) {
    editId.value = item.id;
    showForm.value = true;

    //router.push({ name: 'proveedor-form', params: { id: item.id } });
}

async function cargarListado() {
    listado.value = await service.list();
}

function openNew() {
    editId.value = null;
    showForm.value = true;
    //router.push({ name: 'proveedor-form' });
}

function onSaved() {
    reload();
}

function openDialogDelete() {
    if (!selecteds.value.length) {
        toast.add({ severity: 'warn', summary: 'Sin selección', detail: 'Seleccione al menos un proveedor.', life: 3000 });
        return;
    }
    showDialogDelete.value = true;
}

async function confirmDelete() {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        await Promise.all(selecteds.value.map((p: any) => service.remove(p.id)));
        toast.add({ severity: 'success', summary: 'Eliminación exitosa', detail: 'Registros eliminados.', life: 3000 });
        await cargarListado();
        selecteds.value = [];
    } catch (e) {
        handleError(e, { summary: 'No se pudo eliminar', fallback: 'Intente nuevamente.' });
    } finally {
        loading.value = false;
    }
}
</script>
