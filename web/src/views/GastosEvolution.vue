<template>
    <section class="rounded-2xl mb-6">
        <!-- Header + Rango -->
        <div class="flex items-center justify-between mb-3">
            <div>
                <p class="text-lg font-extrabold text-primary-500">Cuadro evolutivo de gastos</p>
                <p class="text-sm text-surface-500 -mt-0.5"></p>
            </div>
            <SelectButton v-model="range" :options="rangeOptions" class="!shadow" :allowEmpty="false" />
        </div>

        <!-- Chart -->
        <div class="card !bg-surface-50 border border-(--color-surface-300) !pb-8">
            <Chart type="line" :data="evoData" :options="evoOptions" class="h-[22rem] md:h-[26rem]" />
        </div>

        <!-- KPIs inferiores md:grid-cols-2 -->
        <div class="hidden grid grid-cols-1 md:grid-cols-1 gap-4 mt-4">
            <!-- Izquierda -->
            <div class="rounded-xl p-4 md:p-5 bg-neutral-900 text-white">
                <p class="text-base font-extrabold tracking-wide mb-2">HOY:</p>
                <ul class="space-y-2">
                    <li class="flex items-center justify-between">
                        <span class="text-white/85">Gastos aprobados</span>
                        <span class="font-bold tabular-nums">Bs {{ fmt(props.hoyAprobados) }}</span>
                    </li>
                    <li class="flex items-center justify-between">
                        <span class="text-white/85">Rend. realizados</span>
                        <span class="font-bold tabular-nums">Bs {{ fmt(3500) }}</span>
                    </li>
                    <li class="flex items-center justify-between">
                        <span class="text-white/85">Rend. Pendientes</span>
                        <span class="font-bold tabular-nums">Bs {{ fmt(1500) }}</span>
                    </li>
                </ul>
            </div>

            <!-- Derecha -->
            <div class="hidden rounded-xl p-4 md:p-5 bg-neutral-900 text-white">
                <p class="text-base font-extrabold tracking-wide mb-2">HOY:</p>

                <ul class="space-y-2">
                    <li class="grid grid-cols-12 items-baseline">
                        <span class="col-span-5 text-white/85">Mora Gastos</span>
                        <span class="col-span-2 font-extrabold" :class="pillClass(15)">15%</span>
                        <span class="col-span-2 text-white/85 text-right">25d</span>
                        <span class="col-span-3 font-bold text-right tabular-nums">Bs {{ fmt(22500) }}</span>
                    </li>

                    <li class="grid grid-cols-12 items-baseline">
                        <span class="col-span-5 text-white/85">Mora Facturas</span>
                        <span class="col-span-2 font-extrabold" :class="pillClass(50)">50%</span>
                        <span class="col-span-2 text-white/85 text-right">60d</span>
                        <span class="col-span-3 font-bold text-right tabular-nums">Bs {{ fmt(50000) }}</span>
                    </li>

                    <li class="grid grid-cols-12 items-baseline">
                        <span class="col-span-5 text-white/85">Límite de Gastos</span>
                        <span class="col-span-2 font-extrabold" :class="pillClass(50)">50%</span>
                        <span class="col-span-2 text-white/85 text-right">15d</span>
                        <span class="col-span-3 font-bold text-right tabular-nums">Bs {{ fmt(20000) }}</span>
                    </li>
                </ul>
            </div>
        </div>
    </section>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue';
import Chart from 'primevue/chart';
import evolutionGastosService from '@/modules/reports/services/EvolucionGastoServices';

const props = defineProps({
    hoyAprobados: { type: Number, default: 0 }
});
const range = ref('AÑO');
const rangeOptions = ['1M', '3M', '6M', 'AÑO'];

const evoData = ref();
const evoOptions = ref();

onMounted(() => {
    buildChart();
});

watch(range, buildChart);

/* ========= Helpers ========= */
function fmt(n) {
    return new Intl.NumberFormat('es-BO', { maximumFractionDigits: 0 }).format(n);
}

function hexToRgba(hex, alpha = 1) {
    const h = hex.replace('#', '').trim();
    const bigint = parseInt(h.length === 3 ? [...h].map((x) => x + x).join('') : h, 16);
    const r = (bigint >> 16) & 255,
        g = (bigint >> 8) & 255,
        b = bigint & 255;
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

function pillClass(v) {
    if (v >= 85) return 'text-emerald-400';
    if (v >= 60) return 'text-yellow-300';
    return 'text-red-400';
}

/* ========= Data generators por rango ========= */
async function buildChart() {
    var rango;
    if (!range.value === 'AÑO') {
        rango = 'YEAR';
    } else {
        rango = range.value;
    }

    const data = await evolutionGastosService.getEvolution({ range: rango, tz: 'America/La_Paz', action_event:'Registro RG en Sistema contable SAP'});

    //const { labels, values } = generateSeries(range.value);
    const labels = data.labels;
    const values = data.values;

    const doc = getComputedStyle(document.documentElement);

    const line = doc.getPropertyValue('--p-green-500') || '#22c55e';
    const grid = doc.getPropertyValue('--p-content-border-color') || '#e5e7eb';
    const text = doc.getPropertyValue('--p-text-color') || '#111827';
    const textMuted = doc.getPropertyValue('--p-text-muted-color') || '#6b7280';

    evoData.value = {
        labels,
        datasets: [
            {
                label: 'Gasto acumulado',
                data: values,
                borderColor: line,
                borderWidth: 2,
                pointRadius: 0,
                tension: 0.35,
                fill: true,
                backgroundColor: (ctx) => {
                    // gradiente vertical
                    const { chart } = ctx;
                    const { ctx: c, chartArea } = chart;
                    if (!chartArea) return null;
                    const g = c.createLinearGradient(0, chartArea.top, 0, chartArea.bottom);
                    g.addColorStop(0, hexToRgba(line, 0.25));
                    g.addColorStop(1, hexToRgba(line, 0.0));
                    return g;
                }
            }
        ]
    };

    evoOptions.value = {
        maintainAspectRatio: false,
        responsive: true,
        plugins: {
            legend: { display: false },
            tooltip: {
                callbacks: {
                    label: (ctx) => `Bs ${fmt(ctx.parsed.y)}`
                }
            }
        },
        interaction: { mode: 'index', intersect: false },
        scales: {
            x: {
                grid: { color: grid },
                ticks: { color: textMuted, maxRotation: 0, autoSkip: true }
            },
            y: {
                grid: { color: grid },
                ticks: {
                    color: textMuted,
                    callback: (v) => `Bs ${fmt(v)}`
                }
            }
        }
    };
}

/* Generación simple de curvas “tipo bolsa” */
function generateSeries(r) {
    if (r === '1M') return seriesByDays(30);
    if (r === '3M') return seriesByWeeks(12);
    if (r === '6M') return seriesByMonths(6);
    return seriesByMonths(12); // AÑO
}

function seriesByDays(n) {
    const today = new Date();
    const labels = [];
    for (let i = n - 1; i >= 0; i--) {
        const d = new Date(today);
        d.setDate(today.getDate() - i);
        labels.push(new Intl.DateTimeFormat('es', { day: '2-digit', month: 'short' }).format(d));
    }
    return { labels, values: makeWalk(n) };
}

function seriesByWeeks(n) {
    const labels = Array.from({ length: n }, (_, i) => `S${i + 1}`);
    return { labels, values: makeWalk(n, 42000, 900) };
}

function seriesByMonths(n) {
    const now = new Date();
    const labels = [];
    for (let i = n - 1; i >= 0; i--) {
        const d = new Date(now.getFullYear(), now.getMonth() - i, 1);
        labels.push(new Intl.DateTimeFormat('es', { month: 'short' }).format(d));
    }
    return { labels, values: makeWalk(n, 40000, 1200) };
}

function makeWalk(n, start = 38000, step = 800) {
    // random walk con caída y recuperación para dar “vida”
    let v = start;
    const arr = [];
    for (let i = 0; i < n; i++) {
        const drift = (Math.sin(i / 3) * step) / 6;
        const noise = (Math.random() - 0.5) * step;
        v = Math.max(0, v + drift + noise);
        // caída pronunciada a mitad
        if (i === Math.floor(n * 0.55)) v *= 0.7;
        arr.push(Math.round(v));
    }

    return arr;
}
</script>
