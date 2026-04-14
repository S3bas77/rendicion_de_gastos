<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Proyectos' }, { label: 'Listado' }]"
    />

    <div class="card">
        <Toolbar class="!p-2 !rounded-2xl mb-2" style="background: transparent">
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
                        :disabled="selected.length !== 1"
                        @click="edit(selected[0])"
                    />
                    <Button
                        label="Eliminar"
                        icon="pi pi-trash"
                        severity="danger"
                        :disabled="!selected.length"
                        @click="confirmDelete(selected)"
                    />
                </div>
            </template>
        </Toolbar>

        <DataTable
            v-model:selection="selected"
            :value="projects"
            dataKey="id"
            :loading="loading"
            paginator
            :rows="10"
            :rowsPerPageOptions="[10, 20, 50]"
            responsiveLayout="stack"
            showGridlines
            scrollable
            scroll-height="calc(100vh - 300px)"
            filterDisplay="row"
            :globalFilterFields="['u_regional', 'u_clien_code', 'u_clien_nom', 'name', 'subject_full_name']"
        >
            <template #header>
                <div class="flex justify-between items-center">
                    <Button
                        type="button"
                        icon="pi pi-filter-slash"
                        label="Limpiar"
                        outlined
                        @click="clearFilter"
                        class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                    />
                    <span class="flex items-center gap-2">
                        <i class="pi pi-search"></i>
                        <InputText v-model="filters['global'].value" placeholder="Buscar..." />
                    </span>
                </div>
            </template>

            <Column selectionMode="multiple" headerStyle="width:3rem" :exportable="false" />
            <Column field="u_regional" header="Unidad Negocio" class="min-w-15" sortable />
            <Column field="u_clien_code" header="ID Cliente" class="min-w-15" sortable />
            <Column
                field="client_label"
                header="Cliente"
                class="min-w-45"
                :body="(row) => `${row.u_clien_code} - ${row.u_clien_nom}`"
                sortable
            />
            <Column field="name" header="Asunto" class="min-w-45" sortable />
            <Column
                field="subject_full_name"
                header="Asunto Completo"
                class="min-w-60"
                :body="(row) => `${row.code} - ${row.name}`"
                sortable
            />
            <Column field="active" header="Estado" class="min-w-15" :body="(row) => (row.active ? 'Activo' : 'Inactivo')" sortable />
            <Column field="u_soc_responsable" header="Responsable" class="min-w-30" sortable />
            <Column field="practice_label" header="Área Práctica" class="min-w-30" :body="(row) => row.u_area_proyecto" sortable />
            <Column field="u_tipo_honorario" header="Tipo Servicio" class="min-w-30" sortable />
            <Column
                field="u_gasto_reembolsable"
                header="Reembolsables"
                class="min-w-15"
                :body="(row) => (row.u_gasto_reembolsable ? 'Sí' : 'No')"
                sortable
            />
            <Column field="u_estado" header="Estado Facturación" class="min-w-15" :body="(row) => row.u_estado" sortable />
        </DataTable>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import ProjectService from '@/modules/sap/services/ProjectService';

import { FilterMatchMode } from '@primevue/core';

const projects = ref([] as any[]);
const selected = ref<any[]>([]);
const loading = ref(true);
const filters = ref<any>({ global: { value: null, matchMode: FilterMatchMode.CONTAINS } });

function clearFilter() {
    filters.value.global.value = null;
}

onMounted(async () => {
    loading.value = true;
    try {
        projects.value = await ProjectService.getAll();
    } finally {
        loading.value = false;
    }
});

function openNew() {
    // navegar a formulario nuevo
}

function edit(item: any) {
    // navegar a formulario edición
}

function confirmDelete(items: any[]) {
    // lógica de borrado
}
</script>
