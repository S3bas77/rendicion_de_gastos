<template>
    <div
        class="grid grid-cols-1 sm:grid-cols-1 bg-surface-50 rounded-2xl overflow-hidden py-4 px-6 cursor-pointer hover:shadow-lg transition-shadow shadow"
    >
        <!--<div class="flex items-center justify-end mb-4 sm:mb-0">
            <Avatar :icon="icon" size="large" shape="circle" class="!bg-surface-50" />
        </div>-->
        <div class="flex flex-col items-start space-y-1">
            <span class="text-md text-start font-bold text-surface-500">{{ title }}</span>
            <div class="flex items-baseline">
                <span :class="['text-2xl font-black', amountColor]">{{ utils.formatNumber(monto) }}</span>
                <span :class="['text-md', amountColor]">,00 Bs</span>
            </div>
            <p class="text-surface-400 text-xs">{{ subtitulo1 }}</p>
            <p class="text-surface-400 text-xs">{{ subtitulo2 }}</p>
        </div>
    </div>
</template>

<script setup>
import { computed } from 'vue';
import Avatar from 'primevue/avatar';

import utils from '@/utils/utils';
import Indicador from '../components/indicadorSolicitudGastos.vue';
const props = defineProps({
    title: { type: String, required: true },
    monto: { type: [Number, String], required: true },
    subtitulo1: { type: String, default: '' },
    subtitulo2: { type: String, default: '' },
    colorBase: { type: String, default: 'surface-700' },
    icon: { type: String, default: 'pi pi-info-circle' }
});

const amountColor = computed(() => `text-${props.colorBase}`);
</script>
