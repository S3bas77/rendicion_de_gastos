<!-- modules/gastos/components/RendicionGastoDetalleForm.vue -->
<template>
    <div class="w-full">
        <!-- Toolbar -->
        <div class="flex justify-end gap-2 mb-3">
            <!-- Crear registro: Limpiar + Guardar -->
            <Button
                v-if="!isEditingRegistro"
                label="Limpiar"
                icon="pi pi-eraser"
                severity="secondary"
                outlined
                @click="clearForm"
                class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
            />

            <!-- Cancelar -->
            <Button
                v-if="isStandalone"
                type="button"
                label="Cancelar"
                icon="pi pi-times"
                severity="secondary"
                outlined
                @click="cancelar"
                class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
            />

            <!-- Editar registro: Eliminar -->
            <Button
                v-if="isEditingRegistro"
                type="button"
                label="Eliminar"
                icon="pi pi-trash"
                severity="danger"
                outlined
                :disabled="deleting || attachmentsState.uploading || props.readonly"
                @click.stop="onDelete"
            />

            <!-- Guardar -->
            <Button
                label="Guardar"
                icon="pi pi-save"
                severity="primary"
                class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                @click="submitForm"
                :disabled="attachmentsState.uploading || attachmentsState.hasErrors || props.readonly"
            />
        </div>

        <!-- Form principal -->
        <Form
            ref="formRef"
            v-slot="$form"
            :resolver="resolver"
            :initialValues="initialValues"
            @submit="onFormSubmit"
            class="grid grid-cols-12 gap-4"
        >
            <div class="grid grid-cols-12 gap-3 col-span-12 md:col-span-6">
                <!-- Tipo Respaldo -->
                <label class="col-span-12">Tipo Respaldo</label>
                <div class="col-span-12">
                    <Select
                        name="respaldo_tipo"
                        v-model="form.respaldo_tipo"
                        :options="tipoRespaldoOptions"
                        optionLabel="name"
                        optionValue="code"
                        placeholder="Seleccione tipo de respaldo"
                        class="w-full"
                    />
                </div>

                <!-- Fecha de Gasto (input date nativo) -->
                <label class="col-span-12">Fecha de Gasto</label>
                <div class="col-span-12">
                    <input type="date" class="p-inputtext p-component w-full" name="respaldo_fecha" v-model="form.respaldo_fecha" />
                </div>

                <!-- Concepto -->
                <label class="col-span-12">Concepto</label>
                <div class="col-span-12">
                    <InputText
                        name="respaldo_concepto"
                        v-model="form.respaldo_concepto"
                        placeholder="Describa el concepto del gasto"
                        class="w-full"
                        maxlength="1000"
                    />
                </div>

                <!-- Proveedor -->
                <label class="col-span-12">Proveedor</label>
                <div class="col-span-12">
                    <div class="flex gap-1 items-start">
                        <AutoComplete
                            v-model="proveedorSelected"
                            :suggestions="filteredProveedores"
                            optionLabel="__display"
                            optionValue="id"
                            placeholder="Escriba el nombre o NIT del proveedor…"
                            class="w-full"
                            :class="{ 'p-invalid': submitted && !form.proveedor_id }"
                            @complete="searchProveedor"
                            @item-select="onSelectProveedor"
                            @clear="onClearProveedor"
                            dropdown
                            showClear
                        />
                        <Button
                            variant="outlined"
                            icon="pi pi-plus"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg shadow [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="openAddProveedor()"
                            v-tooltip="'Añadir nuevo proveedor'"
                            :disabled="props.readonly"
                        />
                    </div>
                    <small v-if="submitted && !form.proveedor_id" class="p-error"> Selecciona el proveedor </small>
                </div>

                <!-- NIT del proveedor -->
                <label class="col-span-12" v-if="proveedorSelected && form.respaldo_tipo == 'con-factura'"> NIT del Proveedor </label>
                <div class="col-span-12" v-if="proveedorSelected && form.respaldo_tipo == 'con-factura'">
                    <InputText v-model="form.respaldo_nit" class="w-full" :readonly="true" :disabled="true" />
                </div>

                <!-- Número de Factura -->
                <label class="col-span-12" v-if="form.respaldo_tipo == 'con-factura'">Número de Factura</label>
                <div class="col-span-12" v-if="form.respaldo_tipo == 'con-factura'">
                    <InputText
                        name="respaldo_numero_factura"
                        v-model="form.respaldo_numero_factura"
                        placeholder="Ingrese número de factura"
                        class="w-full"
                        maxlength="50"
                    />
                </div>

                <!-- Número de Recibo -->
                <label class="col-span-12" v-if="form.respaldo_tipo == 'sin-factura'">Número de Recibo</label>
                <div class="col-span-12" v-if="form.respaldo_tipo == 'sin-factura'">
                    <InputText
                        name="respaldo_numero_recibo"
                        v-model="form.respaldo_numero_recibo"
                        placeholder="Ingrese número de recibo"
                        class="w-full"
                        maxlength="50"
                    />
                </div>

                <!-- Número de Transacción -->
                <label class="col-span-12" v-if="form.respaldo_tipo == 'deposito-transferencia'"> Número de Transacción </label>
                <div class="col-span-12" v-if="form.respaldo_tipo == 'deposito-transferencia'">
                    <InputText
                        name="respaldo_numero_transaccion"
                        v-model="form.respaldo_numero_transaccion"
                        placeholder="Ingrese número de transacción"
                        class="w-full"
                        maxlength="50"
                    />
                </div>

                <!-- Importe -->
                <label class="col-span-12">Importe</label>
                <div class="col-span-12">
                    <InputGroup class="w-full">
                        <InputGroupAddon>{{ currencyPrefix }}</InputGroupAddon>
                        <InputNumber
                            ref="amountRef"
                            name="respaldo_importe"
                            v-model="form.respaldo_importe"
                            :useGrouping="false"
                            :allowEmpty="false"
                            :minFractionDigits="2"
                            :maxFractionDigits="2"
                            :min="0"
                            :max="9999999999999.99"
                            :step="0.01"
                            inputClass="w-full"
                            class="flex-1 w-full"
                            @input="selectAllIfZero"
                            @focus="selectAll"
                        />
                    </InputGroup>
                </div>

                <!-- Observaciones -->
                <label class="col-span-12">Observaciones</label>
                <div class="col-span-12">
                    <Textarea
                        name="respaldo_observacion"
                        v-model="form.respaldo_observacion"
                        placeholder="Ingrese observaciones"
                        class="w-full"
                        rows="3"
                        autoResize
                        maxlength="1000"
                    />
                </div>
            </div>

            <!-- Adjuntos -->
            <div class="col-span-12 md:col-span-6 border-gray-100 rounded-lg border">
                <AdjuntosSolicitud
                    ref="adjuntosRef"
                    :tituloAdjunto="'Adjuntos de Respaldo'"
                    :idSolicitud="isEditingRegistro ? (form.id ?? null) : null"
                    requestType="Rendiciones"
                    @state="onAttachmentsState"
                    :readonly="props.readonly"
                />
            </div>
        </Form>

        <!-- Modal Proveedor -->
        <ProveedorDialog
            v-model:visible="showProveedorDlg"
            :editId="proveedorDlgEditId"
            :title="proveedorDlgTitle"
            :presetNit="proveedorPresetNit"
            :businesUnit="unitBuisnessID"
            @saved="onProveedorSaved"
        />

        <ConfirmDialog :group="confirmGroup" />
    </div>
</template>

<script setup lang="ts">
import { reactive, ref, computed, watch, onMounted, nextTick, toRaw, getCurrentInstance } from 'vue';
// @ts-ignore
import { useRouter } from 'vue-router';
// @ts-ignore
import { useRoute } from 'vue-router';

import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import { useConfirm } from 'primevue/useconfirm';
import ConfirmDialog from 'primevue/confirmdialog';
// @ts-ignore
import Globals from '@/utils/globales';
// @ts-ignore
import supplierService from '@/modules/sap/services/SupplierService';
// @ts-ignore
import rendicionService from '@/modules/gastos/services/RendicionServices';
import ProveedorDialog from '@/modules/gastos/components/ProveedorFormDialog.vue';
import AdjuntosSolicitud from '@/modules/gastos/components/InformacionGastoAdjuntos.vue';
// @ts-ignore
import Utils from '@/utils/utils';

const vm = getCurrentInstance();
const confirmGroup = `detalle-delete-${vm?.uid ?? Math.random().toString(36).slice(2)}`;
import { useForm } from 'vee-validate';

const route = useRoute();
const confirmOpen = ref(false);

const confirm = useConfirm();
const toast = useToast();
const router = useRouter();
const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
const submitted = ref(false);

const props = withDefaults(
    defineProps<{
        editMode?: boolean;
        proveedores?: { id: string | number; label: string }[];
        currencyCode?: string;
        initialData?: any;
        detalleId?: number | null;

        /** Modo embebido en Editar Solicitud */
        contextMode?: 'standalone' | 'edit-solicitud';
        /** ID cabecera de rendición requerido en edit-solicitud */
        rendicionCabeceraId?: number | null;
        readonly?: boolean;
    }>(),
    {
        contextMode: 'standalone',
        rendicionCabeceraId: null
    }
);

const emit = defineEmits<{
    (e: 'save', payload: any): void;
    (e: 'delete-request'): void;
    (e: 'deleted', payload: { id: number }): void;
    (e: 'close-standalone-drawer'): void;
    (e: 'refresh-detalles'): void;
}>();

/* ===== Adjuntos state ===== */
const adjuntosRef = ref<InstanceType<typeof AdjuntosSolicitud> | null>(null);
const attachmentsState = ref<{ hasErrors: boolean; pending: number; uploading: boolean }>({
    hasErrors: false,
    pending: 0,
    uploading: false
});
function onAttachmentsState(v: { hasErrors: boolean; pending: number; uploading: boolean }) {
    attachmentsState.value = v;
}

/* ===== Utils ===== */
const toNum = (v: any) => {
    if (v === '' || v === null || typeof v === 'undefined') return 0;
    if (typeof v === 'number') return isFinite(v) ? v : 0;
    const s = String(v).replace(/\./g, '').replace(',', '.');
    const n = Number(s.replace(/[^\d.-]/g, ''));
    return isFinite(n) ? n : 0;
};

/**
 * Convierte lo que venga (string fecha, Date, etc.) a string "YYYY-MM-DD"
 * para usarlo en <input type="date">
 */
const toDateInputValue = (v: any): string => {
    if (!v) return '';
    const d = v instanceof Date ? v : new Date(v);
    if (isNaN(d.getTime())) return '';
    const year = d.getFullYear();
    const month = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${year}-${month}-${day}`;
};

/**
 * Convierte a Date para validación y para generar ISO
 */
const toDate = (v: any): Date | null => {
    if (!v) return null;
    if (v instanceof Date) return isNaN(v.getTime()) ? null : v;

    if (typeof v === 'string') {
        // esperamos "YYYY-MM-DD" del input date
        const d = new Date(v + 'T00:00:00');
        return isNaN(d.getTime()) ? null : d;
    }

    const d = new Date(v);
    return isNaN(d.getTime()) ? null : d;
};

/**
 * Lo que se manda al backend: igual que antes, toISOString()
 */
const toISO = (v: any) => {
    if (!v) return undefined;
    const d = toDate(v);
    return d ? d.toISOString() : undefined;
};

/* ===== Validación ===== */
const schema = z.object({
    respaldo_tipo: z.string().min(1, 'Selecciona el tipo de respaldo'),
    respaldo_fecha: z.preprocess((v) => toDate(v), z.date({ required_error: 'Selecciona la fecha' })),
    respaldo_concepto: z.string().min(1, { message: 'El concepto es requerido.' }).default(''),
    proveedor_id: z
        .union([z.string(), z.number()])
        .refine((v) => v !== undefined && v !== null && String(v).length > 0, 'Selecciona el proveedor'),
    respaldo_importe: z.preprocess(toNum, z.number().gt(0, 'El importe debe ser mayor a 0'))
});

const fullSchema = computed(() =>
    schema.superRefine((_val, ctx) => {
        if (attachmentsState.value.uploading) {
            ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: 'Hay cargas de adjuntos en curso. Espera a que finalicen.',
                path: ['_attachments']
            });
        }
        if (attachmentsState.value.hasErrors) {
            ctx.addIssue({
                code: z.ZodIssueCode.custom,
                message: 'Corrige los errores de adjuntos antes de continuar.',
                path: ['_attachments']
            });
        }
    }));

const resolver = computed(() => zodResolver(fullSchema.value));

/* ===== Estado UI ===== */
const formRef = ref();
const initialValues = ref<any>({});
const tipoRespaldoOptions = Globals.tipoGastoRendicionOptions;
const currencyPrefix = computed(() => (props.currencyCode || 'Bs') + ' ');

/* ===== Form model ===== */
const form = reactive({
    id: null as number | null,
    proveedor_id: null as number | null,
    proveedor: null as any,
    respaldo_tipo: '' as string,
    // siempre guardamos "YYYY-MM-DD" para el input date
    respaldo_fecha: '' as string,
    respaldo_concepto: '' as string,

    respaldo_nit: '' as string,
    respaldo_razon_social: '' as string,

    respaldo_numero_factura: '' as string,
    respaldo_numero_recibo: '' as string,
    respaldo_numero_transaccion: '' as string,
    respaldo_importe: 0 as number,
    respaldo_observacion: '' as string,
    categoria_id: null as number | null,
    gasto_subcategoria_id: null as number | null,
    impuesto: null as string | null,
    doc_fisico: null as string | null,
    nit: '' as string,
    parent_tipo: '' as string
});

const amountRef = ref<any>(null);
function selectAll() {
    const el = amountRef.value?.$el?.querySelector('input') as HTMLInputElement | null;
    if (!el) return;
    nextTick(() => el.select());
}
function selectAllIfZero() {
    const inputEl = amountRef.value?.$el?.querySelector('input') as HTMLInputElement | null;
    if (!inputEl) return;

    const rawValue = inputEl.value.replace(/[.,]/g, '');
    if (rawValue === '0' || rawValue === '000' || rawValue === '') {
        setTimeout(() => inputEl.select(), 0);
    }
}

/* ===== Derivados ===== */
const isEditingRegistro = computed(() => !!props.detalleId);
const isStandalone = computed(
    () => props.contextMode === 'standalone' || (!props.rendicionCabeceraId && !props.initialData?.request_number)
);

/* ===== Cache meta original ===== */
const originalStatus = ref<string | null>(null);
const originalUserCreated = ref<string | null>(null);
const originalDateCreated = ref<string | null>(null);
const originalProveedorId = ref<number | null>(null);

/* ===== Proveedores ===== */
const showProveedorDlg = ref(false);
const proveedorDlgEditId = ref<number | null>(null);
const proveedorDlgTitle = ref<string>('Nuevo Proveedor');
const proveedorPresetNit = ref<string>('');
const unitBuisnessID = ref<string>('');
const proveedoresAll = ref<any[]>([]);
const filteredProveedores = ref<any[]>([]);
const proveedorSelected = ref<any | null>(null);
const isHydrating = ref(false);

async function loadProveedores() {
    const list = await supplierService.getAll();
    const norm = (v: any) => {
        const s = String(v ?? '').trim();
        return s.toLowerCase() === 'null' || s.toLowerCase() === 'undefined' ? '' : s;
    };
    proveedoresAll.value = (Array.isArray(list) ? list : []).map((p: any) => {
        const name = norm(p?.supplier_name);
        const nit = norm(p?.identification_number);
        return { ...p, supplier_name: name, identification_number: nit, __display: `${name}` };
    });
    if (form.proveedor_id) {
        const found = proveedoresAll.value.find((p) => p.id === form.proveedor_id);
        if (found) proveedorSelected.value = found;
    }
}
function searchProveedor(event: any) {
    const q = (event.query || '').trim().toLowerCase();
    filteredProveedores.value = q
        ? proveedoresAll.value.filter(
              (p) => (p.supplier_name || '').toLowerCase().includes(q) || (p.identification_number || '').toLowerCase().includes(q)
          )
        : [...proveedoresAll.value];
}
function onSelectProveedor(arg: any) {
    const p = arg?.value ?? arg;
    if (!p) return;

    form.proveedor_id = p.id ?? null;
    form.respaldo_nit = p.identification_number || '';
    form.respaldo_razon_social = p.supplier_name || '';
}
function onClearProveedor() {
    proveedorSelected.value = null;
    form.proveedor_id = null;
    form.respaldo_nit = '';
    form.respaldo_razon_social = '';
    filteredProveedores.value = [];
}
function openAddProveedor() {
    unitBuisnessID.value = user.employee.business_unit_id
    proveedorPresetNit.value = '';
    proveedorDlgEditId.value = null;
    proveedorDlgTitle.value = 'Nuevo Proveedor';
    showProveedorDlg.value = true;
}
async function onProveedorSaved(created: any) {
    await loadProveedores();
    const found = proveedoresAll.value.find((p) => p.id === created.id) || created;
    onSelectProveedor(found);
    filteredProveedores.value = [];
}

/* ===== Hidratar ===== */
function hydrateFromInitial(data: any) {
    if (!data) return;
    isHydrating.value = true;

    // 1) Tomamos la fecha real que venga del detalle
    const rawFecha = data.respaldo_fecha ?? data.fecha ?? data.RespaldoFecha ?? null;

    form.id = data.id ?? null;
    form.proveedor_id = data.proveedor_id ?? data.proveedor?.id ?? null;
    form.proveedor = data.proveedor ?? null;
    form.respaldo_tipo = data.respaldo_tipo ?? '';

    // 2) Convertimos esa fecha al formato YYYY-MM-DD para el <input type="date">
    form.respaldo_fecha = toDateInputValue(rawFecha || new Date());

    form.respaldo_nit = data.respaldo_nit ?? '';
    form.respaldo_razon_social = data.respaldo_razon_social ?? '';

    form.respaldo_concepto = data.respaldo_concepto ?? '';
    form.respaldo_numero_factura = data.respaldo_numero_factura ?? '';
    form.respaldo_numero_recibo = data.respaldo_numero_recibo ?? '';
    form.respaldo_numero_transaccion = data.respaldo_numero_transaccion ?? '';
    form.respaldo_importe = toNum(data.respaldo_importe ?? 0);
    form.respaldo_observacion = data.respaldo_observacion ?? '';
    form.categoria_id = data.categoria_id ?? null;
    form.gasto_subcategoria_id = data.gasto_subcategoria_id ?? data.subcategoria_id ?? null;
    form.impuesto = data.impuesto ?? null;
    form.doc_fisico = data.doc_fisico ?? null;
    form.parent_tipo = data.parent_tipo ?? (route.query.parentTipo as string) ?? null;

    originalStatus.value = data.status ?? null;
    originalUserCreated.value = data.user_created ?? null;
    originalDateCreated.value = data.date_created ? new Date(data.date_created).toISOString() : null;
    originalProveedorId.value = data.proveedor_id ?? data.proveedor?.id ?? null;

    nextTick(() => {
        formRef.value?.setValues?.({ ...toRaw(form) });
        isHydrating.value = false;
    });
}

watch(
    () => props.initialData,
    (n) => n && hydrateFromInitial(n),
    { immediate: true }
);

onMounted(async () => {
    await loadProveedores();

    if (!isStandalone.value) {
        await ensureCabeceraIdIfNeeded();
    }

    if (props.detalleId) {
        const response = await rendicionService.getDetalleById(props.detalleId);
        const data = response?.data?.data ?? response?.data ?? response;
        hydrateFromInitial(data);
        nextTick(() => formRef.value?.setValues?.({ ...toRaw(form) }));
    }

    initialValues.value = { ...toRaw(form) };
});

/* ===== Guardar ===== */
function submitForm() {
    submitted.value = true;
    formRef.value?.submit();
}

async function onFormSubmit({ valid }: { valid: boolean }) {
    if (!form.proveedor_id) {
        toast.add({
            severity: 'error',
            summary: 'Validación de datos',
            detail: 'Debe seleccionar un proveedor',
            life: 5000
        });
        return;
    }

    if (!valid) return;

    if (form.respaldo_tipo === 'con-factura' && !form.respaldo_numero_factura) {
        toast.add({
            severity: 'error',
            summary: 'Validación de datos',
            detail: 'Debe ingresar el número de Factura',
            life: 5000
        });
        return;
    }

    if (form.respaldo_tipo === 'con-factura' && !form.respaldo_nit) {
        toast.add({
            severity: 'warn',
            summary: 'Validacion',
            detail: 'El proveedor seleccionado no tiene NIT, puede comunicarse con un administrador para añadir el dato o añadir un nuevo proveedor.',
            life: 5000
        });
        return;
    }

    if (attachmentsState.value.uploading || attachmentsState.value.hasErrors) {
        const detalle = attachmentsState.value.uploading ? 'Hay cargas de adjuntos en curso.' : 'Hay errores en adjuntos.';
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: detalle, life: 5000 });
        return;
    }

    const ok = await adjuntosRef.value?.revalidate?.();
    if (!ok) {
        toast.add({
            severity: 'warn',
            summary: 'Adjuntos',
            detail: 'Resuelve los adjuntos antes de guardar.',
            life: 4500
        });
        return;
    }

    await saveOrUpdate();
}

const deleting = ref(false);

async function onDelete() {
    if (props.readonly) return;
    if (!isEditingRegistro.value || !props.detalleId) return;
    if (deleting.value || confirmOpen.value) return;

    confirmOpen.value = true;

    confirm.require({
        group: confirmGroup,
        header: 'Confirmar eliminación',
        message: '¿Eliminar este detalle definitivamente? Esta acción es irreversible.',
        icon: 'pi pi-exclamation-triangle',
        rejectLabel: 'No, cancelar',
        acceptLabel: 'Sí, eliminar',
        rejectClass: 'p-button-text',
        acceptClass: 'p-button-danger',
        blockScroll: true,
        async accept() {
            try {
                deleting.value = true;
                await rendicionService.deleteDetalle(props.detalleId!);
                emit('deleted', { id: props.detalleId as number });
                toast.add({
                    severity: 'success',
                    summary: 'Eliminado',
                    detail: 'Detalle eliminado correctamente.',
                    life: 3500
                });

                if (props.contextMode !== 'edit-solicitud') {
                    router.push({
                        name: 'rendicion',
                        params: {
                            tipo: route.query.parentTipo as string,
                            tab: '1'
                        }
                    });
                }
            } catch (e: any) {
                toast.add({
                    severity: 'error',
                    summary: 'Error',
                    detail: e?.message || 'No se pudo eliminar',
                    life: 5000
                });
            } finally {
                deleting.value = false;
                confirmOpen.value = false;
                confirm.close();
            }
        },
        reject() {
            confirmOpen.value = false;
            confirm.close();
        }
    });
}

const cabeceraId = ref<number | null>(props.rendicionCabeceraId ?? null);

async function ensureCabeceraIdIfNeeded() {
    if (props.contextMode !== 'edit-solicitud' || cabeceraId.value) return;

    const requestNumber = props.initialData?.request_number;
    if (!requestNumber) {
        console.warn('[RendicionGastoDetalleForm] No hay request_number para generar cabecera');
        return;
    }

    try {
        const defaults = {
            moneda_id: props.initialData?.moneda_id ?? null,
            solicitante_id: props.initialData?.solicitante_id ?? user?.id ?? null
        };

        const cab = await rendicionService.ensureCabeceraForRequest(requestNumber, defaults);
        const newId = cab?.id ?? cab?.data?.id ?? null;

        if (newId) {
            cabeceraId.value = newId;
            toast.add({
                severity: 'success',
                summary: 'Rendición',
                detail: 'Cabecera preparada.',
                life: 2200
            });
        } else {
            console.warn('[RendicionGastoDetalleForm] ensureCabeceraForRequest no devolvió id');
        }
    } catch (e: any) {
        toast.add({
            severity: 'error',
            summary: 'Rendición',
            detail: e?.message || 'No se pudo preparar la cabecera de rendición',
            life: 4500
        });
    }
}

async function saveOrUpdate() {
    try {
        if (!form.proveedor_id && form.proveedor && form.proveedor.id) {
            form.proveedor_id = form.proveedor.id;
        }
        const nowISO = new Date().toISOString();
        const raw = toRaw(form);

        const effectiveProveedorId = form.proveedor_id ?? proveedorSelected.value?.id ?? originalProveedorId.value ?? null;

        const base: any = {
            proveedor_id: effectiveProveedorId,
            respaldo_tipo: raw.respaldo_tipo || undefined,
            respaldo_fecha: toISO(raw.respaldo_fecha),

            respaldo_nit: raw.respaldo_nit || undefined,
            respaldo_razon_social: raw.respaldo_razon_social || undefined,

            respaldo_concepto: raw.respaldo_concepto || undefined,
            respaldo_numero_factura: raw.respaldo_numero_factura || undefined,
            respaldo_numero_recibo: raw.respaldo_numero_recibo || undefined,
            respaldo_numero_transaccion: raw.respaldo_numero_transaccion || undefined,
            respaldo_importe: toNum(raw.respaldo_importe || 0),
            respaldo_observacion: raw.respaldo_observacion || undefined,
            categoria_id: raw.categoria_id ?? undefined,
            gasto_subcategoria_id: raw.gasto_subcategoria_id ?? undefined,
            impuesto: raw.impuesto ?? undefined,
            doc_fisico: raw.doc_fisico ?? undefined,
            parent_tipo: props.detalleId ? (raw.parent_tipo ?? form.parent_tipo ?? null) : (route.query.parentTipo as string) || null
        };

        if (props.contextMode === 'edit-solicitud') {
            base.rendicion_cabecera_id = props.rendicionCabeceraId ?? null;
        }

        if (!props.detalleId) {
            base.proveedor_id = raw.proveedor_id ?? null;
        } else if (raw.proveedor_id && raw.proveedor_id !== originalProveedorId.value) {
            base.proveedor_id = raw.proveedor_id;
        }

        const payload: any = props.detalleId
            ? {
                  ...base,
                  status: originalStatus.value || 'A',
                  user_created: originalUserCreated.value || user?.username || 'system',
                  date_created: originalDateCreated.value || nowISO,
                  user_updated: user?.username || 'system',
                  date_updated: nowISO
              }
            : {
                  ...base,
                  status: 'A',
                  user_created: user?.username || 'system',
                  date_created: nowISO
              };

        Object.keys(payload).forEach(
            (k) => payload[k as keyof typeof payload] === undefined && delete payload[k as keyof typeof payload]
        );

        if (props.detalleId) {
            const upRes = await adjuntosRef.value?.flushUploads(props.detalleId);
            if (upRes && upRes.failed > 0) {
                toast.add({
                    severity: 'warn',
                    summary: 'Adjuntos',
                    detail: `Algunos adjuntos fallaron (${upRes.failed}).`,
                    life: 5500
                });
                return;
            }

            const result = await rendicionService.updateDetalle(props.detalleId, payload);

            const proveedorObj =
                (effectiveProveedorId ? proveedoresAll.value.find((p) => p.id === effectiveProveedorId) || null : null) ||
                form.proveedor ||
                proveedorSelected.value ||
                null;

            const updated = {
                ...(result?.data?.data ?? result?.data ?? result ?? {}),
                id: props.detalleId,
                parent_tipo: payload.parent_tipo ?? form.parent_tipo,
                respaldo_fecha: payload.respaldo_fecha ?? form.respaldo_fecha,

                respaldo_nit: payload.identification_number ?? form.respaldo_nit,
                respaldo_razon_social: payload.respaldo_razon_social ?? form.respaldo_razon_social,

                respaldo_concepto: payload.respaldo_concepto ?? form.respaldo_concepto,
                gasto_subcategoria_id: payload.gasto_subcategoria_id ?? form.gasto_subcategoria_id,
                respaldo_numero_factura: payload.respaldo_numero_factura ?? form.respaldo_numero_factura,
                respaldo_numero_recibo: payload.respaldo_numero_recibo ?? form.respaldo_numero_recibo,
                respaldo_numero_transaccion: payload.respaldo_numero_transaccion ?? form.respaldo_numero_transaccion,
                respaldo_importe: payload.respaldo_importe ?? form.respaldo_importe,
                respaldo_observacion: payload.respaldo_observacion ?? form.respaldo_observacion,
                proveedor_id: effectiveProveedorId,
                proveedor: proveedorObj,
                categoria_id: payload.categoria_id ?? form.categoria_id,
                impuesto: payload.impuesto ?? form.impuesto,
                doc_fisico: payload.doc_fisico ?? form.doc_fisico,
                respaldo_tipo: payload.respaldo_tipo ?? form.respaldo_tipo,
                status: payload.status ?? originalStatus.value,
                user_created: payload.user_created ?? originalUserCreated.value,
                date_created: payload.date_created ?? originalDateCreated.value
            };

            toast.add({
                severity: 'success',
                summary: 'Éxito',
                detail: 'Detalle actualizado correctamente',
                life: 4000
            });
            emit('save', updated);
            emit('refresh-detalles');

            if (isStandalone.value) {
                router.push({
                    name: 'rendicion',
                    params: {
                        tipo: route.query.parentTipo as string,
                        tab: '1'
                    }
                });
            }
            return;
        }

        if (!isStandalone.value) {
            if (!cabeceraId.value) {
                await ensureCabeceraIdIfNeeded();
                if (!cabeceraId.value) {
                    toast.add({
                        severity: 'warn',
                        summary: 'Rendición',
                        detail: 'No se pudo determinar la cabecera de rendición.',
                        life: 4000
                    });
                    return;
                }
            }
            payload.rendicion_cabecera_id = cabeceraId.value;
        } else {
            delete (payload as any).rendicion_cabecera_id;
            delete (payload as any).rendicion_cabezera_id;
        }

        const result = await rendicionService.createDetalle(payload);
        const newId = result?.data?.id ?? result?.id ?? result?.data?.data?.id;
        if (!newId) throw new Error('No se pudo obtener el ID del respaldo creado.');

        const upRes = await adjuntosRef.value?.flushUploads(newId);
        if (upRes && upRes.failed > 0) {
            toast.add({
                severity: 'warn',
                summary: 'Adjuntos',
                detail: `Detalle creado, pero ${upRes.failed} adjunto(s) fallaron.`,
                life: 4500
            });
        }

        toast.add({
            severity: 'success',
            summary: 'Éxito',
            detail: 'Operación exitosa.',
            life: 4000
        });
        emit('save', { id: newId, ...payload });

        if (isStandalone.value) {
            router.push({
                name: 'rendicion',
                params: {
                    tipo: route.query.parentTipo as string,
                    tab: '1'
                }
            });
        }

        clearForm();
        onClearProveedor();
    } catch (e: any) {
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: e?.message || 'Error al guardar',
            life: 5000
        });
    }
}

/* ===== Misc ===== */
function cancelar() {
    emit('close-standalone-drawer');
    router.push({
        name: 'rendicion',
        params: {
            tipo: route.query.parentTipo as string,
            tab: '1'
        }
    });
}

function clearForm() {
    form.respaldo_tipo = '';
    form.respaldo_fecha = toDateInputValue(new Date());
    form.respaldo_nit = '';
    form.respaldo_razon_social = '';

    form.respaldo_concepto = '';
    form.proveedor_id = null;
    form.proveedor = null;
    form.respaldo_numero_factura = '';
    form.respaldo_numero_recibo = '';
    form.respaldo_numero_transaccion = '';
    form.respaldo_importe = 0;
    form.respaldo_observacion = '';
    form.categoria_id = null;
    form.impuesto = null;
    form.doc_fisico = null;

    adjuntosRef.value?.resetAttachments?.({ keepServer: isEditingRegistro.value });

    attachmentsState.value = { hasErrors: false, pending: 0, uploading: false };
    formRef.value?.reset?.();
}

initialValues.value = { ...toRaw(form), respaldo_fecha: form.respaldo_fecha };
</script>
