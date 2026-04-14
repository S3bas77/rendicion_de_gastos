<template>
    <!-- fila -->
    <li class="grid grid-cols-4 items-center gap-2 px-2 py-3 border-t border-(--color-surface-300)">
        <!-- Estado -->
        <div class="col-span-4 md:col-span-2">
            <p class="text-surface-800 font-medium">{{ estado }}</p>
        </div>

        <!-- Monto Bs -->
        <div class="col-span-2 md:col-span-1 text-right pr-2">
            <p class="text-surface-900 font-extrabold">{{ fmtMonto }}</p>
            <small v-if="count !== null" class="text-surface-500">{{ count }}</small>
        </div>

        <!-- KPI Cumplimiento -->
        <div class="col-span-2 md:col-span-1">
            <div class="flex flex-col items-end">
                <span
                    class="inline-flex items-center justify-center min-w-[92px] px-2 py-1 rounded-md text-xs font-bold text-white"
                    :class="pillClass" >
                    {{ fmtKpi }}
                </span>
                <small v-if="kpiCount !== null" class="text-surface-500">{{ kpiCount }}</small>
            </div>
        </div>

    </li>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
    estado: { type: String, required: true },
    monto: { type: [Number, String], required: true },
    kpi: { type: Number, required: true }, // 0–100
    count: { type: Number, default: null }, // opcional (contador debajo del monto)
    kpiCount: { type: Number, default: null } // opcional (contador debajo del KPI)
});

const fmtMonto = computed(() => new Intl.NumberFormat('es-BO', { minimumFractionDigits: 0 }).format(Number(props.monto)));

const fmtKpi = computed(() => new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2 }).format(Number(props.kpi)) + '%');

const pillClass = computed(() => {
    const v = Number(props.kpi);

    // Si es 0 → gris
    if (v === 0) return 'bg-gray-400 text-white';

    // Semáforo normal
    if (v >= 85) return 'bg-emerald-500';
    if (v >= 60) return 'bg-yellow-500 text-surface-900';
    return 'bg-red-500';
});

</script>
