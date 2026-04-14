<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Usuarios' }, { label: 'Listado' }]"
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

        <!-- DataTable de usuarios -->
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
            filterDisplay="row"
            :globalFilterFields="['user_code_sap', 'sap_codigo_empleado', 'username', 'estado']"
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

            <!-- Columnas de datos -->
            <Column field="tipo" header="Tipo de usuario" :showFilterMenu="false" style="min-width: 12rem" class="hidden">
                <template #body="{ data }">
                    <span>
                        {{ data.tipo === 'system' ? 'Usuario de sistema' : data.tipo === 'sap' ? 'Usuario SAP' : 'No definido' }}
                    </span>
                </template>
                <template #filter="{ filterModel, filterCallback }">
                    <MultiSelect
                        class="w-full"
                        v-model="filterModel.value"
                        @change="filterCallback"
                        :options="['system', 'sap']"
                        placeholder="Tipo de usuario"
                        :maxSelectedLabels="1"
                    >
                        <template #option="slotProps">
                            <div class="flex items-center gap-2">
                                <span>{{
                                    slotProps.option === null
                                        ? 'No definido'
                                        : slotProps.option === 'system'
                                          ? 'Usuario de sistema'
                                          : slotProps.option === 'sap'
                                            ? 'Usuario SAP'
                                            : 'No definido'
                                }}</span>
                            </div>
                        </template>
                    </MultiSelect>
                </template>
            </Column>

            <Column field="user_code_sap" header="Código Usuario" style="min-width: 15rem">
                <template #body="{ data }">{{ data.user_code_sap }}</template>
                <template #filter="{ filterModel, filterCallback }">
                    <InputText
                        class="w-full"
                        v-model="filterModel.value"
                        @input="filterCallback"
                        placeholder="Buscar por código Usuario"
                    />
                </template>
            </Column>

            <Column field="sap_codigo_empleado" header="Código SAP" style="min-width: 15rem">
                <template #body="{ data }">{{ data.sap_codigo_empleado }}</template>
                <template #filter="{ filterModel, filterCallback }">
                    <InputText
                        class="w-full"
                        v-model="filterModel.value"
                        @input="filterCallback"
                        placeholder="Buscar por código SAP"
                    />
                </template>
            </Column>

            <Column field="username" header="Nombre usuario" style="min-width: 12rem">
                <template #body="{ data }">{{ data.username }}</template>
                <template #filter="{ filterModel, filterCallback }">
                    <InputText class="w-full" v-model="filterModel.value" @input="filterCallback" placeholder="Buscar por usuario" />
                </template>
            </Column>

            <Column field="correo" header="Correo electrónico" style="min-width: 16rem">
                <template #body="{ data }">{{ data.correo }}</template>
                <template #filter="{ filterModel, filterCallback }">
                    <InputText class="w-full" v-model="filterModel.value" @input="filterCallback" placeholder="Buscar por correo" />
                </template>
            </Column>

            <Column field="date_created" header="Fecha de creación" dataType="date" style="min-width: 14rem">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(data.date_created) }}
                </template>
                <template #filter="{ filterModel, filterCallback }">
                    <DatePicker
                        v-model="filterModel.value"
                        @date-select="filterCallback"
                        dateFormat="dd/mm/yy"
                        class="w-full"
                        placeholder="Seleccione fecha"
                        showIcon
                    />
                </template>
            </Column>

            <Column field="ultimo_inicio" header="Último inicio" dataType="date" style="min-width: 14rem">
                <template #body="{ data }">
                    {{ utils.formatDateMinutes(data.ultimo_inicio) }}
                </template>
                <template #filter="{ filterModel, filterCallback }">
                    <DatePicker
                        v-model="filterModel.value"
                        @date-select="filterCallback"
                        dateFormat="dd/mm/yy"
                        class="w-full"
                        placeholder="Seleccione fecha"
                        showIcon
                    />
                </template>
            </Column>

            <Column field="estado" header="Estado" :showFilterMenu="false" style="min-width: 12rem">
                <template #body="{ data }">
                    <Tag :value="data.estado === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.estado)" />
                </template>
                <template #filter="{ filterModel, filterCallback }">
                    <Select
                        class="w-full"
                        v-model="filterModel.value"
                        @change="filterCallback"
                        :options="['A', 'I']"
                        placeholder="Selecciona estado"
                        :showClear="true"
                    >
                        <template #option="{ option }">
                            <Tag :value="option === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(option)" />
                        </template>
                    </Select>
                </template>
            </Column>
        </DataTable>

        <!-- Diálogo de confirmación -->
        <Dialog class="w-160" v-model:visible="showDialogDelete" modal header="Confirmación de eliminación">
            <span class="text-surface-500 dark:text-surface-400 text-lg block mb-2">
                ¿Desea dar de baja o eliminar definitivamente {{ selecteds.length }} usuario(s) seleccionado(s)? Esta acción es
                irreversible.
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
import { ref, onMounted, watch } from 'vue';
import { FilterMatchMode } from '@primevue/core';
import { useToast } from 'primevue/usetoast';
import { useRouter } from 'vue-router';
import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';
import DatePicker from 'primevue/datepicker';

import servicesUsuario from '@/modules/adm/services/UsuarioServices';
import serviceUsuarioGrupo from '@/modules/adm/services/UsuarioGrupoServices';

import { Column } from 'primevue';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

// Estados y refs
const listado = ref<any[]>([]);
const loading = ref(true);
const selecteds = ref<any[]>([]);
const filters = ref<any>({});
const showDialogDelete = ref(false);

const router = useRouter();
const toast = useToast();

const initFilters = () => {
    filters.value = {
        global: { value: null, matchMode: FilterMatchMode.CONTAINS },
        tipo: { value: null, matchMode: FilterMatchMode.IN },
        user_code_sap: { value: null, matchMode: FilterMatchMode.STARTS_WITH },
        sap_codigo_empleado: { value: null, matchMode: FilterMatchMode.STARTS_WITH },
        username: { value: null, matchMode: FilterMatchMode.STARTS_WITH },
        correo: { value: null, matchMode: FilterMatchMode.STARTS_WITH },
        date_created: { value: null, matchMode: FilterMatchMode.DATE_IS },
        ultimo_inicio: { value: null, matchMode: FilterMatchMode.DATE_IS },
        estado: { value: null, matchMode: FilterMatchMode.EQUALS }
    };
};

initFilters();

// 🔒 Usuario protegido
const PROTECTED_USERNAME = 'ADMIN';
const isProtected = (u: any) => ((u?.username ?? '') + '').toUpperCase() === PROTECTED_USERNAME;

onMounted(async () => {
    try {
        const data = await servicesUsuario.getAll();
        listado.value = data;
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar usuarios', life: 3000 });
    } finally {
        loading.value = false;
    }
});

// Si intentan seleccionar al usuario admin, lo quitamos y avisamos
watch(
    selecteds,
    (val) => {
        const cleaned = val.filter((u: any) => !isProtected(u));
        if (cleaned.length !== val.length) {
            selecteds.value = cleaned;
            toast.add({
                severity: 'warn',
                summary: 'Acción no permitida',
                detail: 'El usuario admin no puede editarse ni eliminarse.',
                life: 4000
            });
        }
    },
    { deep: true }
);

const clearFilter = () => initFilters();
const openNew = () => router.push({ name: 'usuarios-form' });

const editar = (user: any) => {
    if (isProtected(user)) {
        toast.add({
            severity: 'warn',
            summary: 'Acción no permitida',
            detail: 'El usuario admin no puede editarse.',
            life: 4000
        });
        return;
    }
    router.push({ name: 'usuarios-form', params: { id: user.id } });
};

function openDialogDelete(soft: boolean) {
    if (selecteds.value.some(isProtected)) {
        toast.add({
            severity: 'warn',
            summary: 'Acción no permitida',
            detail: 'El usuario admin no puede eliminarse.',
            life: 4000
        });
        return;
    }
    isSoftDelete.value = soft;
    showDialogDelete.value = true;
}

const isSoftDelete = ref(true);

async function confirmDelete(soft: boolean) {
    showDialogDelete.value = false;
    loading.value = true;
    try {
        // Doble verificación
        if (selecteds.value.some(isProtected)) {
            toast.add({
                severity: 'warn',
                summary: 'Acción no permitida',
                detail: 'El usuario admin no puede eliminarse.',
                life: 4000
            });
            return;
        }

        if (soft) {
            // Dar de baja: cambiar estado a I
            await Promise.all(
                selecteds.value.map(async (model: any) => {
                    const payload = { ...model, estado: 'I', user_updated: 'system', date_updated: new Date().toISOString() };
                    return await servicesUsuario.update(model.id, payload);
                })
            );
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Usuarios dados de baja.', life: 3000 });
        } else {
            // Eliminación definitiva
            await Promise.all(selecteds.value.map(async (model: any) => await deleteGrupos(model.id)));
            await Promise.all(selecteds.value.map(async (model: any) => await servicesUsuario.deleteFinal(model.id)));
            toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Usuarios eliminados.', life: 3000 });
        }

        const data = await servicesUsuario.getAll();
        listado.value = data;
        selecteds.value = [];
    } catch (e) {
        handleError(e, 'No se pudo completar la operación.');
    } finally {
        loading.value = false;
    }
}

async function deleteGrupos(id: any) {
    await serviceUsuarioGrupo.deleteByUserID(id);
}
</script>
