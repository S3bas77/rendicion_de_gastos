<template>
  <div class="grid grid-cols-12 gap-2 items-end bg-white p-4 rounded shadow-sm">
    <!-- Campo de búsqueda general -->


    <div class="col-span-6 md:col-span-2">
      <Dropdown v-model="filters.empresa" :options="empresas" optionLabel="label" optionValue="value" placeholder="Empresa" class="w-full" />
    </div>

    <div class="col-span-6 md:col-span-2">
      <Dropdown v-model="filters.departamento" :options="departamentos" optionLabel="label" optionValue="value" placeholder="Departamento" class="w-full" />
    </div>

    <div class="col-span-6 md:col-span-2">
      <Dropdown v-model="filters.agente" :options="agentes" optionLabel="label" optionValue="value" placeholder="Agente" class="w-full" />
    </div>

    <div class="col-span-6 md:col-span-2">
      <Dropdown v-model="filters.prioridad" :options="prioridades" optionLabel="label" optionValue="value" placeholder="Prioridad" class="w-full" />
    </div>

    <div class="col-span-6 md:col-span-2">
      <Dropdown v-model="filters.solicitante" :options="solicitantes" optionLabel="label" optionValue="value" placeholder="Solicitante" class="w-full" />
    </div>

    <div class="col-span-6 md:col-span-2">
      <Dropdown v-model="filters.estadoProceso" :options="estadosProceso" optionLabel="label" optionValue="value" placeholder="Estado Proceso" class="w-full" />
    </div>

    <!-- Botón de limpiar -->
    <div class="col-span-12 md:col-span-2 flex justify-end">
      <Button label="Limpiar" icon="pi pi-times" severity="secondary" @click="limpiarFiltros" />
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import InputText from 'primevue/inputtext'
import Dropdown from 'primevue/dropdown'
import Button from 'primevue/button'

const filters = ref({
  busqueda: '',
  empresa: null,
  departamento: null,
  agente: null,
  prioridad: null,
  solicitante: null,
  estadoProceso: null
})

// Datos de ejemplo, reemplaza con tus datos reales
const empresas = ref([
  { label: 'Empresa A', value: 'a' },
  { label: 'Empresa B', value: 'b' }
])
const departamentos = ref([
  { label: 'TI', value: 'ti' },
  { label: 'RRHH', value: 'rrhh' }
])
const agentes = ref([
  { label: 'Juan Pérez', value: 1 },
  { label: 'María Gómez', value: 2 }
])
const prioridades = ref([
  { label: 'Alta', value: 'alta' },
  { label: 'Media', value: 'media' },
  { label: 'Baja', value: 'baja' }
])
const solicitantes = ref([
  { label: 'Luis', value: 1 },
  { label: 'Ana', value: 2 }
])
const estadosProceso = ref([
  { label: 'En elaboración', value: 1 },
  { label: 'Aprobado', value: 2 },
  { label: 'Cerrado', value: 3 }
])

const limpiarFiltros = () => {
  filters.value = {
    busqueda: '',
    empresa: null,
    departamento: null,
    agente: null,
    prioridad: null,
    solicitante: null,
    estadoProceso: null
  }
}
</script>
