<template>
  <Breadcrumb
    class="p-1 !bg-transparent"
    :home="{ icon: 'pi pi-home', route: '/' }"
    :model="[{ label: 'Administración' }, { label: 'Ctas Bancarias' }, { label: 'Listado' }]"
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
              @click="openDialogDelete(false)"
            />
          </div>
        </template>
      </Toolbar>
    </div>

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
      :globalFilterFields="[
        'account_number',
        'bank_name',
        'account_type',
        'status',
        'associated_account_code'
      ]"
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

      <Column field="account_number" header="N° Cuenta" sortable class="min-w-30" />
      <Column field="bank_name" header="Banco" sortable class="min-w-35" />
      <Column field="account_type" header="Tipo" sortable class="min-w-20" />
      <Column field="associated_account_code" header="Código Asociado" sortable class="min-w-30">
        <template #body="{ data }">{{ data.associated_account_code || '—' }}</template>
      </Column>
      <Column field="is_default" header="Por defecto" class="min-w-20">
        <template #body="{ data }">
          <Tag :value="data.is_default ? 'Sí' : 'No'" :severity="data.is_default ? 'success' : 'secondary'" />
        </template>
      </Column>
      <Column field="status" header="Estado" :showFilterMenu="false" class="min-w-16">
        <template #body="{ data }">
          <Tag :value="data.status === 'A' ? 'Activo' : 'Inactivo'" :severity="utils.getSeverityColorEstado(data.status)" />
        </template>
      </Column>
      <Column field="date_created" header="Creado" dataType="date" class="min-w-30">
        <template #body="{ data }">
          {{ utils.formatDateMinutes(new Date(data.date_created)) }}
        </template>
      </Column>
      <Column field="date_updated" header="Modif." dataType="date" class="min-w-30">
        <template #body="{ data }">
          {{ utils.formatDateMinutes(new Date(data.date_updated)) }}
        </template>
      </Column>
    </DataTable>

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

<script setup>
import { ref, onMounted } from 'vue';
import { FilterMatchMode } from '@primevue/core';
import { useToast } from 'primevue/usetoast';
import { useRouter } from 'vue-router';
import utils from '@/utils/utils';
import Breadcrumb from 'primevue/breadcrumb';
import { Column } from 'primevue';
import Tag from 'primevue/tag';

import bankAccountService from '@/modules/sap/services/BankAccountService';

const listado = ref([]);
const loading = ref(true);
const selecteds = ref([]);
const filters = ref({});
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
    listado.value = await bankAccountService.getAll('A');
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar cuentas bancarias', life: 3000 });
  } finally {
    loading.value = false;
  }
});

const clearFilter = () => initFilters();
const openNew = () => router.push({ name: 'configuracion-maestros-cuentas-bancarias-form' });
const editar = (item) => router.push({ name: 'configuracion-maestros-cuentas-bancarias-form', params: { id: item.id } });

function openDialogDelete(soft) {
  isSoftDelete.value = soft;
  showDialogDelete.value = true;
}

async function confirmDelete(soft) {
  showDialogDelete.value = false;
  loading.value = true;

  try {
    if (soft) {
      await Promise.all(
        selecteds.value.map((m) =>
          bankAccountService.update(m.id, {
            ...m,
            status: 'I',
            user_updated: 'system',
            date_updated: new Date().toISOString()
          })
        )
      );
      toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Registros dados de baja.', life: 3000 });
    } else {
      await Promise.all(selecteds.value.map((m) => bankAccountService.deleteFinal(m.id)));
      toast.add({ severity: 'success', summary: 'Operación exitosa', detail: 'Registros eliminados.', life: 3000 });
    }
    listado.value = await bankAccountService.getAll();
    selecteds.value = [];
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo completar la operación.', life: 3000 });
  } finally {
    loading.value = false;
  }
}
</script>
