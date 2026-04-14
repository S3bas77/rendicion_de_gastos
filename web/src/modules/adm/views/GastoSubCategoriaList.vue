<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Gastos' }, { label: 'Subcategorías' }, { label: 'Listado' }]"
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
                                <InputText v-model="filters['global'].value" placeholder="Buscar por nombre" />
                            </span>
                        </div>
                    </div>
                </div>
            </template>

            <Column frozen selectionMode="multiple" headerStyle="width: 3rem" :exportable="false" />

            <Column field="name" header="Nombre" sortable class="min-w-56">
                <template #body="{ data }">
                    {{ data.name }}
                </template>
            </Column>

            <Column field="gasto_categoria_id" header="Categoría" sortable class="min-w-48">
                <template #body="{ data }">
                    {{ data.gasto_categoria?.name }}
                </template>
            </Column>

            <Column field="cuenta_contable_nro" header="Nro. Cuenta Contable" sortable class="min-w-56">
                <template #body="{ data }">
                    {{ data.cuenta_contable_nro }}
                </template>
            </Column>

            <!--
            <Column field="cuenta_contable_id" header="Cuenta contable" sortable class="min-w-72">
                <template #body="{ data }">
                    <div class="flex flex-col">
                        <span>{{ data.cuenta_contable?.account_name }}</span>
                        <small class="opacity-70">{{ data.cuenta_contable?.account_code }}</small>
                    </div>
                </template>
            </Column>


            <Column field="date_created" header="Creación" sortable dataType="date" class="min-w-48">
                <template #body="{ data }">
                    {{ data.date_created ? utils.formatDateMinutes(new Date(data.date_created)) : '—' }}
                </template>
            </Column>

            <Column field="date_updated" header="Última modificación" sortable dataType="date" class="min-w-48">
                <template #body="{ data }">
                    {{ data.date_updated ? utils.formatDateMinutes(new Date(data.date_updated)) : '—' }}
                </template>
            </Column>
            -->

            <Column field="status" header="Estado" sortable :showFilterMenu="false" class="min-w-36">
                <template #body="{ data }">
                    <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
                </template>
            </Column>
        </DataTable>

        <Dialog class="w-160" v-model:visible="showDialogDelete" modal header="Confirmación de eliminación">
            <span class="text-surface-500 dark:text-surface-400 text-lg block mb-2">
                ¿Desea dar de baja (estado <b>I</b>) o eliminar definitivamente las subcategorías seleccionadas? Esta acción es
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

// @ts-ignore
import utils from '@/utils/utils';
// @ts-ignore
import subcatSvc from '../services/GastoSubCategoriaServices';
// @ts-ignore
import categoriaSvc from '../services/GastoCategoriaServices';
// @ts-ignore
import cuentaSvc from '../services/CuentaContableServices';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

const router = useRouter();
const toast = useToast();

const listRef = ref(null);
const listado = ref<any[]>([]);
const selecteds = ref<any[]>([]);

const filters = ref<any>({});
const loading = ref(true);

// combos/filtros
const categoriaOptions = ref<any[]>([]);
const cuentaOptions = ref<any[]>([]);
const filtroCategoria = ref<number | null>(null);
const filtroCuenta = ref<number | null>(null);

const showDialogDelete = ref(false);

// ===== lifecycle =====
onBeforeMount(async () => {
    try {
        initFilters();
        await cargarCombos();
        await cargarListado();
        loading.value = true;
    } catch (e) {
        handleError(e, 'No se pudieron cargar las subcategorías');
    } finally {
        loading.value = false;
    }
});

const initFilters = () => {
    filters.value = { global: { value: null, matchMode: FilterMatchMode.CONTAINS } };
};

async function cargarCombos() {
    const cats = await categoriaSvc.getActive();
    const cuentasRes = await cuentaSvc.list();
    categoriaOptions.value = Array.isArray(cats) ? cats : [];
    cuentaOptions.value = Array.isArray(cuentasRes?.rows) ? cuentasRes.rows : [];
}

async function cargarListado() {
    // Si más adelante activas paginado server-side, adapta a { page, size, q, categoriaID, cuentaID }
    const res = await subcatSvc.list({
        categoriaID: filtroCategoria.value || undefined,
        cuentaID: filtroCuenta.value || undefined
    });
    listado.value = Array.isArray(res?.rows) ? res.rows : res || [];
}

function openNew() {
    router.push({ name: 'gastos-subcategoria-form' });
}

function editar(item: any) {
    router.push({ name: 'gastos-subcategoria-form', params: { id: item.id } });
}

function openDialogDelete() {
    if (!selecteds.value.length) {
        toast.add({ severity: 'warn', summary: 'Sin selección', detail: 'Seleccione al menos una subcategoría.', life: 3000 });
        return;
    }
    showDialogDelete.value = true;
}

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        if (soft) {
            // Dar de baja => status = 'I'
            await Promise.all(
                selecteds.value.map(async (model: any) => {
                    const payload = { ...model, status: 'I' };
                    return await subcatSvc.update(model.id, payload);
                })
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Subcategorías dadas de baja.', life: 3000 });
        } else {
            // Eliminación definitiva
            await Promise.all(selecteds.value.map(async (model: any) => await subcatSvc.remove(model.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Subcategorías eliminadas.', life: 3000 });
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

// refrescar al cambiar filtros
watch([filtroCategoria, filtroCuenta], async () => {
    await cargarListado();
});

// limpieza defensiva de selección
watch(
    selecteds,
    (val) => {
        selecteds.value = val;
    },
    { deep: true }
);
</script>
