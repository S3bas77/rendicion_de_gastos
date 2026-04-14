<template>
    <div class="space-y-4">
        <Accordion multiple :value="['0', '1', '2']">
            <!-- Con Factura -->
            <AccordionPanel value="0">
                <AccordionHeader class="rendicion-acordion-header">
                    <div class="flex items-center w-full">
                        <label class="font-bold">Gastos con Factura</label>
                        <span class="ml-auto mr-4 text-sm text-surface-500" v-if="totalGcf !== null">
                            Total: {{ currencyPrefix }}{{ Number(totalGcf).toFixed(2) }}
                        </span>
                    </div>
                </AccordionHeader>
                <AccordionContent class="rendicion-acordion-content">
                    <TableRendicionDetalle
                        ref="tblCF"
                        :key="keyCF"
                        :rendicion-cabecera-id="props.rendicionCabeceraId"
                        respaldo-tipo-filter="con-factura"
                        :currency-code="props.currencyCode"
                        :history="false"
                        :is-tesoreria="props.isTesoreria"
                        :items="props.gcfList || []"
                        @total-change="(t) => (totalGcf = t)"
                        @refresh-all="refreshAllTables"
                        :expenseType="expenseType"
                    />
                </AccordionContent>
            </AccordionPanel>

            <!-- Sin Factura -->
            <AccordionPanel value="1">
                <AccordionHeader class="rendicion-acordion-header">
                    <div class="flex items-center w-full">
                        <label class="font-bold">Gastos sin Factura</label>
                        <span class="ml-auto mr-4 text-sm text-surface-500" v-if="totalGsf !== null">
                            Total: {{ currencyPrefix }}{{ Number(totalGsf).toFixed(2) }}
                        </span>
                    </div>
                </AccordionHeader>
                <AccordionContent class="rendicion-acordion-content">
                    <TableRendicionDetalle
                        ref="tblSF"
                        :key="keySF"
                        :rendicion-cabecera-id="props.rendicionCabeceraId"
                        respaldo-tipo-filter="sin-factura"
                        :currency-code="props.currencyCode"
                        :history="false"
                        :is-tesoreria="props.isTesoreria"
                        :items="props.gsfList || []"
                        @total-change="(t) => (totalGsf = t)"
                        @refresh-all="refreshAllTables"
                        :expenseType="expenseType"
                    />
                </AccordionContent>
            </AccordionPanel>

            <!-- Depósitos / Transferencias -->
            <AccordionPanel value="2">
                <AccordionHeader class="rendicion-acordion-header">
                    <div class="flex items-center w-full">
                        <label class="font-bold">Depósitos / Transferencias</label>
                        <span class="ml-auto mr-4 text-sm text-surface-500" v-if="totalDep !== null">
                            Total: {{ currencyPrefix }}{{ Number(totalDep).toFixed(2) }}
                        </span>
                    </div>
                </AccordionHeader>
                <AccordionContent class="rendicion-acordion-content">
                    <TableRendicionDetalle
                        ref="tblDP"
                        :key="keyDP"
                        :rendicion-cabecera-id="props.rendicionCabeceraId"
                        respaldo-tipo-filter="deposito-transferencia"
                        :currency-code="props.currencyCode"
                        :history="false"
                        :is-tesoreria="props.isTesoreria"
                        :items="props.depList || []"
                        @total-change="(t) => (totalDep = t)"
                        @refresh-all="refreshAllTables"
                        :expenseType="expenseType"
                    />
                </AccordionContent>
            </AccordionPanel>
        </Accordion>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, nextTick, watch } from 'vue';
import TableRendicionDetalle from './TableRendicionGastoDetalle.vue';
import { useRoute } from 'vue-router';
const route = useRoute();
const expenseType = computed(() => String(route.params.expenseType) || '');
const props = defineProps<{
    isTesoreria: boolean;
    rendicionCabeceraId: number | null;
    currencyCode: string;
    gcfList?: any[]; // con-factura
    gsfList?: any[]; // sin-factura
    depList?: any[]; // deposito-transferencia
}>();

const emit = defineEmits<{
    (
        e: 'totals-change',
        payload: {
            'con-factura': number;
            'sin-factura': number;
            'deposito-transferencia': number;
        }
    ): void;
    (e: 'refresh-orphans'): void;
}>();

/* === Refs para tablas === */
const tblCF = ref<InstanceType<typeof TableRendicionDetalle> | null>(null);
const tblSF = ref<InstanceType<typeof TableRendicionDetalle> | null>(null);
const tblDP = ref<InstanceType<typeof TableRendicionDetalle> | null>(null);

const keyCF = ref(0);
const keySF = ref(0);
const keyDP = ref(0);

/* === Totales === */
const totalGcf = ref<number | null>(0);
const totalGsf = ref<number | null>(0);
const totalDep = ref<number | null>(0);

/* === Refresh all === */
async function refreshAllTables() {
    // recarga suave
    await Promise.allSettled([tblCF.value?.reload?.(), tblSF.value?.reload?.(), tblDP.value?.reload?.()]);

    // fuerza remount
    keyCF.value++;
    keySF.value++;
    keyDP.value++;

    await nextTick();
    await Promise.allSettled([tblCF.value?.reload?.(), tblSF.value?.reload?.(), tblDP.value?.reload?.()]);
    emit('refresh-orphans');
}

/* === Prefijo moneda === */
const currencyPrefix = computed(() => (props.currencyCode ? props.currencyCode.replace(/\.$/, '') + ' ' : ''));

/* === Emitir totales al padre === */
watch([totalGcf, totalGsf, totalDep], () => {
    emit('totals-change', {
        'con-factura': Number(totalGcf.value ?? 0),
        'sin-factura': Number(totalGsf.value ?? 0),
        'deposito-transferencia': Number(totalDep.value ?? 0)
    });
});
</script>
