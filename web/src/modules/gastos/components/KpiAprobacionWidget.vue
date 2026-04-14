<template>
  <div
    class="grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-4 lg:grid-cols-10 my-2"
  >
    <!-- Estado de las aprobaciones para gastos de clientes -->
    <div
      class="bg-white col-span-1 md:col-span-4 lg:col-span-4 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0"
    >
      <p
        v-truncate-tooltip
        class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-700 mb-2 leading-snug"
      >
        Estado de las aprobaciones pendientes de Gastos de Clientes
      </p>

      <div class="grid grid-cols-4 sm:grid-cols-4 gap-2">
        <!-- Pendientes -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
            {{ kpiCliente.pendientes }}
          </div>
          <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">
            Pendientes
          </div>
        </div>

        <!-- En plazo -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
            {{ kpiCliente.enPlazo }}
          </div>
          <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">
            En plazo
          </div>
        </div>

        <!-- Vencidos -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div
            class="text-lg sm:text-xl md:text-2xl font-black"
            :class="kpiCliente.vencidos > 0 ? 'text-red-500' : 'text-surface-700'"
          >
            {{ kpiCliente.vencidos }}
          </div>
          <div
            class="text-[11px] sm:text-xs mt-1 leading-tight"
            :class="kpiCliente.vencidos > 0 ? 'text-red-500' : 'text-surface-500'"
          >
            Vencidos
          </div>
        </div>

        <!-- Rechazadas -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
            {{ kpiCliente.rechazadas }}
          </div>
          <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">
            Rechazadas
          </div>
        </div>
      </div>
    </div>

    <!-- Estado de las aprobaciones para gastos internos -->
    <div
      class="bg-white col-span-1 md:col-span-4 lg:col-span-4 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0"
    >
      <p
        v-truncate-tooltip
        class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-700 mb-2 leading-snug"
      >
        Estado de las aprobaciones pendientes de Gastos Internos
      </p>

      <div class="grid grid-cols-4 sm:grid-cols-4 gap-2">
        <!-- Pendientes -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
            {{ kpiInterno.pendientes }}
          </div>
          <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">
            Pendientes
          </div>
        </div>

        <!-- En plazo -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
            {{ kpiInterno.enPlazo }}
          </div>
          <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">
            En plazo
          </div>
        </div>

        <!-- Vencidos -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div
            class="text-lg sm:text-xl md:text-2xl font-black"
            :class="kpiInterno.vencidos > 0 ? 'text-red-500' : 'text-surface-700'"
          >
            {{ kpiInterno.vencidos }}
          </div>
          <div
            class="text-[11px] sm:text-xs mt-1 leading-tight"
            :class="kpiInterno.vencidos > 0 ? 'text-red-500' : 'text-surface-500'"
          >
            Vencidos
          </div>
        </div>

        <!-- Rechazadas -->
        <div class="border rounded-xl border-gray-200 px-2 py-2 sm:px-3 sm:py-3 text-center min-w-0">
          <div class="text-lg sm:text-xl md:text-2xl font-black text-surface-700">
            {{ kpiInterno.rechazadas }}
          </div>
          <div class="text-[11px] sm:text-xs text-surface-500 mt-1 leading-tight">
            Rechazadas
          </div>
        </div>
      </div>
    </div>

    <!-- Cumplimiento global -->
    <div
      class="bg-white col-span-1 md:col-span-4 lg:col-span-2 rounded-2xl p-3 sm:p-4 shadow-sm hover:shadow-md transition min-w-0"
    >
      <p
        v-truncate-tooltip
        class="kpi-title text-xs sm:text-sm md:text-base font-semibold text-surface-500 leading-snug"
      >
        Nivel de cumplimiento tiempo meta de aprobación
      </p>
      <div class="flex items-baseline justify-start mt-1">
        <span class="text-2xl sm:text-3xl md:text-3xl font-black text-green-600">
          {{ Math.round(cumplimientoGlobal) }}
        </span>
        <span class="ml-1 text-sm sm:text-base md:text-lg font-normal text-green-500">
          %
        </span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, watch, onMounted, nextTick } from 'vue';
import KPIService, { DEFAULT_FLOW_STATES } from '@/modules/gastos/services/KpiService';

const props = defineProps({
  userId: {
    type: [Number, String],
    required: false,
    default: null
  },
  isAdmin: {
    type: Boolean,
    default: false
  },
  taskNames: { type: Array, default: () => [] },
  flowStates: { type: Array, default: () => [] },
  autoLoad: { type: Boolean, default: true }
});

const kpiLoading = ref(false);
const kpiCliente = reactive({ pendientes: 0, enPlazo: 0, vencidos: 0, rechazadas: 0 });
const kpiInterno = reactive({ pendientes: 0, enPlazo: 0, vencidos: 0, rechazadas: 0 });
const cumplimientoGlobal = ref(0);

const getStates = () => {
  if (props.taskNames && props.taskNames.length) return props.taskNames;
  if (props.flowStates && props.flowStates.length) return props.flowStates;
  return DEFAULT_FLOW_STATES;
};

async function fetchKpi() {
  // Usuario normal: si no hay userId, no hacemos nada
  if (!props.isAdmin && (props.userId == null || props.userId === '')) return;

  const usuarioId = props.isAdmin ? null : Number(props.userId);

  try {
    kpiLoading.value = true;

    const resp = await KPIService.getAprobacion({
      usuarioId,
      flowStates: getStates()
    });

    const cliente = resp?.cliente ?? {};
    const interno = resp?.interno ?? {};
    const pct = resp?.cumplimientoGlobal ?? 0;

    Object.assign(kpiCliente, {
      pendientes: Number(cliente.pendientes ?? 0),
      enPlazo: Number(cliente.enPlazo ?? cliente.en_plazo ?? 0),
      vencidos: Number(cliente.vencidos ?? 0),
      rechazadas: Number(cliente.rechazadas ?? 0)
    });

    Object.assign(kpiInterno, {
      pendientes: Number(interno.pendientes ?? 0),
      enPlazo: Number(interno.enPlazo ?? interno.en_plazo ?? 0),
      vencidos: Number(interno.vencidos ?? 0),
      rechazadas: Number(interno.rechazadas ?? 0)
    });

    cumplimientoGlobal.value = Number(pct);
  } catch (e) {
    console.error('KPI load error:', e);
  } finally {
    kpiLoading.value = false;
  }
}

watch(
  () => [props.userId, props.isAdmin, (props.taskNames || []).join('|'), (props.flowStates || []).join('|')],
  () => fetchKpi()
);

onMounted(() => {
  if (props.autoLoad) fetchKpi();
});

/* Directiva: agrega title solo cuando el texto está truncado */
const vTruncateTooltip = {
  mounted(el, binding) {
    const getText = () =>
      (binding.value ?? el.textContent ?? '').toString().trim();

    const updateTitle = () => {
      const isTruncated =
        el.offsetHeight < el.scrollHeight || el.offsetWidth < el.scrollWidth;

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

defineExpose({ reload: fetchKpi });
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
