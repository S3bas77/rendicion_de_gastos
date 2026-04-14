<!-- src/views/KpiPanel.vue -->
<template>
    <div class="rounded-2xl bg-surface-50 border border-(--color-surface-300) p-4 md:p-6">
        <!-- Header -->
        <div class="flex items-center justify-between mb-4">
            <p class="text-lg font-bold text-primary-500">{{ title }}</p>
            <span class="text-xs uppercase tracking-wide text-surface-500 font-semibold">KPI</span>
        </div>

        <!-- Rows -->
        <ul class="list-none p-0 m-0 grid grid-cols-1 gap-3">
            <li
                v-for="(item, idx) in items"
                :key="idx"
                class="grid grid-cols-4 gap-2 px-2 py-3 rounded-xl hover:bg-surface-100 transition-colors"
            >
                <!-- Left: title + description -->
                <div class="col-span-4 md:col-span-3">
                    <p class="font-semibold text-surface-800 leading-tight">{{ item.title }}</p>
                    <p class="text-sm text-surface-500 mt-0.5">{{ item.description }}</p>
                </div>

                <!-- Right: value/percentage + ratio -->
                <div class="col-span-4 md:col-span-1 flex md:block justify-between items-end md:items-center">
                    <!-- number/percent -->
                    <div class="text-right md:text-right">
                        <span
                            v-if="item.percentage !== undefined && item.percentage !== null"
                            class="text-lg font-extrabold"
                            :class="getPercentageColor(item.percentage)"
                        >
                            {{ item.percentage }} %
                        </span>
                        <span v-else class="text-lg font-extrabold text-surface-900">
                            {{ item.value }}
                        </span>
                    </div>
                    <!-- ratio -->
                    <div class="text-right md:text-right">
                        <span class="text-xs text-surface-500 block mt-1">{{ item.ratio }}</span>
                    </div>
                </div>
            </li>
        </ul>
    </div>
</template>

<script setup>
defineProps({
    title: { type: String, required: true },
    items: { type: Array, required: true } // [{ title, description, value?, percentage?, ratio? }]
});

/**
 * Devuelve una clase de color dinámica en base al valor numérico del porcentaje.
 * - >= 85 → verde
 * - >= 60 → amarillo
 * -  < 60 → rojo
 * - = 0   → gris
 */
const getPercentageColor = (val) => {
    const v = Number(val);
    if (v === 0) return 'text-gray-400';
    if (v >= 85) return 'text-emerald-600';
    if (v >= 60) return 'text-yellow-500';
    return 'text-red-600';
};
</script>
