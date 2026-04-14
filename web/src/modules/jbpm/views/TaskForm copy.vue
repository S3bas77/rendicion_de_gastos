<script setup>
import { ref, onMounted } from 'vue'

import { useToast } from 'primevue/usetoast'


import TaskInstances from '../services/TaskInstances'
import JbpmProcessAndTaskDefinitions from '../services/JbpmProcessAndTaskDefinitions'
import JbpmComments from '../components/JbpmComments.vue'
import DynamicField from '../components/DynamicField.vue'

const toast = useToast()

const containerId = window.history.state?.taskConstainerId
const taskId = window.history.state?.taskId
const taskName = window.history.state?.taskName
const processDefInstanceId = window.history.state?.processDefInstanceId
const processInstanceId = window.history.state?.processInstanceId
const taskStatus = ref('')
const taskProcessInstanceId = ref('')
const fieldsTaskOutput = ref([])
const formulario = ref({})
const uploadFile = ref(false)

onMounted(async () => {
  statusTask()
  outputsTask()
  variablesProcess()
})


const claim = async () => {
  try {
    //await jbpmService.claimTask(containerId, taskId)
    await TaskInstances.updateTask(containerId, taskId, 'claimed')
    await statusTask()
  } catch (error) {
    console.error('Error al reclamar la tarea', error)
  }
}
const released = async () => {
  try {
    // await jbpmService.releasedTask(containerId, taskId)
    await TaskInstances.updateTask(containerId, taskId, 'released')

    await statusTask()
  } catch (error) {
    console.error('Error al liberar la tarea', error)
  }
}
const start = async () => {
  try {
    // await jbpmService.startedTask(containerId, taskId)
    await TaskInstances.updateTask(containerId, taskId, 'started')
    await statusTask()
    await outputsTask()
  } catch (error) {
    console.error('Error al iniciar la tarea', error)
    toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Error al iniciar la tarea',
      life: 3000,
    })
  }
}
const complete = async () => {
  try {
    if (uploadFile.value) {
      console.log('file', formulario)
    }
    const variables = { ...formulario.value }
    // await jbpmService.completedTask(containerId, taskId, variables)
    await TaskInstances.updateTask(containerId, taskId, 'completed', variables)
    await statusTask()
    //await image()
  } catch (error) {
    console.error('Error al consultar el estado de la tarea', error)
  }
}
let detailSolicitud = ref({})
const variablesProcess = async () => {
  try {
    /*  detailSolicitud.value = await ProcessInstances.getProcessInstancesVariables(
      containerId,
      processInstanceId,
    ) */
    detailSolicitud.value = await JbpmProcessAndTaskDefinitions.getFieldTask(
      containerId,
      processInstanceId,
      processDefInstanceId,
    )
    console.log('globar bars', detailSolicitud)

    // varProcess.value = response
    /* for (const key in varProcess.value) {
      if (key.startsWith('x')) {
        const value = varProcess.value[key]

        if (key.includes('vacaciones') && value === true) {
          radioValue.value = true
          detailSolicitud.value.vacaciones = true
        } else {
          if (key.includes('salud') && value === true) {
            radioValue.value = true
            detailSolicitud.value.salud = true
          }
        }
        if (key.includes('motivo')) {
          detailSolicitud.value.motivo = varProcess.value[key]
        }
        if (key.includes('Inicio')) {
          detailSolicitud.value.fInicio = varProcess.value[key]
        }
        if (key.includes('Fin')) {
          detailSolicitud.value.fFin = varProcess.value[key]
        }
      }
    } */

    /* const limpiado = Object.fromEntries(
      Object.entries(variablesOut.value).filter(([_, tipo]) => tipo !== 'Object'),
    )

    variablesOut.value = limpiado
    for (const campo in variablesOut.value) {
      console.log(variablesOut.value[campo])

      formulario.value[campo] = variablesOut.value[campo] === 'Boolean' ? false : ''
    } */
  } catch (error) {
    console.error('Error al cargar formulario', error)
    toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Error al cargar formulario',
      life: 3000,
    })
  }
}
const outputsTask = async () => {
  try {
    //const response = await jbpmService.getOutPutTask(containerId, processDefInstanceId, taskName)
    const responseOutputTask = await JbpmProcessAndTaskDefinitions.getOutputTask(
      taskName,
      processDefInstanceId,
    )

    responseOutputTask.data.sort((a, b) => a.VarOrder - b.VarOrder)
    fieldsTaskOutput.value = responseOutputTask.data
    for (const campo of fieldsTaskOutput.value) {
      if (
        campo.VarType === 'org.jbpm.document.Document' ||
        campo.VarType === 'org.jbpm.document.DocumentCollection'
      ) {
        uploadFile.value = true
      }
    }
  } catch (error) {
    console.error('Error al cargar formulario', error)
    toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Error al cargar formulario',
      life: 3000,
    })
  }
}
/* const inputsTask = async () => {
  try {
    const response = await jbpmService.getInputTask(containerId, processDefInstanceId, taskName)
    variablesIn.value = response['taskInputs']
    const limpiado = Object.fromEntries(
      Object.entries(variablesIn.value).filter(([_, tipo]) => tipo !== 'Object'),
    )
    variablesIn.value = limpiado
  } catch (error) {
    console.error('Error al cargar formulario', error)
    toast.add({
      severity: 'error',
      summary: 'Error',
      detail: 'Error al cargar formulario',
      life: 3000,
    })
  }
} */
const statusTask = async () => {
  try {
    //const response = await jbpmService.infoTask(containerId, taskId)
    const response = await TaskInstances.getTaskInstance(containerId, taskId)
    taskStatus.value = response['task-status']
    taskProcessInstanceId.value = response['task-process-instance-id']

    // await image()
  } catch (error) {
    console.error('Error al consultar el estado de la tarea', error)
  }
}
const delegateTo = ref('')

// Delegar tarea vía API
const delegarTarea = async () => {
  if (!delegateTo.value) {
    alert('Por favor ingresa un usuario')
    return
  }

 /*  try {
    jbpmService.delegateAnotherUser(containerId, taskId, delegateTo.value)
    alert(`Tarea delegada a ${delegateTo.value}`)
    delegateTo.value = ''
  } catch (err) {
    console.error('Error al delegar tarea:', err.response?.data || err.message)
    alert('Error al delegar tarea')
  } */
}
//TABS
const tab = ref('work')
const activeTabClass = 'py-2 px-4 font-bold text-blue-600 border-b-2 border-blue-600'
const defaultTabClass = 'py-2 px-4 text-gray-600 hover:text-blue-500'
</script>

<template>
  <Fluid>
    <div class="card">
      <h2 class="text-xl font-semibold">{{ taskId }}-{{ taskName }}</h2>
      <div v-if="Object.keys(detailSolicitud).length">
       <!--  <div class="flex mt-8"> -->
          <!-- <div class="card flex flex-col gap-4 w-full"> -->
            <h3 class="text-lg font-bold mb-2">Datos de solicitud:</h3>
            <div v-for="(campo, index) in detailSolicitud" :key="index">
              <DynamicField
                :id="campo.VarName"
                v-model="campo.VarValue"
                :label="campo.VarName"
                :varType="campo.VarType"
                :disabled="true"
              />
            </div>
        <!--   </div> -->
  <!--       </div> -->
      </div>
      <div class="mb-4 border-b border-gray-200">
        <nav class="flex space-x-4">
          <button :class="tab === 'work' ? activeTabClass : defaultTabClass" @click="tab = 'work'">
            Ejecutar
          </button>
          <button
            :class="tab === 'assignments' ? activeTabClass : defaultTabClass"
            @click="tab = 'assignments'"
          >
            Delegar
          </button>
        </nav>
      </div>
      <div v-if="tab === 'work'">
        <div class="mb-4 border-b border-gray-200" v-if="taskStatus === 'InProgress'">
          <div v-for="(campo, index) in fieldsTaskOutput" :key="index">
            <DynamicField
              v-model="formulario[campo.VarName]"
              :label="campo.LabelName"
              :varType="campo.VarType"
            />
          </div>
        </div>

        <!-- Botón Reclamar -->
        <div class="space-x-2">
          <button
            v-if="taskStatus === 'Ready'"
            class="bg-blue-600 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded"
            @click="claim"
          >
            Reclamar
          </button>
          <button
            v-if="taskStatus === 'InProgress'"
            class="bg-green-600 text-white px-4 py-2 rounded"
            @click="start"
          >
            Guardar
          </button>
          <button
            v-if="taskStatus === 'Reserved' || taskStatus === 'InProgress'"
            class="bg-yellow-500 text-white px-4 py-2 rounded"
            @click="released"
          >
            Liberar
          </button>
          <button
            v-if="taskStatus === 'InProgress'"
            class="bg-gray-500 text-white px-4 py-2 rounded"
            @click="complete"
          >
            Completar
          </button>

          <button
            v-if="taskStatus === 'Reserved'"
            class="bg-green-600 text-white px-4 py-2 rounded"
            @click="start"
          >
            Inicio
          </button>
        </div>
        <!--<JbpmViewProcess :svg-content="svgContent" />-->
      </div>
      <div v-else>
        <div class="p-4">
          <h2 class="text-xl font-semibold mb-4">Asignaciones</h2>

          <div class="mb-4">
            <p class="font-semibold mb-1">Propietarios potenciales</p>
            <ul class="list-disc ml-6 text-gray-700">
              <li v-for="owner in potentialOwners" :key="owner">{{ owner }}</li>
            </ul>
          </div>

          <div class="flex items-center space-x-2">
            <label class="font-semibold">Usuario</label>
            <input
              v-model="delegateTo"
              type="text"
              class="border border-gray-300 px-2 py-1 rounded"
              placeholder="Ingrese usuario"
            />
            <button
              @click="delegarTarea"
              class="bg-blue-600 hover:bg-blue-700 text-white font-bold py-1 px-4 rounded"
            >
              Delegar
            </button>
          </div>
        </div>
      </div>
    </div>
  </Fluid>
  <JbpmComments :container-id="containerId" :task-instance-id="taskId" />
</template>
<style scoped lang="scss">
</style>
