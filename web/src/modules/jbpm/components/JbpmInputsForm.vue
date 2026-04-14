<script setup>
import { onMounted, ref } from 'vue'
import { resolveField } from '../services/useInputComponent'

onMounted(() => {
 // processForm()
})
const props = defineProps({
  variables: {
    type: Object,
    required: true,
  },
  formulario:{
    type: Object,
    required: true,
  }
})
/* const processForm = () => {
  for (const campo in props.variables) {
    console.log(campo)

    formulario.value[campo] = props.variables[campo] === 'Boolean' ? false : ''
  }
} */
</script>
<template>
  <div class="mb-4 border-b border-gray-200">
    <div v-if="Object.keys(variables).length">
      <h3 class="text-lg font-bold mb-2">Datos de entrada:</h3>
      <div v-for="(tipo, nombre) in variables" :key="nombre" class="mb-4">
        <label class="block font-semibold mb-1">{{ nombre }}</label>
        <component
          :is="resolveField(tipo).component"
          v-bind="resolveField(tipo).props"
          v-model="formulario[nombre]"
        />
      </div>
    </div>
  </div>
</template>
