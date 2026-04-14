<template>
    <div class="flex flex-col md:flex-row gap-8 px-2 py-4">
        <div class="md:w-8/10 xl:w-8/10 2xl:w-8/10">
            <div class="flex justify-between items-center mb-8">
                <!-- IZQUIERDA: Avatar de usuario + saludo -->
                <div class="flex items-center">
                    <div>
                        <p class="text-2xl font-black text-surface-700 mb-1">Hola, Aldair</p>
                        <p class="text-md text-surface-400">Bienvenido al Panel de Gastos</p>
                    </div>
                </div>
                <!-- DERECHA: Avatar de calendario + fecha -->
                <div class="flex items-center gap-2">
                    <span class="text-md font-bold text-surface-700">
                        {{ formattedDate }}
                    </span>
                    <Avatar icon="pi pi-calendar" size="large" shape="circle" />
                </div>
            </div>

            <!-- ============================================= -->
            <!-- Sección Módulos Principales                   -->
            <!-- ============================================= -->
            <section class="rounded-2xl mb-4">
                <!-- TITLE -->
                <div class="flex items-end justify-between mb-2">
                    <p class="text-md font-bold text-primary-500 ml-1">KPI de Informes de Rendiciones</p>
                    <SelectButton v-model="kpiDateSelected" :options="options" class="!shadow" />
                </div>
                <!-- CARD -->
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
                    <KpiCard
                        title="Cumplimiento de Plazos"
                        :label="kpiLabel"
                        :value="120"
                        :showPorcentaje="false"
                        percentage="18.0%"
                        description="Rendiciones realizadas dentro de plazo"
                        ratio="3 de 6"
                    />
                    <KpiCard
                        title=" Maximo dias de atraso"
                        :label="kpiLabel"
                        :value="15"
                        percentage="0%"
                        description="Rendicion con maximo dias a de atraso"
                        ratio="3 de 6"
                    />
                    <KpiCard
                        title="Pendientes de Rendicion"
                        :label="kpiLabel"
                        :value="120"
                        percentage="18.0%"
                        description="Rendiciones que exceden el limite permitido de pendientes"
                        ratio="3 de 6"
                    />
                </div>

                <!-- TITLE -->
                <div class="flex items-end justify-between mb-2 mt-6">
                    <p class="text-md font-bold text-primary-500 ml-1">KPI de Aprobaciones</p>
                </div>
                <!-- CARD -->
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
                    <KpiCard
                        title="Cumplimiento SLA aprobaciones Proy."
                        :label="kpiLabel"
                        :value="5"
                        percentage="34.0%"
                        description=" Aprobaciones dentro del plazo"
                        ratio="3 de 6"
                    />
                    <KpiCard
                        title="Cumplimiento SLA aprobaciones Área."
                        :label="kpiLabel"
                        :value="172"
                        percentage="34.0%"
                        description="Aprobaciones dentro del plazo"
                        ratio="3 de 6"
                    />
                    <KpiCard
                        title=" Cumplimiento SLA aprobaciones Direc."
                        :label="kpiLabel"
                        :value="120"
                        percentage="18.0%"
                        description="Aprobaciones dentro del plazo"
                        ratio="3 de 6"
                    />
                </div>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-2 mt-6">
                    <div>
                        <div class="flex items-center justify-between mb-5">
                            <p class="text-md font-bold text-primary-500 ml-1">Estado de las solicitudes</p>
                        </div>
                        <div class="card !bg-surface-50 border border-(--color-surface-300)">
                            <ul class="list-none p-0 m-0 grid grid-cols-1 gap-2">
                                <!-- HEADER ROW (opcional para columnas) -->
                                <li class="hidden md:grid grid-cols-4 text-surface-500 font-bold text-md px-2">
                                    <span class="md:col-span-2">Estado</span>
                                    <span class="md:col-span-1">Monto Bs</span>
                                    <span class="md:col-span-1">KPI Cumplimiento</span>
                                </li>

                                <ItemEstadoSolicitud estado="Pendientes de Aprobación" monto="200 Bs" :kpi="50" />
                                <ItemEstadoSolicitud estado="Pendientes de Desembolso" monto="320 Bs" :kpi="78" />
                                <ItemEstadoSolicitud estado="Pendientes de Rendición" monto="120 Bs" :kpi="20" />
                                <ItemEstadoSolicitud estado="Pendientes de Conciliación" monto="1520 Bs" :kpi="100" />
                                <ItemEstadoSolicitud estado="Pendientes de Reembolso" monto="123 Bs" :kpi="45" />
                                <ItemEstadoSolicitud estado="Pendientes  Rechazadas" monto="15 Bs" :kpi="62" />
                            </ul>
                        </div>
                    </div>

                    <div>
                        <div class="flex items-center justify-between mb-5">
                            <p class="text-md font-bold text-primary-500 ml-1">Estado de las solicitudes</p>
                        </div>
                        <div class="card !bg-surface-50 border border-(--color-surface-300) scale-100">
                            <Chart type="line" :data="chartData" :options="chartOptions" class="h-[30rem]" />
                        </div>
                    </div>
                </div>
            </section>
        </div>
        <div class="md:w-3/10 xl:w-2/10 2xl:w-2/10">
            <div class="flex justify-end items-center mb-4 gap-4 py-4">
                <!-- DERECHA: Avatar de calendario + fecha -->
                <span class="text-xl font-bold text-surface-700"> Configuración </span>
                <Avatar icon="pi pi-cog" shape="circle" class="mr-3" />
            </div>
            <div class="flex flex-col gap-4">
                <span class="text-xl font-bold text-surface-700"> Accesos directos </span>

                <CardAccesoDirecto
                    title="Gestión de acceso"
                    icon="pi pi-lock"
                    route="request/list"
                    gradientClass="bg-gradient-to-r from-red-50 to-blue-100 bg-opacity-30 backdrop-blur-lg"
                />

                <CardAccesoDirecto
                    title="Gestión de parámetros"
                    icon="pi pi-cog"
                    route="/gestion-parametros"
                    gradientClass="bg-gradient-to-r from-green-50 to-teal-100 bg-opacity-30 backdrop-blur-lg"
                />
            </div>
        </div>
    </div>
</template>

<script setup>
import { onMounted, ref, computed } from 'vue';
import Avatar from 'primevue/avatar';
import { useRouter } from 'vue-router';
import KpiCard from '@/views/KpiCard.vue';
import CardAccesoDirecto from '@/views/CardAccesos.vue';
import ItemEstadoSolicitud from '@/views/ItemEstadoSolicitud.vue';
import Chart from 'primevue/chart';

const router = useRouter();
const username = ref('Aldair');
const kpiDateSelected = ref('Diario');
const options = ref(['Diario', 'Semanal', 'Mensual']);

const kpiLabel = computed(() => {
    switch (kpiDateSelected.value) {
        case 'Diario':  return 'Hoy';
        case 'Semanal': return 'Esta semana';
        case 'Mensual': return 'Este mes';
        default:        return '';
    }
});

onMounted(() => {
    chartData.value = setChartData();
    chartOptions.value = setChartOptions();
});

const chartData = ref();
const chartOptions = ref();

const setChartData = () => {
    const documentStyle = getComputedStyle(document.documentElement);

    return {
        labels: ['Lun', 'Mar', 'March', 'April', 'May', 'June', 'July'],
        datasets: [
            {
                label: 'First Dataset',
                data: [65, 59, 80, 81, 56, 55, 40],
                fill: false,
                tension: 0.4,
                borderColor: documentStyle.getPropertyValue('--p-cyan-500')
            },
            {
                label: 'Second Dataset',
                data: [28, 48, 40, 19, 86, 27, 90],
                fill: false,
                borderDash: [5, 5],
                tension: 0.4,
                borderColor: documentStyle.getPropertyValue('--p-orange-500')
            },
            {
                label: 'Third Dataset',
                data: [12, 51, 62, 33, 21, 62, 45],
                fill: true,
                borderColor: documentStyle.getPropertyValue('--p-gray-500'),
                tension: 0.4,
                backgroundColor: 'rgba(107, 114, 128, 0.2)'
            }
        ]
    };
};
const setChartOptions = () => {
    const documentStyle = getComputedStyle(document.documentElement);
    const textColor = documentStyle.getPropertyValue('--p-text-color');
    const textColorSecondary = documentStyle.getPropertyValue('--p-text-muted-color');
    const surfaceBorder = documentStyle.getPropertyValue('--p-content-border-color');

    return {
        maintainAspectRatio: false,
        aspectRatio: 0.6,
        plugins: {
            legend: {
                labels: {
                    color: textColor
                }
            }
        },
        scales: {
            x: {
                ticks: {
                    color: textColorSecondary
                },
                grid: {
                    color: surfaceBorder
                }
            },
            y: {
                ticks: {
                    color: textColorSecondary
                },
                grid: {
                    color: surfaceBorder
                }
            }
        }
    };
};

// Función para formatear la fecha en "16 mayo, 2025"
function formatDateES(date) {
    const dtf = new Intl.DateTimeFormat('es', {
        day: 'numeric',
        month: 'long',
        year: 'numeric'
    });
    // formatToParts para extraer sólo día, mes y año
    const parts = dtf.formatToParts(date).reduce((acc, p) => {
        if (p.type === 'day') acc.day = p.value;
        if (p.type === 'month') acc.month = p.value;
        if (p.type === 'year') acc.year = p.value;
        return acc;
    }, {});
    // Construir "16 mayo, 2025"
    return `${parts.day} ${parts.month}, ${parts.year}`;
}
function goTo(ruta) {
    router.push({ name: ruta });
}

const formattedDate = computed(() => formatDateES(new Date()));
</script>
