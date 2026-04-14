<!-- src/modules/gastos/components/KpiConciliacionWidget.vue -->
<template>
  <!--
    Reemplaza SOLO este contenedor principal.
    Usamos 12 columnas en LG para una distribución más uniforme:
    - Estado de conciliaciones = 4
    - Cada KPI simple = 2
  -->
  <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-4 lg:grid-cols-12 gap-3 my-2 items-stretch auto-rows-fr">
    <!-- Estado de conciliaciones -->
    <div v-if="showEstadoRendiciones"
      class="bg-white col-span-1 md:col-span-4 lg:col-span-4 rounded-2xl p-2 sm:p-3 shadow-sm hover:shadow-md transition min-w-0 h-full min-h-[124px] flex flex-col">
      <div class="flex items-center justify-between mb-1">
        <p class="text-xs font-semibold text-surface-500 leading-snug min-h-[2.1rem]">
          Estado de las conciliaciones</p>
        <span v-if="loading" class="text-[10px] text-surface-400"> cargando… </span>
      </div>

      <div class="grid grid-cols-4 gap-2 flex-1">
        <!-- Pendientes -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 text-center min-w-0">
          <div class="text-lg sm:text-xl font-black text-surface-700">
            {{ kpiPendientes }}
          </div>
          <div class="text-[10px] sm:text-[11px] text-surface-500 mt-1 leading-tight">Pendientes</div>
        </div>

        <!-- En plazo -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 text-center min-w-0">
          <div class="text-lg sm:text-xl font-black text-surface-700">
            {{ kpiEnPlazo }}
          </div>
          <div class="text-[10px] sm:text-[11px] text-surface-500 mt-1 leading-tight">En plazo</div>
        </div>

        <!-- Vencidos -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 text-center min-w-0">
          <div class="text-lg sm:text-xl font-black" :class="kpiVencidos > 0 ? 'text-red-500' : 'text-surface-700'">
            {{ kpiVencidos }}
          </div>
          <div class="text-[10px] sm:text-[11px] mt-1 leading-tight"
            :class="kpiVencidos > 0 ? 'text-red-500' : 'text-surface-500'">
            Vencidos
          </div>
        </div>

        <!-- Rechazadas -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 text-center min-w-0">
          <div class="text-lg sm:text-xl font-black text-surface-700">
            {{ kpiRechazadas }}
          </div>
          <div class="text-[10px] sm:text-[11px] text-surface-500 mt-1 leading-tight">Rechazadas</div>
        </div>
      </div>

      <p v-if="errorMsg" class="mt-1 text-[10px] sm:text-[11px] text-red-500">
        {{ errorMsg }}
      </p>
    </div>

    <!-- Plazo de conciliaciones -->
    <div
      class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-2 sm:p-3 shadow-sm hover:shadow-md transition min-w-0 h-full min-h-[124px] flex flex-col">
      <p v-truncate-tooltip class="text-ms font-semibold text-surface-500 leading-snug min-h-[2.1rem]">
        Nivel de cumplimiento plazo de entrega de conciliaciones
      </p>
      <div class="flex items-baseline justify-start mt-auto">
        <span class="text-lg sm:text-xl font-black text-green-600">
          {{ Math.round(kpiPlazoContabilidad) }}
        </span>
        <span class="ml-1 text-xs sm:text-sm font-normal text-green-500">%</span>
      </div>
      <div class="h-[14px] sm:h-[16px]"></div>
    </div>

    <!-- Plazo rendiciones al cliente -->
    <!--   <div
            class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0 h-full flex flex-col justify-between"
        >
            <p v-truncate-tooltip class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-500 leading-snug">
                Nivel de cumplimiento plazo de entrega de rendiciones al cliente
            </p>
            <div class="flex items-baseline justify-start mt-1">
                <span class="text-xl sm:text-2xl md:text-2xl font-black text-green-600">
                    {{ Math.round(kpiPlazoCliente) }}
                </span>
                <span class="ml-1 text-sm sm:text-base font-normal text-green-500"> % </span>
            </div>
        </div> -->

    <!-- Fondos sin conciliar -->
    <div
      class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-2 sm:p-3 shadow-sm hover:shadow-md transition min-w-0 h-full min-h-[124px] flex flex-col">
      <p v-truncate-tooltip class="text-ms font-semibold text-surface-500 leading-snug min-h-[2.1rem]">
        Monto total de fondos sin conciliar
      </p>
      <div class="flex items-baseline justify-start mt-auto">
        <span class="text-lg sm:text-xl font-black text-surface-700">
          Bs {{ utils.formatNumber(kpiGastoSinRendicion) }}
        </span>
      </div>
      <div class="text-right text-[10px] sm:text-[11px] text-surface-400 mt-1 whitespace-nowrap">
        Límite: Bs {{ utils.formatNumber(kpiLimiteGasto) }}
      </div>
    </div>

    <!-- Reembolsos pendientes -->
    <div
      class="bg-white col-span-1 lg:col-span-2 rounded-2xl p-2 sm:p-3 shadow-sm hover:shadow-md transition min-w-0 h-full min-h-[124px] flex flex-col">
      <p v-truncate-tooltip class="text-ms font-semibold text-surface-500 leading-snug min-h-[2.1rem]">
        Monto total de reembolsos pendientes a empleados
      </p>
      <div class="flex items-baseline justify-start mt-auto">
        <span class="text-lg sm:text-xl font-black text-surface-700">
          Bs {{ utils.formatNumber(kpiReembolsosPendientes) }}
        </span>
      </div>
            <div class="h-[14px] sm:h-[16px]"></div>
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
    kpiGastoSinRendicion.value = Number(payload.montoPendiente ?? payload.kpi_monto_pendiente ?? 0);
    kpiReembolsosPendientes.value = Number(payload.reembolsoPendiente ?? payload.kpi_reembolso_pendiente ?? 0);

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

/* Directiva: agrega title solo si el texto está truncado */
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
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
