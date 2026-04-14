<script setup>
import { useToast } from 'primevue'
import { onMounted, ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import jbpmProcessAndTaskDefinitions from '../services/JbpmProcessAndTaskDefinitions'
const toast = useToast()
const processVariables = ref([])
const taskVariables = ref([])
const editingRows = ref([])
const router = useRouter()
const containerId = router.options.history.state.containerId
const processId = router.options.history.state.processId
const processName = router.options.history.state.processName

onMounted(async () => {
  syncVariables()
  syncTaskInputOutput()
})
const syncTaskInputOutput = async () => {
  const taskInputsOutput = await jbpmProcessAndTaskDefinitions.processTaskInputOutput(
    containerId,
    processId,
  )
  taskVariables.value = []

  for (const process of taskInputsOutput.data) {
    taskVariables.value.push({
      ID: process.ID,
      TaskName: process.TaskName,
      VarName: process.VarName,
      VarType: process.VarType,
      LabelName: process.LabelName,
      VarOrder: process.VarOrder,
      Active: process.Active,
      editing: false,
    })
  }
}
const syncVariables = async () => {
  const varprocess = await jbpmProcessAndTaskDefinitions.getProcessVariables(containerId, processId)
  processVariables.value = [] // Limpiar el array antes de llenarlo
  for (const process of varprocess.data) {
    processVariables.value.push({
      ID: process.ID,
      VarName: process.VarName,
      VarType: process.VarType,
      LabelName: process.LabelName,
      VarOrder: process.VarOrder,
      Active: process.Active,
      editing: false,
    })
  }
}
function onRowEditSaveTaskInputOutput(event) {
  const { newData, index } = event
  taskVariables.value[index] = { ...newData } // sobrescribe los datos editados
  jbpmProcessAndTaskDefinitions.updateTaskInputOutput(taskVariables.value[index])
}
function onRowEditSave(event) {
  const { newData, index } = event
  processVariables.value[index] = { ...newData } // sobrescribe los datos editados
  jbpmProcessAndTaskDefinitions.updateProcessVariables(processVariables.value[index])
  // Puedes enviar esto al backend aquí si quieres
  // console.log('Datos actualizados:', processVariables.value[index])
}
const duplicatedOrders = computed(() => {
  const counts = {}
  const duplicados = new Set()

  processVariables.value.forEach((v) => {

    if (!v.VarOrder && v.VarOrder !== 0) return
    if(v.VarOrder>0){
      counts[v.VarOrder] = (counts[v.VarOrder] || 0) + 1
    }
  })

  processVariables.value.forEach((v) => {
    if (counts[v.VarOrder] > 1) {
      duplicados.add(v.LabelName)
    }
  })
  return duplicados
})
function rowClass(data) {
/*   toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Error al iniciar la tarea',
      life: 3000,
    }) */
  return duplicatedOrders.value.has(data.LabelName) ? 'fila-duplicada' : ''
}
function calculateCustomerTotal(name) {
    let total = 0;
    if (taskVariables.value) {
        for (let customer of taskVariables.value) {
            if (customer.TaskName === name) {
                total++;
            }
        }
    }

    return total;
}
</script>

<template>
  <div class="card">
    <div class="font-semibold text-xl mb-4">Configuración - {{processName}}</div>
    <Tabs value="0">
      <TabList>
        <Tab value="0">Variables de proceso</Tab>
        <Tab value="1">Variables de tareas</Tab>
      </TabList>
      <TabPanels>
        <TabPanel value="0">
          <DataTable
            v-model:editingRows="editingRows"
            :value="processVariables"
            editMode="row"
            dataKey="VarName"
            :rowClass="rowClass"
            @row-edit-save="onRowEditSave"
          >
<!--             <template #header>
              <div class="flex justify-left">
                <Button
                  type="button"
                  icon="pi pi-sync"
                  label="Sincronizar"
                  outlined
                  @click="syncVariables()"
                />
                <Button
                  type="button"
                  icon="pi pi-upload"
                  label="Actualizar"
                  outlined
                  @click="clearFilter()"
                />
              </div>
            </template> -->
            <!-- Columna: Nombre -->
            <Column field="VarName" header="Variable">
              <!-- <template #editor="{ data, field }">
                <InputText v-model="data[field]" />
              </template> -->
            </Column>

            <!-- Columna: Tipo -->
            <Column field="VarType" header="Tipo">
              <!-- <template #editor="{ data, field }">
                <InputText v-model="data[field]" />
              </template> -->
            </Column>
            <Column field="LabelName" header="Nombre">
              <template #editor="{ data, field }">
                <InputText v-model="data[field]" />
              </template>
            </Column>
            <Column field="VarOrder" header="Orden">
              <template #editor="{ data, field }">
                <!-- <InputText v-model="data[field]" /> -->
                <InputNumber
                  v-model="data[field]"
                  showButtons
                  mode="decimal"
                  :min="0"
                  :max="processVariables.length"
                ></InputNumber>
              </template>
            </Column>
            <Column field="Active" header="Habilitado">
              <template #body="{ data }">
                <Checkbox :binary="true" :modelValue="data.Active" disabled />
              </template>
              <template #editor="{ data, field }">
                <Checkbox v-model="data[field]" :binary="true" />
              </template>
            </Column>

            <!-- Columna: Acciones -->
            <!-- <Column header="Acciones">
        <template #body="{ data }">
           <Button icon="pi pi-pencil" class="p-button-sm p-button-text" @click="startEdit(data)" />
          <Button
            icon="pi pi-check"
            class="p-button-sm p-button-success p-ml-2"
            @click="saveEdit(data)"
          />
          <Button
            icon="pi pi-pencil"
            class="p-button-text p-button-sm"
            v-if="!data.editing"
            @click="startEdit(data)"
          />
          <Button
            icon="pi pi-check"
            class="p-button-success p-button-sm"
            v-else
            @click="saveEdit(data)"
          />
        </template>
      </Column>-->
            <Column rowEditor headerStyle="width: 7rem" />
          </DataTable>
        </TabPanel>
        <TabPanel value="1">
          <DataTable rowGroupMode="subheader" groupRowsBy="TaskName" scrollable
            v-model:editingRows="editingRows"
            :value="taskVariables"
            editMode="row"
            dataKey="VarName"
            :rowClass="rowClass"
            @row-edit-save="onRowEditSaveTaskInputOutput"
          >

            <template #groupheader="slotProps">
                <div class="flex items-center gap-2" >
                    <Chip>{{ slotProps.data.TaskName }}</Chip>
                </div>
            </template>
            <Column field="TaskName" header="Tarea"> </Column>
            <Column field="VarName" header="Variable"> </Column>

            <Column field="VarType" header="Tipo"> </Column>
            <Column field="LabelName" header="Nombre">
              <template #editor="{ data, field }">
                <InputText v-model="data[field]" />
              </template>
            </Column>
            <Column field="VarOrder" header="Orden" >
              <template #editor="{ data, field }">
                <InputNumber
                  v-model="data[field]"
                  showButtons
                  mode="decimal"
                  :min="0"
                  :max="taskVariables.length"
                ></InputNumber>
              </template>
            </Column>
            <Column field="Active" header="Habilitado">
              <template #body="{ data }">
                <Checkbox :binary="true" :modelValue="data.Active" disabled />
              </template>
              <template #editor="{ data, field }">
                <Checkbox v-model="data[field]" :binary="true" />
              </template>
            </Column>
            <Column rowEditor headerStyle="width: 7rem" />
            <template #groupfooter="slotProps">
                <div class="flex justify-end font-bold w-full">Total Variables: {{ calculateCustomerTotal(slotProps.data.TaskName) }}</div>
            </template>
          </DataTable>
        </TabPanel>
      </TabPanels>
    </Tabs>
  </div>
</template>
<style >
.fila-duplicada {
  background-color: #ffe5e5 !important;
  border-left: 4px solid red;

}
.configurada {
  background-color: #51c534 !important;
  border-left: 4px solid rgb(0, 255, 68);

}
</style>
