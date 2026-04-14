<template>
  <div class="mb-2">
    <label v-if="label" :for="id" class="block text-sm font-medium mb-1">{{ label }}</label>
    <DatePicker :showIcon="true"
      :id="id"
      dateFormat="dd/mm/yy"
      v-model="modelValueProxy"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  id: String,
  label: String,
  modelValue: String
})

const emit = defineEmits(['update:modelValue'])

const modelValueProxy = computed({
  get: () => props.modelValue,
  set: val => emit('update:modelValue', val)
})
</script>
