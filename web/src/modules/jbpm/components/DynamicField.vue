<template>
  <div class="field">
    <label :id="id" class="font-semibold block mb-1">{{ label }}</label>

    <InputText
      v-if="varType === 'String'"
      :id="id"
      :modelValue="modelValue"
      @update:modelValue="$emit('update:modelValue', $event)"
      :disabled="disabled"
    />

    <InputNumber
      v-else-if="varType === 'Integer'"
      :id="id"
      :modelValue="modelValue"
      @update:modelValue="$emit('update:modelValue', $event)"
      :min="0"
      showButtons
      :disabled="disabled"
    />

    <Calendar
      v-else-if="varType === 'date'"
      :id="id"
      :modelValue="modelValue"
      @update:modelValue="$emit('update:modelValue', $event)"
      dateFormat="dd/mm/yy"
      showIcon
      placeholder="Seleccione fecha"
      :disabled="disabled"
    />

    <ToggleSwitch
      v-else-if="varType === 'Boolean'"
      :id="id"
      :modelValue="modelValue"
      @update:modelValue="$emit('update:modelValue', $event)"
      :binary="true"
      :disabled="disabled"
    />
    <JbpmFile
      v-else-if="
        varType === 'org.jbpm.document.Document' ||
        varType === 'org.jbpm.document.DocumentCollection'
      "
      :id="id"
      :modelValue="modelValue"
      @update:modelValue="$emit('update:modelValue', $event)"
      :binary="true"
      :mode="resolvedFileUploadMode"
    />

    <Textarea v-else-if="varType === 'textarea'" id="address" rows="4" />

    <p v-else class="text-red-500 text-sm">Tipo no soportado: {{ varType }}</p>
  </div>
</template>

<script setup>
import JbpmFile from './JbpmFile.vue'
import { computed } from 'vue'

const props = defineProps({
  id: String,
  modelValue: [String, Number, Boolean, Date],
  label: String,
  varType: String,
  disabled: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:modelValue'])

const resolvedFileUploadMode = computed(() => {
  if (props.varType === 'org.jbpm.document.Document') return 'basic'
  if (props.varType === 'org.jbpm.document.DocumentCollection') return 'advanced'
  return 'advanced'
})
</script>
