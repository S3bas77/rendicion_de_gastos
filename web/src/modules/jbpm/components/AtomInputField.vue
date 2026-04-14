<template>
  <div class="mb-2">
    <label v-if="label" :for="id" class="block text-sm font-medium mb-1">{{ label }}</label>
    <InputText
      :id="id"
      :type="type"
      v-model="modelValueProxy"
      class="w-full border p-2 rounded"
      :placeholder="placeholder"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  id: String,
  label: String,
  type: {
    type: String,
    default: 'text'
  },
  placeholder: String,
  modelValue: [String, Number, Boolean]
})

const emit = defineEmits(['update:modelValue'])

const modelValueProxy = computed({
  get: () => props.modelValue,
  set: val => emit('update:modelValue', val)
})
</script>
