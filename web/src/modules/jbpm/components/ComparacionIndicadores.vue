<template>
    <!--
    <div class="col-span-4 font-semibold ml-4">Mora Días</div>
    <div :class="diasExcede ? 'bg-red-600 text-white' : 'bg-green-500 text-white'" class="col-span-8 px-2 py-1 rounded font-bold">
        {{ dias }} > {{ diasLimite }}
    </div>
    <div class="col-span-4 font-semibold ml-4">Límite de Gastos</div>
    <div class="col-span-8 px-2 py-1 rounded font-bold text-white" :class="limiteExcedido ? 'bg-red-600' : 'bg-green-500'">
        Bs {{ gastoActual.toLocaleString() }} > Bs {{ limiteGasto.toLocaleString() }}
    </div>-->
</template>

<script setup>
import { computed } from 'vue';
const props = defineProps({
    dias: Number,
    diasLimite: Number,
    monto: Number,
    gastoActual: Number,
    limiteGasto: Number
});

const diasExcede = computed(() => props.dias > props.diasLimite);
const limiteExcedido = computed(() => props.gastoActual > props.limiteGasto);
</script>
