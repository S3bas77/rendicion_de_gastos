<template>
    <div class="flex flex-col md:flex-row gap-8 px-2 py-4">
        <div class="md:w-10/10 xl:w-10/10 2xl:w-10/10">
            <div class="flex justify-between items-center mb-8">
                <!-- IZQUIERDA: Avatar de usuario + saludo -->
                <div class="flex items-center">
                    <div>
                        <p class="text-2xl font-black text-surface-700 mb-1">Hola, {{ username }}</p>
                        <p class="text-md text-surface-400">Bienvenido al Panel de Gastos</p>
                    </div>
                </div>
                <!-- DERECHA: Avatar de calendario + fecha -->
                <div class="flex items-center gap-2">
                    <span class="text-md font-bold text-surface-700">
                        {{ formattedDate }}
                    </span>
                </div>
            </div>

            <!-- ============================================= -->
            <!-- Sección Módulos Principales                   -->
            <!-- ============================================= -->

            <!-- Dentro de tu <template> donde quieres los 2 bloques -->

            <section class="rounded-2xl mb-4">
                <!-- CARD -->
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6"></div>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-2 mt-6">
                    <GastosEvolution :hoyAprobados="aprobacionMontoTotal" />
                    <div>
                        <div class="flex items-center justify-between mb-5">
                            <p class="text-lg font-extrabold text-primary-500 ml-1">Estado de las solicitudes</p>
                        </div>
                        <div class="card !bg-surface-50 border border-(--color-surface-300)">
                            <ul class="list-none p-0 m-0 grid grid-cols-1 gap-2">
                                <!-- Encabezado (solo desktop) -->
                                <li class="hidden md:grid grid-cols-4 text-surface-500 font-bold text-md px-2">
                                    <span class="md:col-span-2">Estado</span>
                                    <span class="md:col-span-1 text-right pr-2">Monto Bs</span>
                                    <span class="md:col-span-1 text-right">KPI Cumpl.</span>
                                </li>
                                <ItemEstadoSolicitud
                                    estado="Pendientes de Aprobación"
                                    :monto="aprobacionMontoTotal"
                                    :kpi="aprobacionKpiPromedio"
                                    :count="aprobacionPendientesTotal"
                                />
                                <!-- Pendientes de Desembolso -->
                                <ItemEstadoSolicitud
                                    estado="Pendientes de Desembolso"
                                    :monto="resDesembolso?.montoPendiente ?? 0"
                                    :kpi="resDesembolso?.kpiPct ?? 0"
                                    :count="resDesembolso?.pendientes ?? 0"
                                />

                                <ItemEstadoSolicitud
                                    estado="Pendientes de Rendición"
                                    :monto="resRendicion?.montoPendiente ?? 0"
                                    :kpi="resRendicion?.kpiPct ?? 0"
                                    :count="resRendicion?.pendientes ?? 0"
                                />

                                <ItemEstadoSolicitud
                                    estado="Pendientes de Conciliación"
                                    :monto="resConciliacion?.montoPendiente ?? 0"
                                    :kpi="resConciliacion?.kpiPct ?? 0"
                                    :count="resConciliacion?.pendientes ?? 0"
                                />

                                <ItemEstadoSolicitud
                                    estado="Pendientes de Reembolso"
                                    :monto="resLiquidacion?.reembolsoPendiente ?? 0"
                                    :kpi="resLiquidacion?.reembolsoPendiente === 0 ? 0 : 100"
                                />

                                <ItemEstadoSolicitud
                                    estado="Pendientes de Liquidación"
                                    :monto="resLiquidacion?.montoPendiente ?? 0"
                                    :kpi="resLiquidacion?.kpiPct ?? 0"
                                    :count="resLiquidacion?.pendientes ?? 0"
                                />
                            </ul>
                        </div>
                    </div>
                    <!-- en tu template -->
                </div>
            </section>
           <!--  <section class="rounded-2xl mb-4"> -->
                <!-- Dos columnas responsivas -->
              <!--   <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <KpiPanel title="KPI de Informes de Rendiciones" :items="kpiRendiciones" />
                    <KpiPanel title="KPI de Aprobaciones" :items="kpiAprobaciones" />
                </div> -->
           <!--  </section> -->
        </div>
    </div>
</template>

<script setup>
import { onMounted, ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import ItemEstadoSolicitud from '@/views/ItemEstadoSolicitud.vue';
import GastosEvolution from '@/views/GastosEvolution.vue';
import KpiPanel from '@/views/KpiPanel.vue';
import RendicionKpiService from '@/modules/gastos/services/RendicionKpiService';

const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const username = ref(user?.username || 'Usuario');
const router = useRouter();

/* ----------------- Helpers de formato ----------------- */
function formatPct(n) {
    const num = Number(n ?? 0);
    return num.toLocaleString('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + '';
}

function fmtNumber(n) {
    return Number(n ?? 0);
}

/* ----------------- Tareas para cada grupo ----------------- */
const task_apro_proy = ['Revision y Aprobacion - Ant Reem'];
const task_apro_area = ['Revision y Aprobacion - Ant Corp'];
const task_apro_dir = ['Revision y aprobacion Direccion'];
const task_dessembolso = ['Revision de la Solicitud de Anticipo', 'Registro de Anticipo y Desembolso SAP', 'Desembolsar Anticipo'];
const task_rendicion = ['Registro de Gastos', 'Rendicion de Gastos'];
const task_conciliacion = ['Validar Rendicion de Gastos y Documentos'];
const task_liquidacion = ['Registro RG en Sistema contable SAP'];

/* ----------------- Estado crudo de respuestas ----------------- */
const resProyecto = ref(null);
const resArea = ref(null);
const resDireccion = ref(null);
const resDesembolso = ref(null);
const resRendicion = ref(null);
const resConciliacion = ref(null);
const resLiquidacion = ref(null);

/* ----------------- Derivados agregados para “Pendientes de Aprobación” y HOY ----------------- */
const aprobacionMontoTotal = computed(() =>
    [resProyecto.value, resArea.value, resDireccion.value].map((r) => r?.montoPendiente ?? 0).reduce((a, b) => a + b, 0));

const aprobacionPendientesTotal = computed(() =>
    [resProyecto.value, resArea.value, resDireccion.value].map((r) => r?.pendientes ?? 0).reduce((a, b) => a + b, 0));

const aprobacionKpiPromedio = computed(() => {
    // Tomamos solo los valores > 0
    const vals = [resProyecto.value, resArea.value, resDireccion.value].map((r) => Number(r?.kpiPct ?? 0)).filter((v) => v > 0);

    if (vals.length === 0) return 0;

    const total = vals.reduce((a, b) => a + b, 0);
    return Number((total / vals.length).toFixed(2));
});

/* ----------------- Items del panel KPI de Rendiciones (dejas tus estáticos) ----------------- */
const kpiRendiciones = ref([
    {
        title: 'Cumplimiento de Plazos',
        description: 'Rendiciones realizadas dentro del plazo',
        percentage: resRendicion?.kpiPct ?? 0,
        ratio: (resRendicion?.enPlazo ?? 0) + ' de ' + (resRendicion?.pendientes ?? 0)
    },
    {
        title: 'Máximo de días de atraso',
        description: 'Rendición con el mayor número de días de atraso',
        value: resRendicion?.max_vencida_request_number ?? 0,
        ratio: ''
    },
    {
        title: 'Pendientes de Rendición',
        description: 'Rendiciones que exceden el límite permitido de pendientes',
        value: resRendicion?.pendientes ?? 0,
        ratio: '0 de ' + (resRendicion?.pendientes ?? 0)
    }
]);

/* ----------------- Items dinámicos del panel KPI de Aprobaciones ----------------- */
const kpiAprobaciones = ref([
    { title: 'Cumplimiento SLA aprobaciones Proy.', description: 'Aprobaciones dentro del plazo', percentage: '-', ratio: '-' },
    { title: 'Cumplimiento SLA aprobaciones Área.', description: 'Aprobaciones dentro del plazo', percentage: '-', ratio: '-' },
    { title: 'Cumplimiento SLA aprobaciones Direc.', description: 'Aprobaciones dentro del plazo', percentage: '-', ratio: '-' }
]);

function toKpiItem(baseTitle, r) {
    if (!r) {
        console.warn(`Sin datos para ${baseTitle}`);
        return {
            title: baseTitle,
            description: 'Aprobaciones dentro del plazo',
            percentage: '0',
            ratio: '0 de 0'
        };
    }

    const d = r;

    return {
        title: baseTitle,
        description: 'Aprobaciones dentro del plazo',
        percentage: formatPct(d.kpiPct ?? 0), // <- campo correcto
        ratio: `${fmtNumber(d.enPlazo ?? 0)} de ${fmtNumber(d.pendientes ?? 0)}`
    };
}

/* ----------------- Carga inicial ----------------- */
onMounted(async () => {
    const [p1, p2, p3, d1, r1, c1, l1] = await Promise.allSettled([
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_apro_proy }),
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_apro_area }),
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_apro_dir }),
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_dessembolso }),
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_rendicion }),
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_conciliacion }),
        RendicionKpiService.getResumen({ hoy: '', taskNames: task_liquidacion })
    ]);

    resProyecto.value = p1.status === 'fulfilled' ? p1.value : null;
    resArea.value = p2.status === 'fulfilled' ? p2.value : null;
    resDireccion.value = p3.status === 'fulfilled' ? p3.value : null;
    resDesembolso.value = d1.status === 'fulfilled' ? d1.value : null;
    resRendicion.value = r1.status === 'fulfilled' ? r1.value : null;
    resConciliacion.value = c1.status === 'fulfilled' ? c1.value : null;
    resLiquidacion.value = l1.status === 'fulfilled' ? l1.value : null;

    // Mostrar cada data
    console.log(' Proyecto:', resProyecto.value);
    console.log(' Area:', resArea.value);
    console.log(' Dir:', resDireccion.value);
    console.log(' Desembolso:', resDesembolso.value);
    console.log(' Rendicion:', resRendicion.value);
    console.log(' Conciliacion:', resConciliacion.value);
    console.log(' Liquidacion:', resLiquidacion.value);

    kpiAprobaciones.value = [
        toKpiItem('Cumplimiento SLA aprobaciones Proy.', resProyecto.value),
        toKpiItem('Cumplimiento SLA aprobaciones Área.', resArea.value),
        toKpiItem('Cumplimiento SLA aprobaciones Direc.', resDireccion.value)
    ];
});

/* ----------------- Fecha formateada ----------------- */
function formatDateES(date) {
    const dtf = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'long', year: 'numeric' });
    const parts = dtf.formatToParts(date).reduce((acc, p) => {
        if (p.type === 'day') acc.day = p.value;
        if (p.type === 'month') acc.month = p.value;
        if (p.type === 'year') acc.year = p.value;
        return acc;
    }, {});
    return `${parts.day} ${parts.month}, ${parts.year}`;
}

const formattedDate = computed(() => formatDateES(new Date()));
</script>
