<template>
  <div class="flex items-center gap-2">
    <label v-if="label" :for="id" class="text-sm font-semibold text-xl">{{ label || 'ToggleSwitch' }}</label>
    <button
      :id="id"
      @click="toggle"
      :class="[
        'w-12 h-6 rounded-full relative transition-all',
        modelValue ? 'bg-blue-500' : 'bg-gray-300'
      ]"
    >
      <span
        :class="[
          'absolute w-5 h-5 rounded-full bg-white top-0.5 left-0.5 transition-transform',
          modelValue ? 'translate-x-6' : 'translate-x-0'
        ]"
      ></span>
    </button>
  </div>
</template>

<script setup>
import { defineProps, defineEmits } from 'vue'

const props = defineProps({
  id: String,
  label: String,
  modelValue: Boolean
})

const emit = defineEmits(['update:modelValue'])

const toggle = () => emit('update:modelValue', !props.modelValue)
</script>
