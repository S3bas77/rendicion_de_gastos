<template>
    <div class="bg-surface-50 rounded-2xl border border-(--color-surface-300) p-5 cursor-pointer hover:shadow-xl transition">
        <div class="flex items-center justify-between mb-4">
            <span class="text-md font-bold text-surface-500">{{ title }}</span>
            <span class="text-2xs text-surface-300 w-30 text-right">{{ label }}</span>
        </div>
        <div class="flex items-end mb-5">
            <span class="text-3xl font-black text-surface-700">{{ value }}</span>
            <span class="text-xl font text-surface-400">.00</span>

            <div v-if="showPorcentaje" class="rounded-br-4xl ml-2">
                <span class="text-lg font-bold text-green-500">{{ percentage }}</span>
                <i class="pi pi-arrow-up-right text-green-500 !text-lg ml-2"></i>
            </div>
        </div>
        <div class="flex items-center justify-between mmb-0">
            <p class="text-xs text-surface-400">{{ description }}</p>
            <span class="text-xs text-surface-300 w-15 text-right">{{ ratio }}</span>
        </div>
    </div>
</template>

<script setup>
defineProps({
    title: String,
    label: String,
    value: [String, Number],
    percentage: String,
    description: String,
    ratio: String,
    showPorcentaje: {
        type: Boolean,
        default: true
    }
});
</script>
