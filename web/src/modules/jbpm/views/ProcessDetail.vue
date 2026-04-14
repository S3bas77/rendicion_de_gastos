<template>
  <div class="p-4">
    <!-- Tabs -->
    <div class="flex space-x-4 border-b mb-4">
      <button
        v-for="tab in tabs"
        :key="tab"
        @click="tabSeleccionado = tab"
        :class="[
          'pb-2',
          tabSeleccionado === tab
            ? 'border-b-2 border-blue-600 text-blue-600 font-semibold'
            : 'text-gray-500',
        ]"
      >
        {{ tab }}
      </button>
    </div>

    <!-- Contenido dinámico -->
    <div v-if="tabSeleccionado === 'Datos de la instancia'">
      <p>ID del Proceso: {{ infoDetail['process-id'] }}</p>
      <p>Estado: {{ ProcessStatusMap.get(infoDetail['process-instance-state']) }}</p>
      <p>Usuario: {{ user }}</p>
      <!-- más campos... -->
    </div>

    <div v-else-if="tabSeleccionado === 'Variables de proceso'">
      <ul>
        <li v-for="(valor, nombre) in variables" :key="nombre">{{ nombre }}: {{ valor }}</li>
      </ul>
    </div>

    <div v-else-if="tabSeleccionado === 'Documentos'">
      <p>No hay documentos disponibles</p>
    </div>

    <div v-else-if="tabSeleccionado === 'Registros'">
      <ul>
        <li v-for="(log, i) in registros" :key="i">{{ log }}</li>
      </ul>
    </div>

    <div v-else-if="tabSeleccionado === 'Diagrama'">
      <JbpmViewProcess :svg-content="svgContent" />
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import JbpmViewProcess from '../components/JbpmViewProcess.vue'

import ProcessImages from '../services/ProcessImages'
import { ProcessStatus, ProcessStatusMap } from '../services/JbpmEnum'
import ProcessInstances from '../services/ProcessInstances'
const tabs = ['Datos de la instancia', 'Diagrama'] /* const tabs = [
  'Datos de la instancia',
  'Variables de proceso',
  'Documentos',
  'Registros',
  'Diagrama',
] */
const tabSeleccionado = ref(tabs[0])
const containerId = window.history.state?.containerId
const processInstanceId = window.history.state?.processInstanceId

const infoDetail = ref({})
const user = ref('')
const status = ref('')
const datos = ref({
  id: infoDetail['process-id'],
  estado: 'Activo',
})

const variables = ref({
  documentoId: 'nnnnn',
  initiator: 'wbadmin',
})

const registros = ref([
  "Tarea 'Firmar Documento' se ingresó",
  "Tarea 'Buscar documentos' se completó",
  'StartNode completado',
])

const svgContent = ref('')
onMounted(async () => {
  inforDetailProcess()
  image()
})
const image = async () => {
  try {
    //svgContent.value = await jbpmService.processInstanceImage(
    svgContent.value = await ProcessImages.getProcessImages(containerId, processInstanceId)
  } catch (error) {
    console.error('Error al consultar el estado de la tarea', error)
  }
}
const inforDetailProcess = async () => {
  try {
   // infoDetail.value = await jbpmService.getInfoProcess(containerId, processInstanceId)
    infoDetail.value = await ProcessInstances.getProcessInstance(containerId, processInstanceId)
    user.value = infoDetail.value['active-user-tasks']['task-summary'][0]['task-actual-owner']
  } catch (error) {
    console.error('Error al consultar el estado de la tarea', error)
  }
}

</script>
