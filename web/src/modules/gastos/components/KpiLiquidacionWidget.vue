<!-- src/modules/gastos/components/KpiLiquidacionWidget.vue -->
<template>
    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-4 lg:grid-cols-10 my-2">
        <!-- Estado de liquidaciones -->
        <div
            v-if="showEstadoRendiciones"
            class="bg-white col-span-1 md:col-span-4 lg:col-span-3 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0"
        >
            <div class="flex items-center justify-between mb-2">
                <p class="text-sm sm:text-base font-semibold text-surface-700 leading-tight">Estado de liquidaciones</p>
                <span v-if="loading" class="text-[10px] sm:text-xs text-surface-400"> cargando… </span>
            </div>

            <div class="grid grid-cols-3 gap-2">
                <!-- Pendientes -->
                <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
                    <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
                        {{ kpiPendientes }}
                    </div>
                    <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">Pendientes</div>
                </div>

                <!-- En plazo -->
                <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
                    <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
                        {{ kpiEnPlazo }}
                    </div>
                    <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">En plazo</div>
                </div>

                <!-- Vencidos -->
                <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
                    <div
                        class="text-lg sm:text-xl md:text-2xl font-black"
                        :class="kpiVencidos > 0 ? 'text-red-500' : 'text-surface-700'"
                    >
                        {{ kpiVencidos }}
                    </div>
                    <div
                        class="text-[11px] sm:text-xs mt-1 leading-tight"
                        :class="kpiVencidos > 0 ? 'text-red-500' : 'text-surface-500'"
                    >
                        Vencidos
                    </div>
                </div>
            </div>

            <p v-if="errorMsg" class="mt-2 text-[11px] sm:text-xs text-red-500">
                {{ errorMsg }}
            </p>
        </div>

        <!-- Cumplimiento al plazo -->
        <div class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0">
            <p v-truncate-tooltip class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-500 leading-snug">
                Cumplimiento al plazo de liquidación de las rendiciones
            </p>
            <div class="flex items-baseline justify-start mt-1">
                <span class="text-xl sm:text-2xl md:text-2xl font-black text-green-600">
                    {{ Math.round(kpiPlazoContabilidad) }}
                </span>
                <span class="ml-1 text-sm sm:text-base font-normal text-green-500"> % </span>
            </div>
        </div>

        <!-- Monto liquidaciones por realizar -->
        <div class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0">
            <p v-truncate-tooltip class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-500 leading-snug">
                Monto acumulado de liquidaciones por realizar
            </p>
            <div class="flex items-baseline justify-start mt-1">
                <span class="text-xl sm:text-2xl md:text-2xl font-black text-surface-700">
                    Bs {{ utils.formatNumber(kpiGastoSinRendicion) }}
                </span>
            </div>
            <div class="text-right text-[11px] sm:text-xs text-surface-400 mt-1 sm:mt-2 whitespace-nowrap">
                Límite: Bs {{ utils.formatNumber(kpiLimiteGasto) }}
            </div>
        </div>

        <!-- Reembolsos pendientes a empleados -->
        <div class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0">
            <p v-truncate-tooltip class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-500 leading-snug">
                Monto acumulado de reembolsos pendientes a empleados
            </p>
            <div class="flex items-baseline justify-start mt-1">
                <span class="text-xl sm:text-2xl md:text-2xl font-black text-surface-700">
                    Bs {{ utils.formatNumber(kpiReembolsosPendientes) }}
                </span>
            </div>
        </div>
    </div>
</template>

<script setup>
import { ref, watch, onMounted, nextTick } from 'vue';
import RendicionKpiService from '@/modules/gastos/services/RendicionKpiService';

const props = defineProps({
    userId: { type: [Number, String], default: null },
    hoy: { type: String, default: '' },
    autoLoad: { type: Boolean, default: true },
    limiteGasto: { type: Number, default: 0 },
    locale: { type: String, default: 'es-BO' },
    currency: { type: String, default: 'BOB' },
    maxFractionDigits: { type: Number, default: 2 },
    taskNames: { type: Array, default: () => [] },
    showEstadoRendiciones: { type: Boolean, default: true }
});

const loading = ref(false);
const errorMsg = ref('');

const kpiPendientes = ref(0);
const kpiEnPlazo = ref(0);
const kpiVencidos = ref(0);
const kpiRechazadas = ref(0);
const kpiPlazoContabilidad = ref(0);
const kpiPlazoCliente = ref(0);
const kpiGastoSinRendicion = ref(0);
const kpiReembolsosPendientes = ref(0);
const kpiLimiteGasto = ref(0);

const utils = {
    formatNumber(n) {
        const v = Number.isFinite(Number(n)) ? Number(n) : 0;
        try {
            return new Intl.NumberFormat(props.locale, {
                minimumFractionDigits: 0,
                maximumFractionDigits: props.maxFractionDigits
            }).format(v);
        } catch {
            return String(v.toFixed(props.maxFractionDigits));
        }
    }
};

function setZeros() {
    kpiPlazoContabilidad.value = 0;
    kpiPlazoCliente.value = 0;
    kpiGastoSinRendicion.value = 0;
    kpiReembolsosPendientes.value = 0;
    kpiPendientes.value = 0;
    kpiEnPlazo.value = 0;
    kpiVencidos.value = 0;
    kpiRechazadas.value = 0;
}

async function fetchKpi() {
    loading.value = true;
    errorMsg.value = '';
    try {
        const usuarioId = props.userId === null || props.userId === '' ? null : Number(props.userId);

        const payload = await RendicionKpiService.getResumen({
            usuarioId,
            hoy: props.hoy || null,
            taskNames: props.taskNames || []
        });

        if (!payload || typeof payload !== 'object') {
            setZeros();
            return;
        }

        kpiPlazoContabilidad.value = Number(payload.kpiPct ?? payload.kpi_pct ?? 0);
        kpiPlazoCliente.value = Number(payload.kpiClientePct ?? payload.kpi_cliente_pct ?? 0);

        kpiGastoSinRendicion.value = Number(payload.montoPendiente ?? payload.monto_pendiente ?? payload.kpi_monto_pendiente ?? 0);
        kpiReembolsosPendientes.value = Number(
            payload.reembolsoPendiente ?? payload.reembolso_pendiente ?? payload.kpi_reembolso_pendiente ?? 0
        );

        kpiPendientes.value = Number(payload.pendientes ?? 0);
        kpiEnPlazo.value = Number(payload.enPlazo ?? payload.en_plazo ?? 0);
        kpiVencidos.value = Number(payload.vencidos ?? 0);
        kpiRechazadas.value = Number(payload.rechazados ?? 0);

        kpiLimiteGasto.value = Number(props.limiteGasto ?? 0);
    } catch (e) {
        setZeros();
        errorMsg.value = 'No se pudo cargar el KPI.';
    } finally {
        loading.value = false;
    }
}

watch(
    () => [props.userId, props.hoy, (props.taskNames || []).join('|'), props.limiteGasto],
    () => fetchKpi()
);

onMounted(() => {
    if (props.autoLoad) fetchKpi();
});

/* Directiva para tooltip solo cuando el título está truncado */
const vTruncateTooltip = {
    mounted(el, binding) {
        const getText = () => (binding.value ?? el.textContent ?? '').toString().trim();

        const updateTitle = () => {
            const isTruncated = el.offsetHeight < el.scrollHeight || el.offsetWidth < el.scrollWidth;

            if (isTruncated) {
                el.setAttribute('title', getText());
            } else {
                el.removeAttribute('title');
            }
        };

        el.__updateTruncateTitle__ = updateTitle;
        nextTick(updateTitle);
        window.addEventListener('resize', updateTitle);
    },
    updated(el) {
        const fn = el.__updateTruncateTitle__;
        if (fn) fn();
    },
    unmounted(el) {
        const fn = el.__updateTruncateTitle__;
        if (fn) window.removeEventListener('resize', fn);
    }
};

defineExpose({ reload: fetchKpi, utils });
</script>

<style scoped>
.kpi-title {
    display: -webkit-box;
    -webkit-line-clamp: 2; /* máximo 2 líneas */
    -webkit-box-orient: vertical;
    overflow: hidden;
    text-overflow: ellipsis;
}
</style>
