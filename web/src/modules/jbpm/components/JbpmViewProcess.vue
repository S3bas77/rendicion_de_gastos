<template>
  <div class="mt-8">
    <h3 class="text-md font-semibold mb-2">Diagrama del Proceso</h3>
    <div class="border rounded p-4 bg-white shadow overflow-auto max-h-[500px]">
      <!-- <div v-html="`data:image/svg+xml;base64,${svgContent}`"></div> -->
      <img :src="`data:image/svg+xml;base64,${svgContent}`" />
      <!-- <img :src="svgContent" /> -->
    </div>
  </div>
</template>

<script setup>
defineProps({
  svgContent: {
    type: String,
    required: true,
  },
})
</script>
