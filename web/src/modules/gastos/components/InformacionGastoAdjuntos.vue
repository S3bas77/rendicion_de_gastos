<template>
    <div class="bg-white rounded-xl p-4">
        <div class="flex items-center justify-between mb-3">
            <h4 class="text-lg font-semibold !text-gray-600">{{ props.tituloAdjunto ?? 'Adjuntos' }}</h4>

            <div class="flex flex-col items-end gap-1 text-right">
                <div class="text-xs text-surface-500">
                    {{ limitsHintComputed }}
                </div>
                <div class="flex items-center gap-2 !w-full">
                    <Button
                        label="Agregar"
                        outlined
                        severity="contrast"
                        icon="pi pi-upload"
                        @click="openPicker"
                        class="!w-full !px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                        :disabled="isUploading || !limits.loaded || !canAddMore || props.readonly"
                    />
                    <input
                        ref="fileInput"
                        type="file"
                        class="hidden"
                        multiple
                        accept=".pdf,.png,.jpg,.jpeg,.doc,.docx,.xls,.xlsx"
                        @change="onPickFiles"
                        :disabled="props.readonly"
                    />
                </div>
            </div>
        </div>

        <!-- COLA PENDIENTE -->
        <div v-if="pendingList.length" class="mb-3">
            <h6 class="text-sm font-semibold mb-1 text-gray-500">Pendientes (se subirán al guardar/enviar)</h6>
            <ul class="divide-y">
                <li v-for="p in pendingList" :key="p.id" class="py-2 flex items-center justify-between gap-3">
                    <div class="min-w-0 flex-1">
                        <div class="text-sm font-medium truncate">{{ p.file.name }}</div>
                        <div class="text-xs text-surface-400">
                            {{ humanSize(p.file.size) }}
                            <span v-if="p.status === 'uploading'" class="text-sky-600"> • Subiendo…</span>
                            <span v-if="p.status === 'invalid' || p.status === 'failed'" class="text-red-500"> • {{ p.reason }} </span>
                        </div>
                    </div>
                    <div class="flex items-center gap-2">
                        <!-- Reintentar o eliminar solo si no es readonly -->
                        <Button
                            v-if="canEdit && (p.status === 'invalid' || p.status === 'failed')"
                            size="small"
                            icon="pi pi-refresh"
                            @click="retryItem(p.id)"
                            :disabled="isUploading || props.readonly"
                            v-tooltip.top="'Reintentar'"
                        />
                        <Button
                            v-if="canEdit"
                            size="small"
                            icon="pi pi-times"
                            severity="danger"
                            variant="outlined"
                            @click="removePending(p.id)"
                            :disabled="props.readonly"
                            v-tooltip.top="'Quitar de la lista'"
                        />
                    </div>
                </li>
            </ul>

            <div class="text-xs text-surface-500 mt-1">
                Total: {{ pendingList.length }} archivo(s) • {{ humanSize(totalPendingSize) }}
            </div>
        </div>

        <!-- PROGRESO GLOBAL -->
        <div v-if="flushFlag" class="text-sm text-surface-500 mb-2">Subiendo… {{ progress.current }} / {{ progress.total }}</div>

        <!-- LISTA DESDE BD -->
        <div v-if="items.length === 0 && pendingList.length === 0" class="text-surface-400 text-sm">Sin adjuntos</div>

        <ul v-else class="divide-y">
            <li v-for="a in items" :key="a.id" class="py-2 flex items-center justify-between gap-3">
                <div class="min-w-0 flex-1">
                    <div class="text-sm font-medium truncate">{{ a.file_name }}</div>
                    <div class="text-xs text-surface-400">{{ humanSize(a.size_bytes) }} • {{ a.content_type }}</div>
                </div>
                <div class="flex gap-2">
                    <!-- Ver archivo siempre disponible -->
                    <Button size="small" icon="pi pi-eye" @click="view(a)" />
                    <Button size="small" icon="pi pi-download" @click="download(a)" />
                    <!-- Eliminar solo si no es readonly -->
                    <Button
                        v-if="canEdit"
                        size="small"
                        icon="pi pi-trash"
                        severity="danger"
                        variant="outlined"
                        :disabled="deletingId === a.id || props.readonly"
                        @click="confirmDelete(a)"
                        v-tooltip.top="'Eliminar adjunto'"
                    />
                </div>
            </li>
        </ul>
    </div>

    <!-- MODAL DE PREVISUALIZACIÓN -->
    <Dialog
        v-model:visible="preview.visible"
        modal
        :dismissableMask="true"
        :closable="true"
        :style="{ width: '90vw', maxWidth: '1100px', height: '86vh' }"
        :breakpoints="{ '1200px': '90vw', '768px': '98vw' }"
        :header="preview.name || 'Vista previa'"
        :contentStyle="{ padding: '0', overflow: 'hidden', height: 'calc(86vh - 3.25rem - 3.5rem)' }"
        @hide="closePreview"
    >
        <!-- Vista previa según tipo de archivo -->
        <div class="w-full h-full">
            <!-- DOCX -->
            <div v-if="isWord(preview.contentType, preview.name)" class="w-full h-full">
                <VueOfficeDocx :src="preview.url" style="width: 100%; height: 100%" @error="onDocxError" />
            </div>
            <!-- EXCEL -->
            <div v-else-if="isExcel(preview.contentType, preview.name)" class="w-full h-full">
                <VueOfficeExcel :src="preview.url" style="width: 100%; height: 100%" @error="onExcelError" />
            </div>
            <!-- Imágenes -->
            <div v-else-if="isImage(preview.contentType)" class="w-full h-full flex items-center justify-center">
                <img :src="preview.url" alt="preview" class="max-h-full max-w-full object-contain rounded-lg" />
            </div>
            <!-- PDF -->
            <div v-else-if="isPdf(preview.contentType)" class="w-full h-full">
                <iframe
                    :src="preview.url"
                    class="w-full h-full"
                    style="border: none; border-radius: 0.75rem"
                    allow="fullscreen"
                ></iframe>
            </div>
            <!-- Texto plano / JSON / XML -->
            <div v-else-if="isText(preview.contentType)" class="w-full h-full">
                <iframe :src="preview.url" class="w-full h-full" style="border: none; border-radius: 0.75rem"></iframe>
            </div>
            <!-- Desconocido -->
            <div v-else class="p-4 text-sm text-surface-600 h-full flex flex-col items-start justify-center">
                <p class="mb-3">No hay una vista previa disponible para este tipo de archivo.</p>
            </div>
        </div>

        <template #footer>
            <div class="flex items-center justify-between w-full gap-3 py-3 px-3 border-t border-surface-200">
                <span class="text-xs text-surface-500 truncate">{{ preview.contentType }}</span>
                <div class="flex gap-3">
                    <Button label="Descargar" icon="pi pi-download" @click="download(currentItem!)" />
                    <Button label="Cerrar" icon="pi pi-times" severity="secondary" @click="preview.visible = false" />
                </div>
            </div>
        </template>
    </Dialog>
    <ConfirmDialog :group="confirmGroup" />
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, computed, watch } from 'vue';
import { useToast } from 'primevue/usetoast';
import Dialog from 'primevue/dialog';
import Button from 'primevue/button';

import VueOfficeDocx from '@vue-office/docx';
import '@vue-office/docx/lib/index.css';
import VueOfficeExcel from '@vue-office/excel';
import '@vue-office/excel/lib/index.css';

import AttachmentsService from '@/modules/gastos/services/AttachmentsService';
import parametrosService from '@/modules/adm/services/ParametrosService';

import { useConfirm } from 'primevue/useconfirm';
import ConfirmDialog from 'primevue/confirmdialog';

const confirm = useConfirm();
const confirmGroup = `attach-del-${Math.random().toString(36).slice(2)}`;
const deletingId = ref<number | null>(null);

function confirmDelete(a: ServerAttachment) {
    if (!currentSolicitudId.value || !canEdit.value) return;

    confirm.require({
        group: confirmGroup,
        header: 'Confirmar eliminación',
        message: `¿Deseas eliminar el archivo "${a.file_name}"? Esta acción no se puede deshacer.`,
        icon: 'pi pi-exclamation-triangle',
        rejectLabel: 'Cancelar',
        acceptLabel: 'Eliminar',
        rejectClass: 'p-button-text',
        acceptClass: 'p-button-danger',
        blockScroll: true,
        async accept() {
            try {
                deletingId.value = a.id;
                await del(a); // usa tu lógica actual de borrado
                toast.add({ severity: 'success', summary: 'Adjuntos', detail: 'Archivo eliminado.', life: 3000 });
            } catch (e: any) {
                // del(a) ya muestra toast de error; este catch es por si lanzas
            } finally {
                deletingId.value = null;
            }
        }
    });
}

type ServerAttachment = {
    id: number;
    file_name: string;
    size_bytes: number;
    content_type: string;
};

type PendingStatus = 'pending' | 'uploading' | 'failed' | 'invalid';
type PendingItem = {
    id: string;
    file: File;
    status: PendingStatus;
    reason?: string;
};

const props = withDefaults(
    defineProps<{
        tituloAdjunto?: string;
        idSolicitud: number | null;
        requestType: string;
        /** Texto opcional (si llega, se usa tal cual) */
        limitsHint?: string;
        readonly?: boolean;
    }>(),
    { readonly: false }
);

const canEdit = computed(() => !props.readonly);

const emit = defineEmits<{
    (e: 'state', v: { hasErrors: boolean; pending: number; uploading: boolean }): void;
}>();

const toast = useToast();

const fileInput = ref<HTMLInputElement | null>(null);
const items = ref<ServerAttachment[]>([]); // Adjuntos en BD
const pending = ref<PendingItem[]>([]); // Cola local (sin subir)
const flushFlag = ref(false); // Progreso global de flushUploads
const progress = ref({ current: 0, total: 0 });
const currentItem = ref<ServerAttachment | null>(null);

// ID EFECTIVO (única fuente de verdad dentro del componente)
const currentSolicitudId = ref<number | null>(null);

const preview = ref<{ visible: boolean; url: string; name: string; contentType: string }>({
    visible: false,
    url: '',
    name: '',
    contentType: ''
});
const objectUrlToRevoke = ref<string | null>(null);

// ====== LÍMITES (con defaults) ======
const limits = ref<{
    allowedMime: Set<string>;
    maxSizeMB: number;
    maxFilesPerRequest: number;
    loaded: boolean;
}>({
    allowedMime: new Set(['application/pdf', 'image/png', 'image/jpeg']),
    maxSizeMB: 10,
    maxFilesPerRequest: 10,
    loaded: false
});

// hint sin tipos MIME
const limitsHintComputed = computed(() => {
    if (props.limitsHint && props.limitsHint.trim()) return props.limitsHint;
    if (!limits.value.loaded) return 'Cargando límites de adjuntos…';
    const mb = limits.value.maxSizeMB;
    const maxF = limits.value.maxFilesPerRequest;
    return `Máx. ${mb} MB • Máx. ${maxF} archivos`;
});

// === Derivados y estado de validación global ===
const pendingList = computed(() => pending.value);
const totalPendingSize = computed(() => pending.value.reduce((acc, p) => acc + (p.file?.size || 0), 0));
const uploadingCount = computed(() => pending.value.filter((p) => p.status === 'uploading').length);
const invalidCount = computed(() => pending.value.filter((p) => p.status === 'invalid').length);
const failedCount = computed(() => pending.value.filter((p) => p.status === 'failed').length);
const isUploading = computed(() => flushFlag.value || uploadingCount.value > 0);
const hasErrors = computed(() => invalidCount.value > 0 || failedCount.value > 0);

// ¿Se puede agregar más (según máximo global)?
const canAddMore = computed(() => {
    if (!limits.value.loaded) return false;
    if (!canEdit.value) return false;
    return items.value.length + pending.value.length < limits.value.maxFilesPerRequest; // límite por solicitud
});

// Emite estado al padre en caliente
function computeAndEmitState() {
    emit('state', { hasErrors: hasErrors.value, pending: pending.value.length, uploading: isUploading.value });
}
watch(
    [hasErrors, () => pending.value.length, isUploading, () => items.value.length, () => limits.value.maxFilesPerRequest],
    computeAndEmitState,
    { immediate: true }
);
watch(
    () => props.readonly,
    (ro) => {
        if (ro) {
            // cancela cualquier flujo de subida pendiente en UI
            flushFlag.value = false;
            progress.value = { current: 0, total: 0 };
            pending.value = [];
            computeAndEmitState();
        }
    },
    { immediate: true }
);
// ====== CARGA DE LÍMITES DESDE BACKEND ======
async function loadAttachmentLimits() {
    try {
        const [mimes, maxSize, maxCount] = await Promise.all([
            parametrosService.getByCode('attachments_allowed_mime_types'),
            parametrosService.getByCode('attachments_max_size_mb'),
            parametrosService.getByCode('attachments_max_files_per_request')
        ]);

        const mimeCsv = (mimes?.valor ?? 'application/pdf,image/png,image/jpeg').toString();
        const mimeArr = mimeCsv
            .split(',')
            .map((s: string) => s.trim().toLowerCase())
            .filter(Boolean);
        const sizeMB = parseInt(maxSize?.valor ?? '10', 10);
        const countMax = parseInt(maxCount?.valor ?? '10', 10);

        limits.value.allowedMime = new Set(mimeArr.length ? mimeArr : ['application/pdf', 'image/png', 'image/jpeg']);
        limits.value.maxSizeMB = Number.isFinite(sizeMB) && sizeMB > 0 ? sizeMB : 10;
        limits.value.maxFilesPerRequest = Number.isFinite(countMax) && countMax > 0 ? countMax : 10;
        limits.value.loaded = true;
    } catch {
        limits.value.loaded = true; // defaults
        toast.add({
            severity: 'warn',
            summary: 'Adjuntos',
            detail: 'No se pudieron cargar los límites desde backend. Se usarán valores por defecto.',
            life: 4500
        });
    }
}

// ===== Utils =====
function guessMimeByExt(name: string): string | null {
    const n = (name || '').toLowerCase();
    if (n.endsWith('.pdf')) return 'application/pdf';
    if (n.endsWith('.png')) return 'image/png';
    if (n.endsWith('.jpg') || n.endsWith('.jpeg')) return 'image/jpeg';
    if (n.endsWith('.docx')) return 'application/vnd.openxmlformats-officedocument.wordprocessingml.document';
    if (n.endsWith('.doc')) return 'application/msword';
    if (n.endsWith('.xlsx')) return 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';
    if (n.endsWith('.xls')) return 'application/vnd.ms-excel';
    return null;
}
function normalizeMime(file: File): string {
    return (file.type || guessMimeByExt(file.name) || 'application/octet-stream').toLowerCase();
}
function humanSize(n?: number) {
    if (n == null) return '';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0,
        v = n;
    while (v >= 1024 && i < units.length - 1) {
        v /= 1024;
        i++;
    }
    return `${v.toFixed(1)} ${units[i]}`;
}

/** Valida un File contra los límites cargados. Devuelve null si OK; razón si invalida. */
function validateFileFront(file: File): string | null {
    const mime = normalizeMime(file);
    if (!limits.value.allowedMime.has(mime)) {
        return 'Tipo de archivo no permitido.';
    }
    const maxSizeBytes = limits.value.maxSizeMB * 1024 * 1024;
    if (file.size > maxSizeBytes) {
        return `Supera el tamaño máximo (${humanSize(file.size)} > ${limits.value.maxSizeMB} MB).`;
    }
    return null;
}

async function load() {
    if (!currentSolicitudId.value) return;
    if (!props.requestType) {
        console.warn('⚠️ requestType no enviado en AdjuntosSolicitud');
        return;
    }
    items.value = (await AttachmentsService.list(currentSolicitudId.value, props.requestType)) ?? [];
    computeAndEmitState();
}

function openPicker() {
    if (!canEdit.value) return;
    if (!limits.value.loaded || !canAddMore.value || !props.requestType?.trim()) return;
    fileInput.value?.click();
}

function onPickFiles(e: Event) {
    const input = e.target as HTMLInputElement;
    if (!canEdit.value) {
        input.value = '';
        return;
    }

    const files = Array.from(input.files || []);
    if (files.length === 0) return;

    // Capacidad restante SOLO con lo ya guardado

    const remainingCap = Math.max(limits.value.maxFilesPerRequest - (items.value.length + pending.value.length), 0);

    const accepted: File[] = [];
    const rejected: { name: string; reason: string }[] = [];

    for (const f of files) {
        const reason = validateFileFront(f);
        if (reason) {
            rejected.push({ name: f.name, reason });
            continue;
        }
        if (accepted.length >= remainingCap) {
            rejected.push({
                name: f.name,
                reason: `Se excede el máximo de ${limits.value.maxFilesPerRequest} archivos permitidos.`
            });
            continue;
        }
        accepted.push(f);
    }

    for (const f of accepted) {
        pending.value.push({
            id: crypto?.randomUUID?.() ?? Math.random().toString(36).slice(2),
            file: f,
            status: 'pending'
        });
    }

    if (rejected.length) {
        const list = rejected
            .slice(0, 3)
            .map((r) => `• ${r.name}: ${r.reason}`)
            .join('\n');
        toast.add({
            severity: 'warn',
            summary: 'Archivos rechazados',
            detail: `${list}${rejected.length > 3 ? `\n… y ${rejected.length - 3} más` : ''}`,
            life: 6000
        });
    }

    input.value = '';
    computeAndEmitState();
}

function removePending(id: string) {
    if (!canEdit.value) return;
    const ix = pending.value.findIndex((p) => p.id === id);
    if (ix >= 0) {
        pending.value.splice(ix, 1);
        computeAndEmitState();
    }
}

function retryItem(id: string) {
    if (!canEdit.value) return;
    const it = pending.value.find((p) => p.id === id);
    if (!it) return;
    const reason = validateFileFront(it.file);
    if (reason) {
        it.status = 'invalid';
        it.reason = reason;
    } else {
        it.status = 'pending';
        it.reason = undefined;
    }
    computeAndEmitState();
}

/* Detectores de tipo (solo para preview) */
function isImage(ct: string) {
    return !!ct && ct.startsWith('image/');
}
function isPdf(ct: string) {
    const v = (ct || '').toLowerCase();
    return v === 'application/pdf' || v === 'application/x-pdf';
}
function isText(ct: string) {
    const v = (ct || '').toLowerCase();
    return v.startsWith('text/') || v.includes('json') || v.includes('xml') || v.includes('csv');
}
function isWordByMime(ct: string) {
    const v = (ct || '').toLowerCase();
    return (
        v === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document' ||
        v === 'application/msword' ||
        v === 'application/vnd.ms-word'
    );
}
function isWordByExt(name: string) {
    const n = (name || '').toLowerCase();
    return n.endsWith('.docx') || n.endsWith('.doc');
}
function isWord(ct: string, name: string) {
    return isWordByMime(ct) || isWordByExt(name);
}
function isExcelByMime(ct: string) {
    const v = (ct || '').toLowerCase();
    return (
        v === 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' ||
        v === 'application/vnd.ms-excel' ||
        v === 'application/vnd.ms-excel.sheet.macroenabled.12' ||
        v === 'application/vnd.ms-excel.sheet.binary.macroenabled.12' ||
        v === 'application/vnd.openxmlformats-officedocument.spreadsheetml.template'
    );
}
function isExcelByExt(name: string) {
    const n = (name || '').toLowerCase();
    return n.endsWith('.xlsx') || n.endsWith('.xls') || n.endsWith('.xlsm') || n.endsWith('.xlsb') || n.endsWith('.xltx');
}
function isExcel(ct: string, name: string) {
    return isExcelByMime(ct) || isExcelByExt(name);
}

/* Blob → ObjectURL para docx/xlsx en visor */
async function fetchBlobObjectURL(url: string, filename: string, mimeFallback?: string) {
    const res = await fetch(url, { method: 'GET', mode: 'cors', credentials: 'omit' });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const blob = await res.blob();
    const mime = blob.type || mimeFallback || 'application/octet-stream';
    const file = new File([blob], filename, { type: mime });
    const objUrl = URL.createObjectURL(file);
    if (objectUrlToRevoke.value) URL.revokeObjectURL(objectUrlToRevoke.value);
    objectUrlToRevoke.value = objUrl;
    return objUrl;
}

function closePreview() {
    preview.value = { visible: false, url: '', name: '', contentType: '' };
    if (objectUrlToRevoke.value) {
        URL.revokeObjectURL(objectUrlToRevoke.value);
        objectUrlToRevoke.value = null;
    }
}

function onDocxError(err: unknown) {
    console.warn('DOCX render error:', err);
    toast.add({ severity: 'warn', summary: 'Vista DOCX', detail: 'No se pudo renderizar. Abriendo en pestaña…', life: 3500 });
    if (preview.value.url) window.open(preview.value.url, '_blank');
}
function onExcelError(err: unknown) {
    console.warn('EXCEL render error:', err);
    toast.add({ severity: 'warn', summary: 'Vista Excel', detail: 'No se pudo renderizar. Abriendo en pestaña…', life: 3500 });
    if (preview.value.url) window.open(preview.value.url, '_blank');
}

/** Ver en modal */
async function view(a: ServerAttachment) {
    if (!currentSolicitudId.value) return;
    try {
        const { download_url } = await AttachmentsService.presignGet(currentSolicitudId.value, a.id);
        currentItem.value = a;

        if (isWord(a.content_type || '', a.file_name || '')) {
            const objUrl = await fetchBlobObjectURL(
                download_url,
                a.file_name,
                a.content_type || 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
            );
            preview.value = {
                visible: true,
                url: objUrl,
                name: a.file_name,
                contentType: a.content_type || 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
            };
            return;
        }

        if (isExcel(a.content_type || '', a.file_name || '')) {
            const objUrl = await fetchBlobObjectURL(
                download_url,
                a.file_name,
                a.content_type || 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
            );
            preview.value = {
                visible: true,
                url: objUrl,
                name: a.file_name,
                contentType: a.content_type || 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
            };
            return;
        }

        preview.value = { visible: true, url: download_url, name: a.file_name, contentType: a.content_type || '' };
    } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Ver', detail: messageFromError(err), life: 4000 });
    }
}

function resetAttachments(options?: { keepServer?: boolean }) {
    const keepServer = options?.keepServer ?? true;
    // limpia cola local y estados de progreso
    pending.value = [];
    flushFlag.value = false;
    progress.value = { current: 0, total: 0 };

    // opcional: limpiar lista traída de BD
    if (!keepServer) items.value = [];

    // cierra cualquier preview abierta
    closePreview();

    computeAndEmitState();
}

/** Descarga forzada */
async function forceDownload(url: string, filename: string) {
    const res = await fetch(url, { method: 'GET', mode: 'cors', credentials: 'omit' });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const blob = await res.blob();
    const objUrl = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = objUrl;
    a.download = filename || 'archivo';
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(objUrl);
}

/** Descargar */
async function download(a: ServerAttachment) {
    if (!currentSolicitudId.value) return;
    try {
        const { download_url } = await AttachmentsService.presignGet(currentSolicitudId.value, a.id);
        await forceDownload(download_url, a.file_name);
    } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Descarga', detail: messageFromError(err), life: 4000 });
    }
}

/** Eliminar (BD + S3 lo hará el backend si así está configurado) */
async function del(a: ServerAttachment) {
    if (!currentSolicitudId.value || !canEdit.value) return;
    if (!currentSolicitudId.value) return;
    if (!canEdit.value) return; // no permitir eliminar en solo-lectura
    try {
        await AttachmentsService.remove(currentSolicitudId.value, a.id);
        await load();
    } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Eliminar', detail: messageFromError(err), life: 4000 });
    }
}

/** ---- SUBIDAS (para que el PADRE gatille al guardar/enviar) ---- **/
async function flushOne(p: PendingItem) {
    if (props.readonly) return;
    if (!currentSolicitudId.value) {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: 'Primero guarda la solicitud.', life: 3000 });
        return;
    }
    if (p.status === 'invalid') {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: `${p.file.name}: ${p.reason}`, life: 5000 });
        return;
    }
    if (!props.requestType?.trim()) {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: 'Falta requestType.', life: 3000 });
        return;
    }

    const reason = validateFileFront(p.file);
    if (reason) {
        p.status = 'invalid';
        p.reason = reason;
        computeAndEmitState();
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: `${p.file.name}: ${reason}`, life: 5000 });
        return;
    }

    try {
        p.status = 'uploading';
        computeAndEmitState();

        const file = p.file;
        const solicitudId = currentSolicitudId.value;

        const presign = await AttachmentsService.presignUpload(
            solicitudId,
            file.name,
            normalizeMime(file),
            file.size,
            props.requestType
        );
        await AttachmentsService.putToMinio(presign.upload_url, file, presign.headers);
        await AttachmentsService.confirm(solicitudId, {
            object_key: presign.object_key,
            file_name: file.name,
            content_type: normalizeMime(file),
            size: file.size,
            request_type: props.requestType
        });

        // quitar de pendientes
        const ix = pending.value.findIndex((x) => x.id === p.id);
        if (ix >= 0) pending.value.splice(ix, 1);

        await load();
    } catch (err: any) {
        p.status = 'failed';
        p.reason = messageFromError(err);
    } finally {
        computeAndEmitState();
    }
}

async function flushUploads(newId?: number): Promise<{ succeeded: number; failed: number; errors: string[] }> {
    if (props.readonly) return { succeeded: 0, failed: 0, errors: [] };
    const solicitudId = newId ?? currentSolicitudId.value ?? null;
    const result = { succeeded: 0, failed: 0, errors: [] as string[] };

    if (!solicitudId) {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: 'Primero guarda la solicitud.', life: 3000 });
        return result;
    }
    if (!props.requestType?.trim()) {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: 'Falta requestType.', life: 3000 });
        return result;
    }

    // fija el ID efectivo para siguientes operaciones
    currentSolicitudId.value = solicitudId;

    if (pending.value.length === 0) return result;

    // Cap restante según límite global (no contamos pendientes aquí)
    const remainingCap = Math.max(limits.value.maxFilesPerRequest - items.value.length, 0);
    if (remainingCap === 0) {
        toast.add({
            severity: 'info',
            summary: 'Adjuntos',
            detail: `Ya alcanzaste el máximo (${limits.value.maxFilesPerRequest}) permitido.`,
            life: 4000
        });
        computeAndEmitState();
        return result;
    }

    const candidates = pending.value.slice(0, remainingCap);

    flushFlag.value = true;
    progress.value = { current: 0, total: candidates.length };
    computeAndEmitState();

    for (const p of candidates) {
        if (p.status === 'invalid') {
            result.failed++;
            result.errors.push(`${p.file.name}: ${p.reason || 'Archivo inválido'}`);
            progress.value.current++;
            computeAndEmitState();
            continue;
        }
        const reason = validateFileFront(p.file);
        if (reason) {
            p.status = 'invalid';
            p.reason = reason;
            result.failed++;
            result.errors.push(`${p.file.name}: ${reason}`);
            progress.value.current++;
            computeAndEmitState();
            continue;
        }

        try {
            p.status = 'uploading';
            computeAndEmitState();

            const file = p.file;
            const presign = await AttachmentsService.presignUpload(
                solicitudId,
                file.name,
                normalizeMime(file),
                file.size,
                props.requestType
            );
            await AttachmentsService.putToMinio(presign.upload_url, file, presign.headers);
            await AttachmentsService.confirm(solicitudId, {
                object_key: presign.object_key,
                file_name: file.name,
                content_type: normalizeMime(file),
                size: file.size,
                request_type: props.requestType
            });

            const ix = pending.value.findIndex((x) => x.id === p.id);
            if (ix >= 0) pending.value.splice(ix, 1);

            result.succeeded++;
        } catch (err: any) {
            p.status = 'failed';
            p.reason = messageFromError(err);
            result.failed++;
            result.errors.push(`${p.file.name}: ${p.reason}`);
        } finally {
            progress.value.current++;
            computeAndEmitState();
        }
    }

    await load();
    flushFlag.value = false;
    computeAndEmitState();

    const notUploaded = pending.value.length;
    if (notUploaded > 0) {
        toast.add({
            severity: 'info',
            summary: 'Adjuntos',
            detail: `Se subieron ${result.succeeded} archivo(s). ${notUploaded} queda(n) pendiente(s) por el máximo permitido (${limits.value.maxFilesPerRequest}).`,
            life: 5000
        });
    }

    if (result.failed > 0) {
        toast.add({
            severity: 'warn',
            summary: 'Adjuntos',
            detail: `Algunos archivos fallaron (${result.failed}). Revisa la lista.`,
            life: 5000
        });
    }

    return result;
}

/** ¿Hay issues bloqueantes? */
function hasBlockingIssues(): boolean {
    return hasErrors.value || isUploading.value;
}

/** Revalidación rápida para que el padre consulte "¿estamos OK?" sin subir */
function revalidate(): boolean {
    computeAndEmitState();
    return !hasBlockingIssues();
}

function messageFromError(err: any): string {
    return err?.response?.data?.error || err?.response?.data?.message || err?.message || 'Error al procesar el archivo';
}

defineExpose({ flushUploads, flushOne, hasBlockingIssues, revalidate, resetAttachments });

onMounted(async () => {
    // fija el ID efectivo antes de cargar
    currentSolicitudId.value = props.idSolicitud ?? null;
    await Promise.all([loadAttachmentLimits(), load()]);
});

watch(
    () => props.idSolicitud,
    async (n, o) => {
        if (n && n !== o) {
            currentSolicitudId.value = n;
            await load();
        }
    }
);

onBeforeUnmount(closePreview);
</script>
