<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Categorías' }, { label: 'Listado' }]"
    />

    <div class="card">
        <!-- Toolbar -->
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
            :globalFilterFields="['name', 'status']"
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

            <Column field="name" header="Nombre" sortable class="min-w-60">
                <template #body="{ data }">
                    {{ data.name || '—' }}
                </template>
            </Column>

            <Column field="date_created" header="Creación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ data.date_created ? utils.formatDateMinutes(new Date(data.date_created)) : '—' }}
                </template>
            </Column>

            <Column field="date_updated" header="Última modificación" sortable dataType="date" class="min-w-50">
                <template #body="{ data }">
                    {{ data.date_updated ? utils.formatDateMinutes(new Date(data.date_updated)) : '—' }}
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
                ¿Desea dar de baja (estado <b>I</b>) o eliminar definitivamente las categorías seleccionadas? Esta acción es
                irreversible para eliminación.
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
import { ref, onBeforeMount, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { FilterMatchMode } from '@primevue/core';

import utils from '@/utils/utils';
import categoriaSvc from '@/modules/adm/services/GastoCategoriaServices';
import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

const router = useRouter();
const toast = useToast();

const listRef = ref(null);
const listado = ref<any[]>([]);
const selecteds = ref<any[]>([]);

const filters = ref<any>({});
const loading = ref(true);

const showDialogDelete = ref(false);

// ===== lifecycle =====
onBeforeMount(async () => {
    try {
        initFilters();
        await cargarListado();
        loading.value = true;
    } catch (e) {
        handleError(e, 'No se pudieron cargar las categorías');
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
    // Si usas paginación server-side, puedes pasar { page, size, q, status }
    const res = await categoriaSvc.list();
    listado.value = Array.isArray(res?.rows) ? res.rows : res || [];
}

function openNew() {
    router.push({ name: 'gastos-categoria-form' });
}

function editar(item: any) {
    router.push({ name: 'gastos-categoria-form', params: { id: item.id } });
}

function openDialogDelete() {
    if (!selecteds.value.length) {
        toast.add({ severity: 'warn', summary: 'Sin selección', detail: 'Seleccione al menos una categoría.', life: 3000 });
        return;
    }
    showDialogDelete.value = true;
}

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        if (soft) {
            // Dar de baja => status = 'I' mediante update
            await Promise.all(
                selecteds.value.map(async (model: any) => {
                    const payload = { ...model, status: 'I' };
                    return await categoriaSvc.update(model.id, payload);
                })
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Categorías dadas de baja.', life: 3000 });
        } else {
            // Eliminación definitiva
            await Promise.all(selecteds.value.map(async (model: any) => await categoriaSvc.remove(model.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Categorías eliminadas.', life: 3000 });
        }

        await cargarListado();
        selecteds.value = [];
    } catch (e) {
        handleError(e, {
            summary: 'No se pudo completar la operación',
            fallback: 'Intente nuevamente o contacte al administrador.'
        });
    } finally {
        loading.value = false;
    }
}

// Limpieza defensiva de selección (si luego decides proteger ciertas filas)
watch(
    selecteds,
    (val) => {
        selecteds.value = val;
    },
    { deep: true }
);
</script>
