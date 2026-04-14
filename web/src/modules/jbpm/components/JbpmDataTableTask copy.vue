<template>
  <DataTable
    :value="tasks"
    paginator
  :rows="5"
  :rowsPerPageOptions="[5, 10, 20]"
  >
    <!-- <Column selectionMode="multiple" style="width: 3rem" /> -->
    <Column field="task-proc-inst-id" header="Id Proceso" sortable style="min-width: 3rem">
      <template #body="{ data }">
        <router-link
          :to="{
            name: 'JbpmProcessDetails',
            state: {
              containerId: data['task-container-id'],
              processInstanceId: data['task-proc-inst-id'],
            },
          }"
          class="text-blue-600 hover:underline"
        >
          {{ data['task-proc-inst-id'] }}
        </router-link>
      </template>
    </Column>
    <Column
      field="task-id"
      header="Id Tarea"
      showFilterMenu="false"
      sortable
      style="min-width: 8rem"
    >
      <template #filter="{ filterModel, filterCallback }">
        <InputText
          v-model="filterModel.value"
          placeholder="Buscar por ID"
          @keyup.enter="filterCallback()"
        />
      </template>
      <template #body="{ data }">
        <router-link
          :to="{
            name: 'JbpmTask',
            state: {
              taskId: data['task-id'],
              taskStatus: data['task-status'],
              taskConstainerId: data['task-container-id'],
              taskName: data['task-name'],
              processDefInstanceId: data['task-proc-def-id'],
              processInstanceId: data['task-proc-inst-id'],
            },
          }"
          class="text-blue-600 hover:underline"
        >
          {{ data['task-id'] }}
        </router-link>
      </template>
    </Column>

    <Column field="task-name" header="Nombre" sortable style="min-width: 8rem">
      <!--  <template #filter="{ filterModel }">
        <InputText v-model="filterModel.value" placeholder="Buscar por nombre" />
      </template> -->
    </Column>

    <Column field="task-status" header="Estado" sortable style="min-width: auto">
      <!--  <template #filter="{ filterModel }">
        <MultiSelect
          v-model="filterModel.value"
          :options="filterTaskStatus"
          placeholder="Selecciona estado"
          class="p-column-filter"
          display="chip"
          @change="onSelec"
        />
      </template> -->
      <template #body="{ data }">
        <span class="px-2 py-1 rounded bg-blue-100 text-blue-800 text-xs font-medium">
          {{ data['task-status'] }}
        </span>
      </template>
    </Column>
    <Column field="task-actual-owner" header="Asignado a" sortable style="width: auto">
      <!--  <template #filter="{ filterModel }">
        <InputText v-model="filterModel.value" placeholder="Buscar por nombre" />
      </template> -->
    </Column>
    <!--  <Column :exportable="false" style="min-width: 4rem">
      <template #body="{ data }">
        <Button icon="pi pi-arrow-right" rounded outlined class="mr-2" @click="formTask(data)" />
      </template>
    </Column> -->
  </DataTable>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { FilterMatchMode, FilterOperator } from '@primevue/core/api'
import { filterTaskStatus, TaskStatus } from '../services/JbpmEnum'

const router = useRouter()
const selectedParameters = ref([])
const loading = ref(false)
defineProps({
  tasks: {
    type: Array,
    required: true,
  },
})

const filters = ref({
  'task-id': { value: null, matchMode: FilterMatchMode.EQUALS },
  'task-name': {
    operator: FilterOperator.AND,
    constraints: [{ value: null, matchMode: FilterMatchMode.STARTS_WITH }],
  },
  'task-status': {
    operator: FilterOperator.AND,
    constraints: [{ value: null, matchMode: FilterMatchMode.EQUALS }],
  },
})
</script>
