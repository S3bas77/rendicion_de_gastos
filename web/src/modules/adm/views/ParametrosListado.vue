<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{
            icon: 'pi pi-home',
            route: '/'
        }"
        :model="[{ label: 'Administración' }, { label: 'Parametros' }, { label: 'Listado' }]"
    />
    <div class="card">
        <!-- Toolbar para acciones -->
        <div class="fixed-buttons-list">
            <Toolbar class="!p-2 !rounded-2xl" style="padding: 0; background: transparent">
                <template #start>
                    <!--
                    <Button
                        label="Nuevo"
                        icon="pi pi-plus"
                        severity="primary"
                        @click="openNew"
                        class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    />-->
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
                        <!--
                        <Button
                            label="Eliminar"
                            icon="pi pi-trash"
                            severity="danger"
                            :disabled="!selecteds.length"
                            @click="openDialogDelete(false)"
                        />-->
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
            :globalFilterFields="['id', 'grupo', 'codigo', 'descripcion', 'valor', 'tipo', 'editable', 'activo', 'user_created']"
            showGridlines
            scrollable
            scroll-height="calc(100vh - 325px)"
        >
            <!-- Búsqueda global -->
            <template #header>
                <div class="w-full flex justify-end items-center">
                    <i class="pi pi-search mr-2" />
                    <InputText v-model="filters['global'].value" placeholder="Buscar..." />
                </div>
            </template>

            <!-- Selección múltiple -->
            <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />

            <!-- Columnas según tu JSON -->
            <Column field="id" header="ID" sortable class="min-w-10">
                <template #body="{ data }">
                    {{ data.id }}
                </template>
            </Column>

            <Column field="grupo" header="Grupo" sortable class="min-w-60">
                <template #body="{ data }">
                    {{ data.grupo }}
                </template>
            </Column>

            <Column field="codigo" header="Código" sortable class="min-w-60">
                <template #body="{ data }">
                    {{ data.codigo }}
                </template>
            </Column>

            <Column field="descripcion" header="Descripción" sortable class="min-w-100">
                <template #body="{ data }">
                    {{ data.descripcion }}
                </template>
            </Column>

            <Column field="valor" header="Valor" sortable class="min-w-160 max-w-160 overflow-hidden text-ellipsis white-space-nowrap">
                <template #body="{ data }">
                    <span class="block overflow-hidden text-ellipsis whitespace-nowrap">
                        {{ data.valor }}
                    </span>
                </template>
            </Column>

            <!--<Column field="tipo" header="Tipo" sortable class="min-w-50">
                <template #body="{ data }">
                    {{ data.tipo }}
                </template>
            </Column>

            <Column field="editable" header="Editable" sortable class="min-w-40">
                <template #body="{ data }">
                    {{ data.editable }}
                </template>
            </Column>

            <Column field="activo" header="Estado" sortable class="min-w-40">
                <template #body="{ data }">
                    <Tag :value="data.estado == 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.estado)" />
                </template>
            </Column>

            <Column field="user_created" header="Creado por" sortable class="min-w-60">
                <template #body="{ data }">
                    {{ data.user_created }}
                </template>
            </Column>

            <Column field="date_created" header="Fecha Creación" sortable dataType="date" class="min-w-60">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_created)) }}
                </template>
            </Column>

            <Column field="user_updated" header="Modificado por" sortable class="min-w-60">
                <template #body="{ data }">
                    {{ data.user_updated || '—' }}
                </template>
            </Column>

            <Column field="date_updated" header="Fecha Modificación" sortable dataType="date" class="min-w-60">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(new Date(data.date_updated)) }}
                </template>
            </Column>
            -->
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
import { useRoute, useRouter } from 'vue-router';

import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';

import servicesPermisos from '@/modules/adm/services/ParametrosService';
import { FilterMatchMode } from '@primevue/core';
import { Column } from 'primevue';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

const route = useRoute();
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
        handleError(e, 'No se pudieron cargar los parámetros');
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
    const data = await servicesPermisos.getAll();
    listado.value = data;

    const grupo = route.params.grupos;
    //   console.log(grupo);
}

function openNew() {
    router.push({ name: 'configuracion-parametros-form' });
}

function editar(param) {
    router.push({ name: 'configuracion-parametros-form', params: { id: param.id } });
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
                    return await servicesPermisos.update(model.id, payload);
                })
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Usuarios dados de baja.', life: 3000 });
        } else {
            // Eliminación definitiva
            await Promise.all(selecteds.value.map(async (model) => await servicesPermisos.deleteFinal(model.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Usuarios eliminados.', life: 3000 });
        }

        cargarListado();
        selecteds.value = [];
    } catch (e) {
        handleError(e, 'No se pudo completar la operación.');
    } finally {
        loading.value = false;
    }
}

async function confirmDeleteUnique(soft: boolean) {
    try {
        loading.value = true;
        isSoftDelete.value = soft;
        showDialogDelete.value = false;

        if (isSoftDelete.value) {
            // Soft-delete: cambio estado a 'I'
            const payload = {
                ...deletingItem.value,
                estado: 'I',
                user_updated: 'system',
                date_updated: new Date().toISOString()
            };
            await servicesPermisos.update(deletingItem.value.id, payload);
            toast.add({
                severity: 'success',
                summary: 'Operación exitosa',
                detail: 'Se dio de baja correctamente.',
                life: 3000
            });
        } else {
            // Hard-delete: llamo al deleteFinal
            await servicesPermisos.deleteFinal(deletingItem.value.id);
            toast.add({
                severity: 'success',
                summary: 'Operación exitosa',
                detail: 'Registro eliminado definitivamente.',
                life: 3000
            });
        }

        // refresco la lista
        await cargarListado();
    } catch (e) {
        handleError(e, 'No se pudo completar la operación.');
    } finally {
        loading.value = false;
    }
}
</script>
