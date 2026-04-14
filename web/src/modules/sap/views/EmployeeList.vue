<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Empleados' }, { label: 'Listado' }]"
    />

    <div class="card">
        <!-- Toolbar para acciones -->
        <div class="fixed-buttons-list">
            <Toolbar class="!p-2 !rounded-2xl" style="padding: 0; background: transparent">
                <template #start>
                   <!--  <Button
                        label="Nuevo"
                        icon="pi pi-plus"
                        severity="primary"
                        @click="openNew"
                        class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    /> -->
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

        <!-- DataTable de Business Partners -->
        <DataTable
            responsiveLayout="stack"
            v-model:filters="filters"
            v-model:selection="selecteds"
            :value="listado"
            dataKey="id"
            :loading="loading"
            paginator
            :rows="10"
            :rowsPerPageOptions="[10, 20, 50, 100]"

            :globalFilterFields="['full_name', 'ci', 'mail', 'status']"
            showGridlines
            scrollable
            scroll-height="calc(100vh - 325px)"
        >
            <template #header>
                <div class="hidden md:inline-block w-full">
                    <div class="flex justify-between items-center">
                        <Button
                            class="mr-2 [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            type="button"
                            icon="pi pi-filter-slash"
                            label="Limpiar"
                            outlined
                            @click="clearFilter"
                        />
                        <span class="flex items-center gap-2">
                            <i class="pi pi-search"></i>
                            <InputText v-model="filters['global'].value" placeholder="Buscar..." />
                        </span>
                    </div>
                </div>
            </template>

            <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />

            <!-- Todas las columnas según tu tabla -->
            <Column field="full_name" header="Nombre" sortable class="min-w-45" />
            <Column field="identification_number" header="Carnet" sortable class="min-w-45" />
            <Column field="mail" header="Email" sortable class="min-w-20" />
            <Column field="phone_number" header="Teléfono" sortable class="min-w-15" />
            <Column field="bank_account" header="Cuenta Bancaria" sortable class="min-w-45" />
            <Column field="associated_account" header="Cuenta Asociada" sortable class="min-w-45" />
            <Column field="status" header="Estado" :showFilterMenu="false" class="min-w-8">
                <template #body="{ data }">
                    <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
                </template>
            </Column>

        </DataTable>

        <!-- Diálogo de confirmación -->
        <Dialog class="w-160" v-model:visible="showDialogDelete" modal header="Confirmación de eliminación">
            <span class="text-surface-500 dark:text-surface-400 text-lg block mb-2">
                ¿Desea dar de baja o eliminar definitivamente {{ selecteds.length }} registro(s)? Esta acción es irreversible.
            </span>
            <template #footer>
                <Button label="Cancelar" outlined severity="secondary" @click="showDialogDelete = false" autofocus />
                <Button label="Dar de baja" icon="pi pi-ban" severity="danger" @click="confirmDelete(true)" />
                <Button label="Eliminar" icon="pi pi-trash" severity="primary" @click="confirmDelete(false)" />
            </template>
        </Dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { FilterMatchMode } from '@primevue/core';
import { useToast } from 'primevue/usetoast';
import { useRouter } from 'vue-router';
import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';
import { Column } from 'primevue';

import Tag from 'primevue/tag';

import empleadoService from '@/modules/sap/services/EmpleadoService';

const listado = ref<any[]>([]);
const loading = ref(true);
const selecteds = ref<any[]>([]);
const filters = ref<any>({});
const showDialogDelete = ref(false);
const isSoftDelete = ref(true);

const router = useRouter();
const toast = useToast();

function initFilters() {
    filters.value = {
        global: { value: null, matchMode: FilterMatchMode.CONTAINS },
        status: { value: null, matchMode: FilterMatchMode.EQUALS }
    };
}
initFilters();

onMounted(async () => {
    try {
        listado.value = await empleadoService.getAll();
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar socios de negocio', life: 3000 });
    } finally {
        loading.value = false;
    }
});

const clearFilter = () => initFilters();
const openNew = () => router.push({ name: 'configuracion-maestro-empleados-form' });
const editar = (item: any) => router.push({ name: 'configuracion-maestro-empleados-form', params: { id: item.id } });

function openDialogDelete(soft: boolean) {
    isSoftDelete.value = soft;
    showDialogDelete.value = true;
}

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;

    try {
        if (soft) {
            await Promise.all(
                selecteds.value.map((model) =>
                    empleadoService.update(model.id, {
                        ...model,
                        status: 'I',
                        user_updated: 'system',
                        date_updated: new Date().toISOString()
                    }))
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Empleados dados de baja.', life: 3000 });
        } else {
            await Promise.all(selecteds.value.map((m) => empleadoService.deleteFinal(m.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Empleados eliminados.', life: 3000 });
        }
        listado.value = await empleadoService.getAll();
        selecteds.value = [];
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo completar la operación.', life: 3000 });
    } finally {
        loading.value = false;
    }
}
</script>
