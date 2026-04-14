<!-- modules/gastos/views/SolicitudGastoForm.vue -->
<template>
    <div class="grid grid-cols-12 gap-6 pt-6">
        <!-- Header -->
        <div class="col-span-12 xl:col-span-10 2xl:col-span-10 bg-white rounded-xl shadow-sm p-6 sticky top-16 z-20">
            <div class="grid grid-cols-12 gap-6">
                <div
                    class="col-span-12 md:col-span-12 xl:col-span-12 2xl:col-span-4 flex justify-center 2xl:justify-start items-start"
                >
                    <div>
                        <p class="text-xl font-normal text-surface-400">{{ lblTitle }}</p>
                        <p class="text-2xl text-surface-700 mt-1">{{ model.request_number }}</p>
                    </div>
                </div>

                <div class="col-span-12 md:col-span-12 xl:col-span-12 2xl:col-span-8 flex justify-center 2xl:justify-end items-end">
                    <div class="flex space-x-2 items-center gap-2">
                        <Button
                            label="Cancelar"
                            icon="pi pi-times-circle"
                            variant="text"
                            severity="danger"
                            class="!px-4 !py-2 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="cancel"
                        />

                        <Button
                            v-if="showBtn('save') && !isReadonlyMode && !isAdminGroup"
                            :disabled="submitting || attachmentsState.uploading || attachmentsState.hasErrors"
                            :loading="submitting"
                            label="Guardar"
                            icon="pi pi-save"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="submitWithOption('save')"
                        />
                        <!-- NUEVO: Guardar y Enviar -->
                        <Button
                            v-if="!isEditMode && showBtn('saveAndSend') && !isReadonlyMode && !isAdminGroup"
                            :disabled="submitting || attachmentsState.uploading || attachmentsState.hasErrors"
                            :loading="submitting"
                            label="Guardar y Enviar"
                            icon="pi pi-send"
                            severity="primary"
                            class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="submitWithOption('save-and-send')"
                        />
                        <Button
                            v-if="showBtn('anular') && !isReadonlyMode && !isAdminGroup"
                            variant="outlined"
                            label="Anular"
                            icon="pi pi-trash"
                            severity="Danger"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="openDialogAnular(false)"
                        />
                        <Button
                            v-if="showBtn('rechazar') && !isReadonlyMode && !isAdminGroup"
                            :loading="submitting"
                            variant="outlined"
                            label="Rechazar"
                            icon="pi pi-ban"
                            severity="Danger"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="openDialogAnular(false)"
                        />
                        <Button
                            v-if="showBtn('eliminar') && !isReadonlyMode && !isAdminGroup && (statusRequest=='En edición' || isRequestObserve)"
                            :loading="submitting"
                            variant="outlined"
                            label="Eliminar"
                            icon="pi pi-trash"
                            severity="Danger"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="openDialogDelete(false)"
                        />
                        <Button
                            v-if="showBtn('print') && isEditMode && !isAdminGroup"
                            variant="outlined"
                            label="Imprimir"
                            icon="pi pi-print"
                            severity="contrast"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="onImprimir"
                        />
                        <Button
                            v-if="showBtn('reasigned') && !isReadonlyMode && !isAdminGroup"
                            variant="outlined"
                            label="Reasignar"
                            icon="pi pi-user-plus"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="startDelegateRelease('delegated')"
                        />
                        <Button
                            v-if="showBtn('requested') && isEditMode && !isReadonlyMode && !isAdminGroup"
                            :disabled="submitting || attachmentsState.uploading || attachmentsState.hasErrors"
                            :loading="submitting"
                            label="Enviar"
                            icon="pi pi-pen-to-square"
                            severity="primary"
                            class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="submitWithOption('request')"
                        />
                        <Button
                            v-if="showBtn('iniciar') && !isReadonlyMode"
                            label="Iniciar"
                            icon="pi pi-play"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg"
                            @click="startDelegateRelease('started')"
                        />
                        <Button
                            v-if="showBtn('liberar') && !isReadonlyMode"
                            label="Liberar"
                            icon="pi pi-play"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg"
                            @click="startDelegateRelease('released')"
                        />
                        <Button
                            v-if="showBtn('enviar') && !isReadonlyMode"
                            :disabled="submitting || attachmentsState.uploading || attachmentsState.hasErrors"
                            :loading="submitting"
                            label="Enviar"
                            icon="pi pi-send"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg"
                            @click="sendActionRequest"
                        />
                        <Button
                            v-if="showBtn('aprobar') && !isReadonlyMode"
                            :disabled="submitting || attachmentsState.uploading || attachmentsState.hasErrors"
                            :loading="submitting"
                            label="Aprobar"
                            icon="pi pi-pen-to-square"
                            severity="primary"
                            class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="submitWithOption('request')"
                        />
                    </div>
                </div>
            </div>
        </div>

        <!-- Contenido principal -->
        <div class="col-span-12 xl:col-span-10 2xl:col-span-10">
            <div class="w-full !rounded-xl overflow-hidden shadow-sm bg-white">
                <Skeleton v-if="loading && !submitting" width="100%" height="200px" />
                <div v-else-if="errorLoading" class="p-4 text-red-600">
                    Ocurrió un error al cargar el formulario. <br />
                    {{ errorMessage }}
                </div>

                <Form
                    v-else
                    ref="formRef"
                    v-slot="$form"
                    :resolver="resolver"
                    :initialValues="initialValues"
                    @submit="onFormSubmit"
                    class="grid grid-cols-12 pb-10 px-6 pt-6 gap-4"
                >
                    <!-- General -->
                    <div class="col-span-12 md:col-span-12">
                        <InformacionGastosGeneral
                            v-model:model="model"
                            :form="$form"
                            :isEditMode="isEditMode"
                            :readonly="isReadonlyMode"
                            :list-moneda="listMoneda"
                            :payment-type="paymentType"
                            :tipo-gasto-formulario="tipoGastoFormulario"
                            :beneficiarios="allBeneficiarios"
                            :statusId="model.request_status_id"
                            :statusRequest="statusRequest"
                        />
                    </div>

                    <!-- Cliente / Interno -->
                    <div class="col-span-12 md:col-span-12">
                        <InformacionGastoCliente
                            v-if="tipoGastoFormulario == 'gasto-cliente'"
                            :form="$form"
                            :readonly="isReadonlyMode"
                            v-model:model="model"
                            :isEditMode="isEditMode"
                            :idSolicitud="Number(route.params.id) || model.id || null"
                            :statusId="model.request_status_id"
                        />

                        <InformacionGastoInterno
                            v-if="tipoGastoFormulario == 'gasto-interno'"
                            v-model:model="model"
                            :readonly="isReadonlyMode"
                            :form="$form"
                            :isEditMode="isEditMode"
                            :idSolicitud="Number(route.params.id) || model.id || null"
                            :statusId="model.request_status_id"
                        />
                    </div>

                    <!-- Adjuntos -->
                    <div class="col-span-12 md:col-span-12 border-surface-100 border-1 rounded-lg">
                        <AdjuntosSolicitud
                            ref="adjuntosRef"
                            :idSolicitud="isEditMode ? Number(route.params.id) || model.id || null : null"
                            requestType="SolicitudGasto"
                            :readonly="isReadonlyMode || (model as any).request_status_id !== STATUS.EDITING"
                            @state="onAttachmentsState"
                        />
                        <div v-if="($form.errors as any)?._attachments" class="mt-2 text-sm text-orange-600">
                            {{ ($form.errors as any)._attachments }}
                        </div>
                    </div>

                    <div class="col-span-12 md:col-span-12 border-surface-100 border-1 rounded-lg">
                        <DisbursementsMini :expense-request-id="Number(route.params.id) || model.id || null" />
                    </div>
                </Form>

                <Reasigned
                    v-if="isReasigned && isHistory && isLoaded"
                    :group="model.group_id"
                    :user-request-id="model.usuario_asignado_id"
                    :solicitudId="model.id"
                />
            </div>
        </div>

        <!-- Lateral (opcional oculto) -->
        <div class="!hidden col-span-12 xl:col-span-3 2xl:col-span-3 space-y-4"></div>

        <!-- Diálogo Anular -->
        <Dialog v-model:visible="showDialogAnular" modal :style="{ width: '400px' }" header="Confirmación de anulación">
            <div class="text-surface-500 dark:text-surface-400 text-lg m-4">
                ¿Desea anular la solicitud <strong>{{ model.request_number }}</strong
                >? Esta acción es irreversible.
            </div>
            <template #footer>
                <Button label="Cancelar" variant="outlined" severity="secondary" @click="showDialogAnular = false" autofocus />
                <Button label="Anular" icon="pi pi-ban" severity="warning" @click="confirmAnular(true)" />
            </template>
        </Dialog>
        <!-- Delete request dialog -->
        <Dialog v-model:visible="showDialogDelete" modal :style="{ width: '400px' }" header="Confirmación de eliminación">
            <div class="w-full overflow-hidden">
                <div class="text-surface-500 dark:text-surface-400 text-lg m-4">
                    ¿Desea eliminar la solicitud <strong>{{ model.request_number }}</strong
                    >? Esta acción es irreversible.
                </div>
            </div>

            <template #footer>
                <div class="flex sm:flex-row justify-end gap-4">
                    <div class="flex gap-3">
                        <div class="flex flex-column gap-4">
                            <!-- Overlay de carga -->
                            <div v-if="isProcessing" class="fixed inset-0 bg-black/20 flex items-center justify-center z-50">
                                <div class="bg-white p-6 rounded-lg shadow-xl flex flex-col items-center gap-4">
                                    <ProgressSpinner
                                        :style="{ width: '50px', height: '50px' }"
                                        strokeWidth="4"
                                        :class="'text-red-500'"
                                        animationDuration=".8s"
                                    />
                                    <div class="text-center">
                                        <p class="font-semibold">Eliminar</p>
                                        <p class="text-sm text-gray-600">En rogreso. Por favor espere...</p>
                                        <small class="text-gray-500">{{ elapsedTime }}s</small>
                                    </div>
                                </div>
                            </div>

                            <Button
                                label="Cancelar"
                                icon="pi pi-times-circle"
                                variant="text"
                                severity="danger"
                                outlined
                                @click="showDialogDelete = false"
                                class="!px-4 !py-2 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            />

                            <!-- Grupo de acciones principales -->
                            <div class="flex gap-2 flex-1 justify-content-end">
                                <Button
                                    label="Eliminar"
                                    icon="pi pi-ban"
                                    severity="prymary"
                                    @click="confirmDelete()"
                                    :disabled="isProcessing"
                                    class="min-w-[100px]"
                                />
                            </div>
                        </div>
                    </div>
                </div>
            </template>
        </Dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, provide, onMounted, reactive, computed, watch, onUnmounted } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { useRoute, useRouter } from 'vue-router';
import { z } from 'zod';
import { toRaw } from 'vue';
import { useToast } from 'primevue/usetoast';
// @ts-ignore
import requestService from '@/modules/gastos/services/SolicitudServices';
// @ts-ignore
import Solicitud from '@/modules/gastos/models/Solicitud';
// @ts-ignore
import utilsSla from '@/utils/flujosla.js';
import DisbursementsMini from '@/modules/gastos/components/DisbursementsBlock.vue';

import InformacionGastosGeneral from '../components/InformacionGastosGeneral.vue';
import InformacionGastoCliente from '@/modules/gastos/components/InformacionGastoCliente.vue';
import InformacionGastoInterno from '@/modules/gastos/components/InformacionGastoInterno.vue';
import AdjuntosSolicitud from '@/modules/gastos/components/InformacionGastoAdjuntos.vue';
// @ts-ignore
import { getSequence } from '../services/CodeFormServices';
// @ts-ignore
import businessPartnersService from '@/modules/sap/services/BusinessPartnerService';
// @ts-ignore
import parametrosService from '@/modules/adm/services/ParametrosService';
// @ts-ignore
import PaymentTypesService from '@/modules/adm/services/PaymentTypesService';
// @ts-ignore
import CurrencyService from '@/modules/adm/services/CurrencyService';
// @ts-ignore
import Globals from '@/utils/globales';
// @ts-ignore
import { startRequest, updateStatusRequest, updateStatusRequestObserved } from '@/modules/gastos/services/ProcesosService';
// @ts-ignore
import statusRequestService from '@/modules/adm/services/StatusRequestServices';
// @ts-ignore
import reportesService from '@/modules/gastos/services/SolicitudReporteServices';
import { useErrorHandler } from '@/composables/useErrorHandler';
// @ts-ignore
import { validateClientAmount } from '@/modules/gastos/services/ProcesosService';
import { useReadonlyMode } from '@/composables/useReadonlyMode';
import Reasigned from '@/modules/gastos/components/Reasigned.vue';
// @ts-ignore
import Utils from '@/utils/utils';

const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
let isReasigned =Utils.isReasignedGroup(user.usuario_grupo)

const { handleError } = useErrorHandler();

const isEditMode = ref(false);
const toast = useToast();
const route = useRoute();
const router = useRouter();
const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();
const allBeneficiarios = ref<any[]>([]);
const isLoaded = ref(false);

const listMoneda = ref<any[]>([]);
const paymentType = ref<any[]>([]);
const listStatusRequests = ref<any[]>([]);
const listParametros = ref<any[]>([]);

const initialValues = ref<any>({});
const formRef = ref();
const codeMod = 'GG';

const statusRequest = ref<string | null>(null);
const showDialogAnular = ref(false);

const itemSelectedDelete = ref({});
const showDialogDelete = ref(false);

const groupId = 2;
const solicitarExepcion = ref(false);
const isRequestObserve = ref(false);
const isRequestObserveModify = ref(false);
// estado adjuntos
const attachmentsState = ref<{ hasErrors: boolean; pending: number; uploading: boolean }>({
    hasErrors: false,
    pending: 0,
    uploading: false
});
function onAttachmentsState(v: { hasErrors: boolean; pending: number; uploading: boolean }) {
    attachmentsState.value = v;
    formRef.value?.validate?.();
}

// estados y botones
const STATUS_BUTTONS: Record<string, { idEstado: number; buttons: string[] }> = {
    EDITING: { idEstado: 1, buttons: ['cancel', 'save', 'saveAndSend', 'print', 'requested', 'eliminar'] },
    PENDING_APPROVAL: { idEstado: 2, buttons: ['cancel', 'print'] },
    STARTED: { idEstado: 3, buttons: ['print'] },
    PENDING_REPORT: { idEstado: 4, buttons: ['print'] },
    REVIEW_REPORT: { idEstado: 5, buttons: ['print'] },
    PENDING_REIMBURSEMENT: { idEstado: 6, buttons: ['print'] },
    COMPLETED: { idEstado: 7, buttons: ['print'] },
    REJECT: { idEstado: 8, buttons: ['print'] },
    CANCEL: { idEstado: 9, buttons: ['print'] }
};

const model = reactive<Solicitud>(new Solicitud());

// schema
const parentSchema = z.object({
    expense_type: z.string().min(1, 'Seleccionar tipo de gasto')
});

const childSchemas = reactive<{
    informacion: z.ZodObject<any> | null;
    cliente: z.ZodObject<any> | null;
    interno: z.ZodObject<any> | null;
}>({
    informacion: null,
    cliente: null,
    interno: null
});

provide('formSchema:informacion', (schema: z.ZodObject<any> | null) => (childSchemas.informacion = schema));
provide('formSchema:cliente', (schema: z.ZodObject<any> | null) => (childSchemas.cliente = schema));
provide('formSchema:interno', (schema: z.ZodObject<any> | null) => (childSchemas.interno = schema));

const fullSchema = computed(() => {
    let base = parentSchema as z.ZodObject<any>;

    if (childSchemas.informacion instanceof z.ZodObject) base = base.merge(childSchemas.informacion);
    if (childSchemas.cliente instanceof z.ZodObject) base = base.merge(childSchemas.cliente);
    if (childSchemas.interno instanceof z.ZodObject) base = base.merge(childSchemas.interno);

    return base.superRefine((_val, ctx) => {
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
    });
});

const resolver = computed(() => zodResolver(fullSchema.value));
const tipoGastoFormulario = computed(() => String(route.params.tipo ?? ''));
const data = Utils.decodeQuery(route.query.history);
const isHistory = data==='1';
const lblTitle = computed(() =>
    tipoGastoFormulario.value === 'gasto-cliente' ? 'Solicitud Fondos Clientes' : 'Solicitud Fondos Internos');

const adjuntosRef = ref<InstanceType<typeof AdjuntosSolicitud> | null>(null);

const showButtonsSet = computed<Set<string>>(() => {
    const idEstado = (model as any).request_status_id;
    const match = Object.values(STATUS_BUTTONS).find((s) => s.idEstado === idEstado);
    const botones = match?.buttons ?? [];
    return new Set(botones);
});
const showBtn = (name: string) => showButtonsSet.value.has(name);

// reset y carga
function resetModel() {
    Object.assign(model, new Solicitud());

    isEditMode.value = false;
    statusRequest.value = null;
    initialValues.value = {};

    (model as any).id = null;
    (model as any).client_id = null;
    (model as any).project_id = null;
    (model as any).request_status = null;
    (model as any).request_status_id = null;
    (model as any).requesting_client_id = null;
    (model as any).title = '';
    (model as any).description = '';
    (model as any).amount = null;
    (model as any).responsible = '';
    (model as any).responsible_project_id = null;
    (model as any).business_partners_id = null;
    (model as any).bank_account = '';
    (model as any).bank_show = '';
    (model as any).amount = 0;
}

async function reloadAll() {
    loading.value = true;
    errorLoading.value = false;
    resetModel();

    const id = Number(route.params.id);
    try {
        await loadBusinessPartners();
        await loadCurrency();
        await loadPaymentTypes();
        await loadStatusRequests();

        if (id) {
            isEditMode.value = true;
            await loadRequetsById(id);
        } else {
            await loadStatusRequestById(1);
            const diasRendcionSistema = await loadDiasFechaRendicionSistema();
            (model as any).rendition_date = new Date();
            (model as any).register_date = new Date();
            (model as any).rendition_date.setDate((model as any).rendition_date.getDate() + parseInt(diasRendcionSistema));
            (model as any).request_status_id = 1;

            if (user?.employee?.id) (model as any).employee_id = user.employee.id;

            (model as any).owner = user?.username;
            (model as any).asigned_to = user?.username;
            (model as any).usuario_owner_id = user?.id;
            (model as any).usuario_asignado_id = user?.id;
            (model as any).status = 'A';
            (model as any).group_id = groupId;
            (model as any).priority_id = 2;
            (model as any).jbpm_instance_state = Globals.getEstadoNombre(5);

            await loadCodeForm();
            await loadExpenseTypes();

            initializarModel();
            initialValues.value = toRaw(model);
        }
    } catch (e: any) {
        errorLoading.value = true;
        errorMessage.value = e.message;
        handleError(e, 'Error al cargar datos iniciales');
    } finally {
        loading.value = false;
    }
    if(statusRequest.value ==='Pendiente aprobación - RA'){
       isReasigned =false
    }
}

onMounted(reloadAll);

// helpers
type SubmitOption = 'save' | 'request' | 'save-and-send';
const submitOption = ref<SubmitOption>('save');

function submitWithOption(option: SubmitOption) {
    submitOption.value = option;
    formRef.value?.submit();
}
function initializarModel() {
    (model as any).request_type_id = 1;
    (model as any).request_status_id = 1;
    (model as any).amount = 0;
    (model as any).is_exception = false;
    initialValues.value = toRaw(model);
}

// cargas maestras
const loadCodeForm = async () => {
    const business_unit_id = user?.business_unit_id == null ? '1' : user.business_unit_id;
    const requestSequence = await getSequence('S');
    (model as any).request_number = business_unit_id + requestSequence;
};
const loadStatusRequestById = async (id: number) => {
    const estado = listStatusRequests.value.find((item) => item.id === id);
    statusRequest.value = estado ? estado.descripcion : '';
};
const loadStatusRequests = async () => {
    listStatusRequests.value = await statusRequestService.getAll();
};
const loadPaymentTypes = async () => {
    paymentType.value = await PaymentTypesService.getAll();
    (model as any).payment_type_id = paymentType.value[0]?.id;
};

const loadParametros = async (grupo: string) => {
    try {
        const parametros = await parametrosService.getByGroup(grupo);
        return parametros;
    } catch (error) {
        console.error('Error al cargar los parámetros:', error);
        return [];
    }
};

const loadExpenseTypes = async () => {
    (model as any).expense_type =
        tipoGastoFormulario.value === 'gasto-cliente'
            ? Globals.tipoSolicitudGastoOptions[0].code
            : Globals.tipoSolicitudGastoOptions[1].code;
};
const loadDiasFechaRendicionSistema = async () => {
    const response = await parametrosService.getByCode('dias_fecha_rendicion_sistema');
    return response.valor ?? '1';
};
const loadCurrency = async () => {
    listMoneda.value = await CurrencyService.getAll();
    (model as any).currency_type_id = listMoneda.value[0]?.id;
};

// empleados / proveedores
const loadBusinessPartners = async () => {
    const params: any = { pageSize: Globals.maximoPaginado };
    const headers = { 'Content-Type': 'application/json' };

    if (tipoGastoFormulario.value === 'gasto-interno') {
        params.source_table = 'employees';
        if (user?.business_unit_id) {
            params.business_unit_id = user.business_unit_id;
        }
    }

    const response = await businessPartnersService.getViewBusinessParnertsPaginated(params, headers);

    const listaNormalizada = (response.data || []).map((item: any) => {
        const isEmployee = item.source_table === 'employees';

        const nombre = isEmployee ? item.name : item.supplier_name || item.name;
        const codigo = item.sap_code || item.id;

        return {
            ...item,
            label: `${codigo} - ${nombre}`
        };
    });

    allBeneficiarios.value = listaNormalizada;
};

const bloqueados = ['resumen-solicitudes', 'gasto-aprobaciones', 'gasto-desembolso'];

const { isReadonlyMode } = useReadonlyMode();

// imprimir
const onImprimir = async () => {
    try {
        const id = Number(route.params.id);
        await reportesService.openExpenseRequestPdf(id);
    } catch (e: any) {
        const msg = e?.message || 'Error al abrir el PDF';
        toast.add({ severity: 'error', summary: 'Reporte', detail: msg, life: 4000 });
    }
};

// formulario
// formulario
async function onFormSubmit({ valid }: { valid: boolean }) {
    if (!valid) return;

    if (attachmentsState.value.uploading || attachmentsState.value.hasErrors) {
        const detalle = attachmentsState.value.uploading ? 'Hay cargas de adjuntos en curso.' : 'Hay errores en adjuntos.';
        toast.add({
            severity: 'warn',
            summary: 'Adjuntos',
            detail: `${detalle} No se guardó la solicitud.`,
            life: 5000
        });
        return;
    }

    if (submitOption.value === 'save') {
        await handleGuardar(setRedirectOnSave());
        return;
    }

    if (submitOption.value === 'request') {
        // NUEVO: si estoy editando, primero guardo y luego envío
        if (isEditMode.value) {
            const saved = await handleGuardar(false);
            if (!saved) return;
        }

        if (isRequestObserve.value === true) {
            await updatedTaskObserved();
        } else {
            await handleSolicitar();
        }
        return;
    }

    if (submitOption.value === 'save-and-send') {
        await handleGuardarAndEnviar();
        return;
    }
}

function setRedirectOnSave() {
    if (isRequestObserve.value == true) {
        return false;
    }
    return true;
}

const submitting = ref(false);

/**
 * Guardar sin enviar.
 * redirect = true: vuelve al resumen.
 * redirect = false: se queda en el formulario (para "Guardar y Enviar").
 */
async function handleGuardar(redirect = true): Promise<boolean> {
    if (tipoGastoFormulario.value === 'gasto-cliente' && model.is_exception === false) {
        const data = await validateClientAmount(model.client_id, user.employee.id, Number(model.amount));
        if (data?.valid === false) {
            toast.add({
                severity: 'warn',
                summary: 'Gasto',
                detail: 'Para completar esta acción, debe seleccionar la opción Solicitar Excepción',
                life: 5000
            });
            return false;
        }
    }

    const ok = await adjuntosRef.value?.revalidate?.();
    if (!ok) {
        toast.add({
            severity: 'warn',
            summary: 'Adjuntos',
            detail: 'Resuelve los adjuntos antes de guardar. No se realizaron cambios.',
            life: 4500
        });
        return false;
    }

    submitting.value = true;
    try {
        const timestamp = new Date().toISOString();
        const raw = toRaw(model);
        const payload = {
            ...raw,
            ...(!isEditMode.value ? { request_status_id: STATUS.EDITING } : {}),
            ...(isEditMode.value
                ? { user_updated: user?.username || 'system', date_updated: timestamp }
                : { user_created: user?.username || 'system', date_created: timestamp })
        };

        if (isEditMode.value) {
            const requestId = Number(route.params.id) || (model as any).id;
            if (!requestId) throw new Error('ID de solicitud no disponible.');

            const upRes = await adjuntosRef.value?.flushUploads(requestId);
            if (upRes && upRes.failed > 0) {
                toast.add({
                    severity: 'warn',
                    summary: 'Adjuntos',
                    detail: `Algunos adjuntos fallaron (${upRes.failed}). Corrige y vuelve a guardar.`,
                    life: 5500
                });
                return false;
            }

            await requestService.update(payload, requestId);
            toast.add({ severity: 'success', summary: 'Éxito', detail: 'Solicitud actualizada correctamente', life: 4000 });
        } else {
            const res = await requestService.create(payload, codeMod);
            const newId = res?.data?.id ?? res?.id ?? res?.data?.data?.id;
            if (!newId) throw new Error('No se pudo obtener el ID de la solicitud creada.');

            isEditMode.value = true;
            (model as any).id = newId;

            initialValues.value = toRaw(model);

            await router.replace({
                name: route.name as string,
                params: { ...route.params, id: newId },
                query: route.query
            });

            const upRes = await adjuntosRef.value?.flushUploads(newId);
            if (upRes && upRes.failed > 0) {
                toast.add({
                    severity: 'warn',
                    summary: 'Adjuntos',
                    detail: `Solicitud creada, pero ${upRes.failed} adjunto(s) fallaron. Corrige y vuelve a guardar.`,
                    life: 6500
                });
                return false;
            }

            toast.add({ severity: 'success', summary: 'Éxito', detail: 'Solicitud creada correctamente', life: 4000 });
        }

        if (redirect) {
            if (tipoGastoFormulario.value === 'gasto-cliente') {
                router.push({ name: 'resumen-solicitudes' });
            } else {
                router.push({ name: 'resumen-solicitudes', query: { tipogasto: '1' } });
            }
        }

        return true;
    } catch (e) {
        handleError(e, 'Error al guardar');
        return false;
    } finally {
        submitting.value = false;
    }
}

/**
 * Guardar y luego enviar en un solo flujo.
 */
async function handleGuardarAndEnviar() {
    const saved = await handleGuardar(false);
    if (!saved) return;
    await handleSolicitar();
}

async function handleSolicitar() {
    const ok = await adjuntosRef.value?.revalidate?.();
    if (!ok) {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: 'Resuelve los adjuntos antes de enviar.', life: 4500 });
        return;
    }

    submitting.value = true;
    const prevStatus = (model as any).request_status_id;
    const nextStatusId = STATUS.PENDING_APPROVAL;

    try {
        const targetId = Number(route.params.id) || (model as any).id;
        if (!targetId) {
            toast.add({
                severity: 'warn',
                summary: 'Solicitud',
                detail: 'Primero debes guardar la solicitud para poder enviar.',
                life: 4500
            });
            return;
        }

        if (attachmentsState.value.pending > 0) {
            const upRes = await adjuntosRef.value?.flushUploads(targetId);
            if (upRes && upRes.failed > 0) {
                toast.add({
                    severity: 'warn',
                    summary: 'Adjuntos',
                    detail: `Algunos adjuntos fallaron (${upRes.failed}). Corrige y vuelve a enviar.`,
                    life: 5500
                });
                return;
            }
        }

        const requestData = await createRequestBody({ ...toRaw(model) });
        await startRequest(requestData, user.username, 3, nextStatusId);

        (model as any).request_status_id = nextStatusId;
        toast.add({ severity: 'success', summary: 'Solicitud', detail: 'Enviada', life: 3000 });

        if (tipoGastoFormulario.value === 'gasto-cliente') {
            router.push({ name: 'resumen-solicitudes' });
        } else {
            router.push({ name: 'resumen-solicitudes', query: { tipogasto: '1' } });
        }
    } catch (e) {
        (model as any).request_status_id = prevStatus;
        handleError(e, 'Error al enviar');
    } finally {
        submitting.value = false;
    }
}

async function updatedTaskObserved() {
    const ok = await adjuntosRef.value?.revalidate?.();
    if (!ok) {
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: 'Resuelve los adjuntos antes de enviar.', life: 4500 });
        return;
    }

    submitting.value = true;
    const prevStatus = (model as any).request_status_id;
    const nextStatusId = STATUS.PENDING_APPROVAL;

    try {
        const targetId = Number(route.params.id) || (model as any).id;
        if (!targetId) {
            toast.add({
                severity: 'warn',
                summary: 'Solicitud',
                detail: 'Primero debes guardar la solicitud para poder enviar.',
                life: 4500
            });
            return;
        }

        if (attachmentsState.value.pending > 0) {
            const upRes = await adjuntosRef.value?.flushUploads(targetId);
            if (upRes && upRes.failed > 0) {
                toast.add({
                    severity: 'warn',
                    summary: 'Adjuntos',
                    detail: `Algunos adjuntos fallaron (${upRes.failed}). Corrige y vuelve a enviar.`,
                    life: 5500
                });
                return;
            }
        }
        const requestData = await createRequestBody({ ...toRaw(model) });
        await updateStatusRequestObserved(targetId, 'completed', requestData, user.username);

        (model as any).request_status_id = nextStatusId;
        toast.add({ severity: 'success', summary: 'Solicitud', detail: 'Enviada', life: 3000 });

        if (tipoGastoFormulario.value === 'gasto-cliente') {
            router.push({ name: 'resumen-solicitudes' });
        } else {
            router.push({ name: 'resumen-solicitudes', query: { tipogasto: '1' } });
        }
    } catch (e) {
        (model as any).request_status_id = prevStatus;
        handleError(e, 'Error al enviar');
    } finally {
        submitting.value = false;
    }
}
const createRequestBody = async (data: any) => {
    try {
        if (!data || !data.id || !data.request_number || !data.expense_type) {
            throw new Error('Datos incompletos para crear el cuerpo de la solicitud');
        }

        const parametrosMB = await loadParametros('CONFIG_MB');
        if (!parametrosMB) {
            throw new Error('Error al cargar parámetros de CONFIG_MB');
        }

        // Valores seguros aunque no exista data.client
        const clientCfgMoraLimitDays = data.client?.cfg_mora_limit_days ?? 0;
        const clientCfgExpenseLimit = data.client?.cfg_expense_limit ?? 0;

        if (tipoGastoFormulario.value === 'gasto-cliente') {
            const parametrosCLIENTE = await loadParametros('CONFIG_CLIENT');
            if (!parametrosCLIENTE) {
                throw new Error('Error al cargar parámetros de CONFIG_CLIENT');
            }

            return {
                idSolicitud: data.id,
                correlationkey: data.request_number,
                vpTipoGasto: data.expense_type,
                vpMoraCliente: clientCfgMoraLimitDays,
                vpMoraClientePermitido: getValueByCodigo('dias_mora_maxima_cliente', parametrosCLIENTE, 'number') ?? 0,
                vpLimiteGasto: 0, //monto acumulado se calcula en el backend
                vpLimiteGastoCliente: clientCfgExpenseLimit,
                vpMontoAcumSol: 0,
                vpLimiteGastoSol: 0, //calcula en el backend
                vpMontoSolicitado: data.amount,
                vpMontoPermitido: 0,
                vpSolicitaExcepcion: data.is_exception,
                vpFechaPresentacionMinima: false,
                vpFechaPresentacionMaxima: false
            };
        } else {
            const parametrosEMPLOYE = await loadParametros('CONFIG_EMPLOYE');
            if (!parametrosEMPLOYE) {
                throw new Error('Error al cargar parámetros de CONFIG_EMPLOYE');
            }

            return {
                idSolicitud: data.id,
                correlationkey: data.request_number,
                vpTipoGasto: data.expense_type,
                vpMoraCliente: 0,
                vpMoraClientePermitido: 0,
                vpLimiteGasto: 0,
                vpLimiteGastoCliente: 0,
                vpMontoAcumSol: 0,
                vpLimiteGastoSol: 0,
                vpMontoSolicitado: data.amount,
                vpMontoPermitido: 0,
                vpSolicitaExcepcion: false,
                vpFechaPresentacionMinima: false,
                vpFechaPresentacionMaxima: false
            };
        }
    } catch (error: any) {
        console.error('Error al crear el cuerpo de la solicitud:', error.message || error);
        throw error;
    }
};

const getValueByCodigo = (codigo: string, lista: any[], tipo: 'string' | 'number' = 'string') => {
    const item = lista.find((item) => item.codigo === codigo);

    if (item) {
        if (tipo === 'number') {
            const value = Number(item.valor);
            return isNaN(value) ? 0 : value;
        }
        return item.valor;
    }

    return null;
};

async function loadRequetsById(id: number) {
    const response = await requestService.getById(id);
    const data = new Solicitud(response.data?.data ?? response.data ?? response);

    statusRequest.value = utilsSla.getFlowStateDisplay(data);

    if (data.jbpm_instance_state == 'STATE_COMPLETED') {
        statusRequest.value = 'Completado';
    } else if (statusRequest.value == undefined) {
        loadStatusRequestById(1);
    }
    if (data.jbpm_instance_state == 'EDIT' && statusRequest.value == 'Observada') {
        console.log('Es editable');
        isRequestObserve.value = true;
    }
    (data as any).rendition_date = (data as any).rendition_date ? new Date((data as any).rendition_date as any) : null;
    Object.assign(model, data);

    if (!isEditMode.value || initialValues.value?.id !== (data as any).id) {
        initialValues.value = JSON.parse(JSON.stringify(toRaw(model)));
    }
    isLoaded.value = true;
}

const cancel = async () => {
    const fromRaw = route.query.from ?? '';
    const tabRaw = route.query.tab ?? '0';

    const from = Array.isArray(fromRaw) ? String(fromRaw[0]) : String(fromRaw);
    const tab = Array.isArray(tabRaw) ? String(tabRaw[0]) : String(tabRaw);

    const routeMap: Record<string, { name: string; query?: Record<string, string> }> = {
        'resumen-solicitudes': { name: 'resumen-solicitudes', query: { tab } },
        'gasto-aprobaciones': { name: 'gasto-aprobaciones', query: { tab } },
        'gasto-desembolso': {
            name: 'gasto-desembolso',
            query: { tab }
        }
    };

    const destino = routeMap[from as keyof typeof routeMap] ?? {
        name: 'resumen-solicitudes',
        query: { tab: '0' }
    };

    router.push(destino);
};

function openDialogAnular(_soft: boolean) {
    showDialogAnular.value = true;
}
function openDialogDelete(item: any) {
    if (model.id==null){
        toast.add({
            severity: 'info',
            summary: 'Solicitud',
            detail: 'Primero debes crear una solicitud para poder eliminar.',
            life: 4500
        });
    }else{
          itemSelectedDelete.value = item;
    showDialogDelete.value = true;
    }
}

async function confirmAnular(_soft: boolean) {}

watch(
    () => route.fullPath,
    () => {
        if (submitting.value) return;
        reloadAll();
    }
);

const STATUS = {
    EDITING: 1,
    PENDING_APPROVAL: 2,
    STARTED: 3,
    PENDING_REPORT: 4,
    REVIEW_REPORT: 5,
    PENDING_REIMBURSEMENT: 6,
    COMPLETED: 7,
    REJECT: 8,
    CANCEL: 9
} as const;

type StatusId = (typeof STATUS)[keyof typeof STATUS];

async function doTransition(nextStatusId: StatusId, okMessage = 'Acción realizada') {
    const targetId = Number(route.params.id) || (model as any).id;

    if (!targetId) {
        toast.add({
            severity: 'warn',
            summary: 'Solicitud',
            detail: 'Primero debes guardar la solicitud para poder continuar.',
            life: 4500
        });
        return;
    }

    if (attachmentsState.value.uploading || attachmentsState.value.hasErrors) {
        const detalle = attachmentsState.value.uploading ? 'Hay cargas de adjuntos en curso.' : 'Hay errores en adjuntos.';
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: detalle, life: 5000 });
        return;
    }

    submitting.value = true;
    const prevStatus = (model as any).request_status_id;

    try {
        if (attachmentsState.value.pending > 0) {
            const upRes = await adjuntosRef.value?.flushUploads(targetId);
            if (upRes && upRes.failed > 0) {
                toast.add({
                    severity: 'warn',
                    summary: 'Adjuntos',
                    detail: `Algunos adjuntos fallaron (${upRes.failed}). Corrige y vuelve a intentar.`,
                    life: 5500
                });
                return;
            }
        }

        const requestData = await createRequestBody({ ...toRaw(model) });
        await startRequest(requestData, user.username, 3, nextStatusId);

        (model as any).request_status_id = nextStatusId;
        toast.add({ severity: 'success', summary: 'Solicitud', detail: okMessage, life: 3000 });

        if (tipoGastoFormulario.value === 'gasto-cliente') {
            router.push({ name: 'resumen-solicitudes' });
        } else {
            router.push({ name: 'resumen-solicitudes', query: { tipogasto: '1' } });
        }
    } catch (e) {
        (model as any).request_status_id = prevStatus;
        handleError(e, 'Error al ejecutar la transición');
    } finally {
        submitting.value = false;
    }
}

type Stage = 'delegated' | 'started' | 'released';
async function startDelegateRelease(stage: Stage) {
    const map: Record<Stage, StatusId> = {
        delegated: STATUS.PENDING_APPROVAL,
        started: STATUS.STARTED,
        released: STATUS.PENDING_REPORT
    };

    const next: StatusId = map[stage] ?? STATUS.PENDING_APPROVAL;
    const msg =
        stage === 'delegated'
            ? 'Solicitud reasignada'
            : stage === 'started'
              ? 'Solicitud iniciada'
              : 'Solicitud liberada para rendición';

    await doTransition(next, msg);
}

async function sendActionRequest() {
    const current = (model as any).request_status_id as StatusId;

    let next: StatusId = STATUS.PENDING_APPROVAL;
    let msg = 'Solicitud enviada';

    if (current === STATUS.PENDING_REPORT) {
        next = STATUS.REVIEW_REPORT;
        msg = 'Rendición enviada a revisión';
    } else if (current === STATUS.REVIEW_REPORT) {
        next = STATUS.PENDING_REIMBURSEMENT;
        msg = 'Rendición enviada para reembolso';
    }

    await doTransition(next, msg);
}

const isProcessing = ref(false);
const currentAction = ref('');
const startTime = ref<number | null>(null);
const elapsedTime = ref(0);
let timer: ReturnType<typeof setInterval> | null = null;

onUnmounted(() => {
    if (timer) clearInterval(timer);
});
async function confirmDelete() {
    isProcessing.value = true;
    startTime.value = Date.now();
    elapsedTime.value = 0;

    timer = setInterval(() => {
        if (startTime.value !== null) {
            elapsedTime.value = Math.floor((Date.now() - startTime.value) / 1000);
        }
    }, 1000);

    try {
        if (model.request_status_id == 1) {
            await requestService.deleteRequest(model.id);
        } else {
            const requestData = await createRequestBody({ ...toRaw(model) });
            await updateStatusRequest(model.id, 'rejected', requestData, user.username);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa',
            detail: 'Solicitud eliminada, correctamente',
            life: 3500
        });

        showDialogDelete.value = false;
        if (tipoGastoFormulario.value === 'gasto-cliente') {
            router.push({ name: 'resumen-solicitudes' });
        } else {
            router.push({ name: 'resumen-solicitudes', query: { tipogasto: '1' } });
        }
    } catch (error) {
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: 'Ocurrió un error durante el proceso.',
            life: 3000
        });
    } finally {
        isProcessing.value = false;
        currentAction.value = '';
        clearInterval(timer);
    }
}
</script>

<style scoped>
::v-deep(.custom-select-button .p-togglebutton.p-togglebutton-checked) {
    background-color: #cb131f !important;
    color: white !important;
    border-color: #cb131f !important;
}

::v-deep(.custom-toggle-button .p-togglebutton.p-togglebutton-checked) {
    background-color: #cb131f !important;
    color: white !important;
    border-color: #cb131f !important;
}
</style>
