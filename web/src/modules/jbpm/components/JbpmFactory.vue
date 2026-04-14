<template>
  <component
    :is="componentType"
    v-bind="passProps"
    v-model="modelValueProxy"
  />
</template>

<script setup>
import AtomInputField from './AtomInputField.vue'
import AtomDatePicker from './AtomDatePicker.vue'
import AtomToggleSwitch from './AtomToggleSwitch.vue'
import { computed } from 'vue'

const props = defineProps({
  id: String,
  label: String,
  type: String,
  modelValue: [String, Boolean, Number, Date],
  schemaHint: Object,
})

const emit = defineEmits(['update:modelValue'])

const modelValueProxy = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
})

const passProps = computed(() => ({
  id: props.id,
  label: props.label,
  schemaHint: props.schemaHint,
  type: props.type === 'String' ? 'text' : undefined
}))

const componentType = computed(() => {
  if (props.type === 'String') return AtomInputField
  if (props.type === 'java.util.Date') return AtomDatePicker
  if (props.type === 'Boolean') return AtomToggleSwitch
  return AtomInputField
})
</script>
