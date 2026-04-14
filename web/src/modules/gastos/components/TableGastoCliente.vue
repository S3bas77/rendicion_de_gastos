<template>
    <DataTable
        dataKey="id"
        :value="processList"
        :loading="loading"
        :lazy="true"
        :paginator="true"
        :rows="rows"
        :first="first"
        :totalRecords="totalRecords"
        :filters="filters"
        :sortField="sortField"
        :sortOrder="sortOrder"
        responsiveLayout="stack"
        :rowHover="true"
        :rowsPerPageOptions="[5, 10, 20, 50]"
        paginatorTemplate="RowsPerPageDropdown CurrentPageReport PrevPageLink NextPageLink"
        currentPageReportTemplate="Mostrando {first} a {last} de {totalRecords} solicitudes"
        scrollable
        :scrollHeight="'calc(100vh - 125px)'"
        @page="onLazy"
        @sort="onLazy"
        @filter="onLazy"
    >
        <template #header>
            <div class="w-full">
                <div class="grid grid-cols-12 gap-6 !p-0 !m-0"></div>
            </div>
        </template>

        <Column field="request_number" header="ID Sol." sortable class="min-w-42" />

        <Column field="register_date" header="Fecha Sol." sortable class="min-w-35">
            <template #body="{ data }">
                {{ utils.formatDateMinutes(new Date(data.register_date)) }}
            </template>
        </Column>

        <Column field="title" header="Concepto del gasto" sortable class="min-w-80">
            <template #body="{ data }">
                <span>{{ utils.solicitudValue(data) }}</span>
            </template>
        </Column>
        <Column field="amount" header="Monto" sortable >
            <template #body="{ data }">
                <span class="text-blue-500 font-semibold">
                    {{ utils.formatNumber(data.amount) }}
                </span>
            </template>
        </Column>

        <Column header="Estado flujo" class="min-w-40">
            <template #body="{ data }">
                {{ getFlowState(data) }}
            </template>
        </Column>

        <Column header="Plazo Estado" class="min-w-40">
            <template #body="{ data }">{{ colPlazoEstado(data) }}</template>
        </Column>

        <Column header="Cumplimiento" class="min-w-35">
            <template #body="{ data }">
                <span :class="colCumplimientoClass(data)">{{ colCumplimientoEstado(data) }}</span>
            </template>
        </Column>

        <!-- NUEVA columna: ver diagrama -->
<!--         <Column frozen align-frozen="right" :exportable="false" header="" class="min-w-15">
            <template #body="{ data }"> </template>
        </Column> -->

        <Column frozen align-frozen="right" :exportable="false" header="" class="min-w-30">
            <template #body="{ data }">
                <Button
                    v-if="data.jbpm_process_id != 0"
                    class="shadow !rounded-2xl"
                    icon="pi pi-history"
                    variant="text"
                    size="small"
                    @click="openEvents(data)"
                    v-tooltip="'Ver eventos procesados'"
                />

                <Button
                    v-if="data.jbpm_process_id != 0"
                    class="shadow !rounded-2xl"
                    icon="pi pi-sitemap"
                    variant="text"
                    severity="secondary"
                    size="small"
                    @click="verDiagrama(data)"
                    v-tooltip="'Ver diagrama del proceso'"
                />

                <Button
                    class="shadow !rounded-2xl"
                    icon="pi pi-book"
                    variant="text"
                    size="small"
                    @click="editRequest(data)"
                    :v-tooltip="props.history ? 'Visualizar solicitud (solo lectura)' : 'Editar solicitud'"
                />
            </template>
        </Column>
    </DataTable>

    <!-- Dialog para mostrar la imagen SVG -->
    <Dialog v-model:visible="dialog.visible" modal :dismissableMask="true" header="Diagrama del proceso" :style="{ width: '88vw' }">
        <div class="flex items-center justify-between gap-3 mb-3">
            <div class="text-sm text-gray-600">
                <b>Instancia:</b> {{ dialog.instanceId }} &nbsp;|&nbsp; <b>Contenedor:</b> {{ dialog.containerId }}
                &nbsp;|&nbsp;
                <b>Tipo:</b> {{ dialog.contentType }}
            </div>
            <div class="flex items-center gap-2">
                <Button icon="pi pi-search-minus" size="small" @click="zoomOut" v-tooltip="'Alejar'" />
                <Button icon="pi pi-search" size="small" @click="zoomReset" v-tooltip="'Reset zoom'" />
                <Button icon="pi pi-search-plus" size="small" @click="zoomIn" v-tooltip="'Acercar'" />
                <span class="text-xs w-12 text-center">{{ Math.round(dialog.zoom * 100) }}%</span>
                <span class="mx-2 border-l h-5"></span>
                <Button icon="pi pi-external-link" size="small" @click="abrirNuevaPestana" v-tooltip="'Abrir en nueva pestaña'" />
                <Button icon="pi pi-download" size="small" @click="descargarSVG" v-tooltip="'Descargar SVG'" />
                <!--  <Button icon="pi pi-image" size="small" @click="descargarPNG" v-tooltip="'Descargar PNG'" />-->
            </div>
        </div>

        <div class="svg-scroll-wrapper">
            <!-- sin transform; el zoom se aplica en el width del <img> -->
            <img
                v-if="dialog.dataUri && dialog.dataUri.startsWith('data:image/svg+xml')"
                :src="dialog.dataUri"
                :alt="`Proceso ${dialog.instanceId}`"
                class="svg-img"
                :style="{ width: dialog.zoom * 100 + '%', height: 'auto' }"
            />
            <object
                v-else-if="dialog.dataUri"
                :data="dialog.dataUri"
                type="image/svg+xml"
                class="svg-img"
                :style="{ width: dialog.zoom * 100 + '%', height: 'auto' }"
            ></object>

            <div v-else class="text-sm text-red-600">No se pudo cargar la imagen.</div>
        </div>

        <template #footer>
            <small class="text-gray-500">
                Usa la rueda del mouse / trackpad para desplazarte. El zoom se controla con los botones.
            </small>
        </template>
    </Dialog>

    <Dialog
        v-model:visible="eventsDialog.visible"
        modal
        :dismissableMask="true"
        header="Tareas procesadas"
        :style="{ width: 'min(720px, 95vw)' }"
        :breakpoints="{ '960px': '90vw', '640px': '95vw' }"
    >
        <template #header>
            <div class="flex flex-col">
                <span class="text-lg font-bold">Historial de tareas</span>
                <span class="text-sm text-surface-400">
                    Solicitud: {{ eventsDialog.row?.request_number }} — {{ eventsDialog.row?.title }}
                </span>
            </div>
        </template>

        <div v-if="processedEvents.length === 0" class="py-6 text-surface-400">No hay tareas procesadas aún.</div>

        <!-- SCROLL AREA -->
        <div v-else class="events-scroll space-y-3 pr-1">
            <div
                v-for="ev in processedEvents"
                :key="ev.id"
                class="border rounded-xl p-3 flex flex-col gap-1 font-mono"
                :class="['border-l-4', evBorderClass(ev)]"
            >
                <div class="flex items-center justify-between gap-3">
                    <div class="font-semibold truncate">{{ ev.taskName }}</div>

                    <!-- Chip de estado con color -->
                    <Tag :value="statusLabel(ev)" :severity="statusSeverity(ev)" rounded />
                </div>

                <div class="text-sm text-surface-700">
                    <span class="font-bold">Usuario:</span> {{ ev.user }}
                    <span v-if="ev.group"> &nbsp;|&nbsp; <span class="font-bold">Grupo:</span> {{ ev.group }}</span>
                </div>

                <div class="text-sm text-surface-700">
                    <span class="font-bold">Creado:</span> {{ formatearFecha(ev.created) }}
                    <span v-if="ev.start"> &nbsp;|&nbsp; <span class="font-bold">Inicio:</span> {{ formatearFecha(ev.start) }}</span>
                    <span v-if="ev.end"> &nbsp;|&nbsp;<span class="font-bold">Fin:</span> {{ formatearFecha(ev.end) }}</span>
                </div>

                <div class="text-sm text-surface-500" v-if="ev.cumplimiento || ev.plazo">
                    <span v-if="ev.cumplimiento"><span class="font-bold">Cumplimiento:</span> {{ ev.cumplimiento }}</span>
                    <span v-if="ev.plazo"> &nbsp;|&nbsp; <span class="font-bold">Plazo:</span> {{ formatearFecha(ev.plazo) }}</span>
                </div>

                <div class="text-sm text-surface-600" v-if="ev.comment && ev.comment !== '—'">
                    <span class="font-bold">Comentario:</span> {{ ev.comment }}
                </div>
            </div>
        </div>

        <template #footer>
            <Button label="Cerrar" @click="eventsDialog.visible = false" class="!px-4 !py-2 !rounded-lg" />
        </template>
    </Dialog>
</template>

<script setup>
import utils from '@/utils/utils';
import utilsSla from '@/utils/flujosla.js';

import { defineProps, defineEmits, ref, onMounted, reactive } from 'vue';
import { useRouter } from 'vue-router';

import solicitudesApi from '../services/SolicitudServices';

const reglasIndex = ref({});
const excluirFinesDeSemana = ref(true);

const props = defineProps({
    history: { type: Boolean, default: false },
    tableId: String,
    processList: { type: Array, default: () => [] },
    listEstadosFlujo: { type: Array, default: () => [] },
    loading: Boolean,

    // paginación controlada por el padre
    rows: { type: Number, default: 10 },
    first: { type: Number, default: 0 },
    totalRecords: { type: Number, default: 0 },

    // orden
    sortField: { type: [String, null], default: null },
    sortOrder: { type: [Number, null], default: null },

    // filtros (los mantiene el padre)
    filters: { type: Object, default: () => ({}) }
});

onMounted(async () => {
    reglasIndex.value = utilsSla.buildRulesIndex(props.listEstadosFlujo);
});

const emit = defineEmits(['lazy-load', 'clear-filters']);
const router = useRouter();

function onLazy(e) {
    // Reemitimos al padre todo lo necesario para recalcular: page/rows/sort/filtros
    emit('lazy-load', {
        first: e.first ?? props.first ?? 0,
        rows: e.rows ?? props.rows ?? 10,
        sortField: e.sortField ?? props.sortField ?? 'id',
        sortOrder: e.sortOrder ?? props.sortOrder ?? 1,
        filters: props.filters
    });
}

function editRequest(data) {
    const baseRoute = {
        name: 'registro-gasto',
        params: {
            tipo: props.tableId === 'reembolsables' ? 'gasto-cliente' : 'gasto-interno',
            id: data.id
        }
    };

    router.push({
        ...baseRoute,
        query: {
            from: 'resumen-solicitudes',
            tab: props.history ? '1' : '0'
        }
    });
}

function getFlowState(row) {
    return utilsSla.getFlowStateDisplay(row);
}

function colPlazoEstado(row) {
    const due = utilsSla.computePlazoDate(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
    return utilsSla.formatDMYHM(due);
}

function colCumplimientoClass(row) {
    return utilsSla.cumplimientoClass(colCumplimientoEstado(row));
}

function colCumplimientoEstado(row) {
    return utilsSla.computeCumplimiento(row, reglasIndex.value, { skipWeekends: excluirFinesDeSemana.value });
}

function getFlowStateDisplay(row) {
    // 1) Si viene el evento “actual” y tiene flow_state NO vacío → úsalo
    const direct = row?.ExpenseRequestEvent?.flow_state;
    if (typeof direct === 'string' && direct.trim().length > 0) {
        return direct.trim();
    }

    // 2) Si no hay evento actual, toma el PRIMER elemento de ExpenseRequestEvents
    //    y usa su flow_state si NO está vacío
    const events = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
    if (events.length > 0) {
        const first = events[0]?.flow_state ?? '';
        return first && first.trim().length > 0 ? first.trim() : 'En edición';
    }

    // 3) Si nada cumple, devuelve "En edición"
    return 'En edición';
}

/**
 * Abre el diálogo y carga (si hace falta) la imagen del proceso
 * Se asume que cada fila tiene: data.container_id y data.instance_id (ajústalo a tus campos reales)
 */
// ====== IMAGEN DEL PROCESO ======
const imageCache = new Map(); // `${containerId}:${instanceId}` => { dataUri, contentType }
const svgImgEl = ref(null);

const dialog = reactive({
    visible: false,
    loading: false,
    dataUri: '',
    contentType: '',
    containerId: '',
    instanceId: '',
    zoom: 1
});

function zoomIn() {
    dialog.zoom = Math.min(dialog.zoom + 0.1, 4);
}
function zoomOut() {
    dialog.zoom = Math.max(dialog.zoom - 0.1, 0.2);
}
function zoomReset() {
    dialog.zoom = 1;
}

function abrirNuevaPestana() {
    if (!dialog.dataUri) return;
    // abre el SVG embebido en una nueva pestaña
    const win = window.open();
    if (win) {
        win.document.write(`<iframe src="${dialog.dataUri}" frameborder="0" style="width:100%;height:100%"></iframe>`);
    }
}

function descargarSVG() {
    if (!dialog.dataUri) return;
    downloadDataUri(`proceso_${dialog.instanceId}.svg`, dialog.dataUri);
}

async function descargarPNG() {
    try {
        const url = await svgDataUriToPngBlobUrl(dialog.dataUri);
        downloadUrl(url, `proceso_${dialog.instanceId}.png`);
        URL.revokeObjectURL(url);
    } catch (e) {
        console.error('No se pudo convertir a PNG', e);
    }
}

// helpers descarga
function downloadDataUri(filename, dataUri) {
    const a = document.createElement('a');
    a.href = dataUri;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
}
function downloadUrl(objectUrl, filename) {
    const a = document.createElement('a');
    a.href = objectUrl;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
}

/**
 * Convierte un data:image/svg+xml;base64,... a PNG (Blob URL) usando canvas
 */
async function svgDataUriToPngBlobUrl(svgDataUri, targetWidth = 1600) {
    // crea una imagen a partir del dataUri
    const img = await loadImage(svgDataUri);

    // calcular tamaños manteniendo proporción
    const ratio = img.naturalWidth ? img.naturalHeight / img.naturalWidth : 1;
    const width = targetWidth;
    const height = Math.round(width * ratio);

    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    ctx.drawImage(img, 0, 0, width, height);

    // a blob
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png', 0.92));
    return URL.createObjectURL(blob);
}
function loadImage(src) {
    return new Promise((resolve, reject) => {
        const img = new Image();
        // IMPORTANTE: permitir data URI
        img.onload = () => resolve(img);
        img.onerror = reject;
        img.src = src;
    });
}

/**
 * Abre el diálogo y carga la imagen (usa tu servicio .image que ya devuelve { dataUri, contentType })
 * Ajusta los nombres reales de tus campos:
 *   row.container_id / row.containerId
 *   row.instance_id  / row.instanceId
 */
async function verDiagrama(row) {
    const containerId = row.jbpm_container_id;
    const instanceId = row.jbpm_process_id;

    if (!containerId || !instanceId) {
        console.error('Faltan containerId/instanceId en la fila');
        return;
    }

    dialog.visible = true;
    dialog.loading = true;
    dialog.dataUri = '';
    dialog.contentType = '';
    dialog.containerId = containerId;
    dialog.instanceId = instanceId;
    dialog.zoom = 1;

    const cacheKey = `${containerId}:${instanceId}`;
    if (imageCache.has(cacheKey)) {
        const { dataUri, contentType } = imageCache.get(cacheKey);
        dialog.dataUri = dataUri;
        dialog.contentType = contentType;
        dialog.loading = false;
        return;
    }

    try {
        const { dataUri, contentType } = await solicitudesApi.image(containerId, instanceId);
        // ya viene correcto: image/svg+xml + data:image/svg+xml;base64,...
        //imageCache.set(cacheKey, { dataUri, contentType });
        dialog.dataUri = dataUri;
        dialog.contentType = contentType;
    } catch (e) {
        console.error('Error cargando imagen', e);
    } finally {
        dialog.loading = false;
    }
}

//EVENTOS
const eventsDialog = reactive({
    visible: false,
    row: null
});
const processedEvents = ref([]);

function openEvents(row) {
    eventsDialog.row = row;
    const lista = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];

    // “Procesadas”: action_event === 'completed' o tiene end_date
    const filtradas = lista.filter((e) => e?.action_event === 'completed' || !!e?.end_date);

    // Orden: más recientes primero por created_date
    filtradas.sort((a, b) => new Date(b.created_date) - new Date(a.created_date));

    processedEvents.value = filtradas.map((e) => ({
        id: e.id,
        taskName: e.task_name || '(sin nombre)',
        comment: e.comment || '—',
        user: e?.usuario_asignado?.nombre_completo || e?.usuario_asignado?.username || `User #${e?.usuario_asignado_id}`,
        group: e?.group?.nombre || '',
        status: e.action_event || 'completed',
        start: e.start_date || e.created_date,
        end: e.end_date || null,
        created: e.created_date,
        cumplimiento: e.compliance_status || '',
        plazo: e.deadline_status || ''
    }));

    eventsDialog.visible = true;
}

function isCompleted(ev) {
    return ev?.status === 'completed' || !!ev?.end;
}

function statusLabel(ev) {
    // Muestra el action_event si existe; si no, “en curso”/“creado”
    if (ev?.status) return ev.status;
    return ev?.end ? 'completed' : 'observed';
}

/** Severidad para <Tag>: success (verde), warn (amarillo), danger (rojo), info (azul) */
function statusSeverity(ev) {
    const s = (ev?.status || '').toLowerCase();
    const vencido = (ev?.cumplimiento || '').toLowerCase().includes('vencido');

    if (vencido) return 'danger'; // rojo por plazo vencido
    if (s === 'completed') return 'success'; // verde
    if (s === 'observed') return 'warn'; // amarillo para observed
    if (s === 'rejected') return 'danger'; // rojo
    if (s === 'cancelled' || s === 'canceled') return 'danger';
    if (['in_progress', 'started', 'claimed', 'created', 'pending', ''].includes(s)) return 'info'; // azul

    return 'info';
}

/** Borde lateral para la tarjeta: verde si completed, amarillo si no, rojo si vencido */
function evBorderClass(ev) {
    const sev = statusSeverity(ev);
    if (sev === 'danger') return 'border-red-300';
    if (sev === 'success') return 'border-green-300';
    if (sev === 'warn') return 'border-amber-300';
    return 'border-blue-400';
}

function formatearFecha(fechaRaw) {
    const fecha = new Date(fechaRaw);
    const y = String(fecha.getFullYear());
    const m = String(fecha.getMonth() + 1).padStart(2, '0');
    const d = String(fecha.getDate()).padStart(2, '0');
    const hh = String(fecha.getHours()).padStart(2, '0');
    const mm = String(fecha.getMinutes()).padStart(2, '0');
    return `${d}/${m}/${y} ${hh}:${mm}`;
}
</script>

<style scoped>
/* ... tus estilos ... */

/* contenedor con scroll */
.svg-scroll-wrapper {
    position: relative;
    width: 100%;
    height: 70vh;
    overflow: auto;
    /* obligatorio para que el contenido no se “salga” */
    background: #fafafa;
    border: 1px solid #eee;
    border-radius: 12px;
    padding: 16px;
    z-index: 0;
    /* por debajo del header */
}

.svg-img {
    display: block;
    max-width: none;
    /* importante: que el width % se respete */
}

/* dale prioridad a los botones del header del diálogo */
.p-dialog-header,
.p-dialog-header .p-dialog-header-actions {
    position: relative;
    z-index: 10;
}

.events-scroll {
    max-height: 60vh; /* hace el contenido scrolleable */
    overflow-y: auto;
}
</style>
