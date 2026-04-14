// src/modules/reports/composables/useReporteDialogos.js
import { reactive, ref } from 'vue';
import { useToast } from 'primevue/usetoast';
import { ReporteGeneralRepository } from '../repositories/ReporteGeneralRepository';

export function useReporteDialogos() {
    const toast = useToast();

    const imageCache = new Map();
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
        const win = window.open();
        if (win) win.document.write(`<iframe src="${dialog.dataUri}" frameborder="0" style="width:100%;height:100%"></iframe>`);
    }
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
    function loadImage(src) {
        return new Promise((resolve, reject) => {
            const img = new Image();
            img.onload = () => resolve(img);
            img.onerror = reject;
            img.src = src;
        });
    }
    async function svgDataUriToPngBlobUrl(svgDataUri, targetWidth = 1600) {
        const img = await loadImage(svgDataUri);
        const ratio = img.naturalWidth ? img.naturalHeight / img.naturalWidth : 1;
        const width = targetWidth;
        const height = Math.round(width * ratio);
        const canvas = document.createElement('canvas');
        canvas.width = width;
        canvas.height = height;
        const ctx = canvas.getContext('2d');
        ctx.drawImage(img, 0, 0, width, height);
        const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png', 0.92));
        return URL.createObjectURL(blob);
    }
    function descargarSVG() {
        if (dialog.dataUri) downloadDataUri(`proceso_${dialog.instanceId}.svg`, dialog.dataUri);
    }
    async function descargarPNG() {
        try {
            const url = await svgDataUriToPngBlobUrl(dialog.dataUri);
            downloadUrl(url, `proceso_${dialog.instanceId}.png`);
            URL.revokeObjectURL(url);
        } catch (e) {
            console.error('No se pudo convertir a PNG', e);
            toast.add({ severity: 'warn', summary: 'Atención', detail: 'No se pudo exportar a PNG', life: 4000 });
        }
    }

    async function verDiagrama(row) {
        const containerId = row.jbpm_container_id;
        const instanceId = row.jbpm_process_id;
        if (!containerId || !instanceId) return;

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
            const { dataUri, contentType } = await ReporteGeneralRepository.getProcessImage(containerId, instanceId);
            dialog.dataUri = dataUri;
            dialog.contentType = contentType;
            imageCache.set(cacheKey, { dataUri, contentType });
        } catch (e) {
            console.error('Error cargando imagen', e);
            toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar el diagrama', life: 4000 });
        } finally {
            dialog.loading = false;
        }
    }

    // Eventos procesados
    const eventsDialog = reactive({ visible: false, row: null });
    const processedEvents = ref([]);

    function openEvents(row) {
        eventsDialog.row = row;
        const lista = Array.isArray(row?.ExpenseRequestEvents) ? row.ExpenseRequestEvents : [];
        const filtradas = lista.filter((e) => e?.action_event === 'completed' || !!e?.end_date);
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

    function statusLabel(ev) {
        if (ev?.status) return ev.status;
        return ev?.end ? 'completed' : 'observed';
    }
    function statusSeverity(ev) {
        const s = (ev?.status || '').toLowerCase();
        const vencido = (ev?.cumplimiento || '').toLowerCase().includes('vencido');
        if (vencido) return 'danger';
        if (s === 'completed') return 'success';
        if (s === 'observed') return 'warn';
        if (s === 'rejected') return 'danger';
        if (s === 'cancelled' || s === 'canceled') return 'danger';
        if (['in_progress', 'started', 'claimed', 'created', 'pending', ''].includes(s)) return 'info';
        return 'info';
    }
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

    return {
        dialog,
        verDiagrama,
        zoomIn,
        zoomOut,
        zoomReset,
        abrirNuevaPestana,
        descargarSVG,
        descargarPNG,
        eventsDialog,
        processedEvents,
        openEvents,
        statusLabel,
        statusSeverity,
        evBorderClass,
        formatearFecha
    };
}
