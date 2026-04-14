<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{
            icon: 'pi pi-home',
            route: '/'
        }"
        :model="[{ label: 'Administración' }, { label: 'Roles' }, { label: 'Listado' }]"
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
                            :disabled="selecteds.length !== 1 || isProtected(selecteds[0])"
                            @click="editar(selecteds[0])"
                            class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                        />
                        <Button
                            label="Eliminar"
                            icon="pi pi-trash"
                            severity="danger"
                            :disabled="!selecteds.length || selecteds.some(isProtected)"
                            @click="openDialogDelete(false)"
                            class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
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
            :globalFilterFields="['nombre', 'descripcion', 'estado']"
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

            <Column field="nombre" header="Nombre" sortable class="min-w-60">
                <template #body="{ data }">
                    {{ data.nombre }}
                </template>
            </Column>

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

            <Column field="estado" header="Estado" sortable :showFilterMenu="false" class="min-w-35">
                <template #body="{ data }">
                    <Tag :value="data.estado == 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.estado)" />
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
import { ref, onBeforeMount, watch } from 'vue';
import { useToast } from 'primevue/usetoast';
import { useRouter } from 'vue-router';

import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';

import servicesRoles from '@/modules/adm/services/RolesServices';
import { FilterMatchMode } from '@primevue/core';
import { Column } from 'primevue';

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
const deletingItem = ref<any>(null);
const isSoftDelete = ref<boolean>(true);

// 🔒 Rol protegido
const PROTECTED_ROLE = 'SUPERADMIN';
const isProtected = (r: any) => ((r?.nombre ?? '') + '').toUpperCase() === PROTECTED_ROLE;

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
    const data = await servicesRoles.getAll();
    listado.value = data;
}

function openNew() {
    router.push({ name: 'roles-form' });
}

// 🛡️ Bloquea edición de SUPERADMIN
function editar(param: any) {
    if (isProtected(param)) {
        toast.add({
            severity: 'warn',
            summary: 'Acción no permitida',
            detail: 'El rol SUPERADMIN no puede editarse.',
            life: 4000
        });
        return;
    }
    router.push({ name: 'roles-form', params: { id: param.id } });
}

// 🛡️ Bloquea abrir diálogo si hay SUPERADMIN seleccionado
function openDialogDelete(item: any) {
    if (selecteds.value.some(isProtected)) {
        toast.add({
            severity: 'warn',
            summary: 'Acción no permitida',
            detail: 'El rol SUPERADMIN no puede eliminarse.',
            life: 4000
        });
        return;
    }
    deletingItem.value = item;
    showDialogDelete.value = true;
}

// 🛡️ Doble verificación antes de eliminar (bulk)
async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        if (selecteds.value.some(isProtected)) {
            toast.add({
                severity: 'warn',
                summary: 'Acción no permitida',
                detail: 'El rol SUPERADMIN no puede eliminarse.',
                life: 4000
            });
            return;
        }

        if (soft) {
            // Dar de baja: estado = 'I'
            await Promise.all(
                selecteds.value.map(async (model: any) => {
                    const payload = { ...model, estado: 'I', user_updated: 'system', date_updated: new Date().toISOString() };
                    return await servicesRoles.update(model.id, payload);
                })
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Roles dados de baja.', life: 3000 });
        } else {
            // Eliminación definitiva
            await Promise.all(selecteds.value.map(async (model: any) => await servicesRoles.deleteFinal(model.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Roles eliminados.', life: 3000 });
        }

        await cargarListado();
        selecteds.value = [];
    } catch (e) {
        handleError(e, { summary: 'No se puede eliminar', fallback: 'No se pudo completar la operación.' });
    } finally {
        loading.value = false;
    }
}

// (Si usas borrado individual con deletingItem)
async function confirmDeleteUnique(soft: boolean) {
    try {
        loading.value = true;
        isSoftDelete.value = soft;
        showDialogDelete.value = false;

        if (isProtected(deletingItem.value)) {
            toast.add({
                severity: 'warn',
                summary: 'Acción no permitida',
                detail: 'El rol SUPERADMIN no puede eliminarse.',
                life: 4000
            });
            return;
        }

        if (isSoftDelete.value) {
            const payload = {
                ...deletingItem.value,
                estado: 'I',
                user_updated: 'system',
                date_updated: new Date().toISOString()
            };
            await servicesRoles.update(deletingItem.value.id, payload);
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Se dio de baja correctamente.', life: 3000 });
        } else {
            await servicesRoles.deleteFinal(deletingItem.value.id);
            toast.add({
                severity: 'success',
                summary: 'Operación exitosa',
                detail: 'Registro eliminado definitivamente.',
                life: 3000
            });
        }

        await cargarListado();
    } catch (e) {
        handleError(e, { summary: 'No se puede eliminar', fallback: 'No se pudo completar la operación.' });
    } finally {
        loading.value = false;
    }
}

// 🧹 Si alguien selecciona SUPERADMIN, lo quitamos y avisamos
watch(
    selecteds,
    (val) => {
        const cleaned = val.filter((r: any) => !isProtected(r));
        if (cleaned.length !== val.length) {
            selecteds.value = cleaned;
            toast.add({
                severity: 'warn',
                summary: 'Acción no permitida',
                detail: 'El rol SUPERADMIN no puede editarse ni eliminarse.',
                life: 4000
            });
        }
    },
    { deep: true }
);
</script>
