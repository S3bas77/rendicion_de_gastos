<!-- modules/gastos/views/RendicionGastoForm.vue -->
<template>
    <div class="grid grid-cols-12 gap-6 pt-6">
        <!-- ====================== HEADER ====================== -->
        <div v-if="isEditMode" class="col-span-12 xl:col-span-10 2xl:col-span-10 bg-white rounded-xl shadow-sm p-6 sticky top-16 z-20">
            <div class="grid grid-cols-12 gap-6">
                <div
                    class="col-span-12 md:col-span-12 xl:col-span-12 2xl:col-span-4 flex justify-center 2xl:justify-start items-start"
                >
                    <div>
                        <p class="text-xl font-normal text-surface-400">Rendición de Gastos</p>
                        <p v-if="model.rendicion_number" class="text-2xl text-surface-700 mt-1">
                            {{ model.rendicion_number }}
                        </p>
                    </div>
                </div>

                <div class="col-span-12 md:col-span-12 xl:col-span-12 2xl:col-span-8 flex justify-center 2xl:justify-end items-end">
                    <div class="flex space-x-2 items-center gap-2">
                        <Button
                            label="Cancelar"
                            icon="pi pi-arrow-left"
                            variant="text"
                            severity="danger"
                            class="!px-4 !py-2 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="goBackToList"
                        />
                        <Button
                            v-if="showBtn('cancel') && !isViewOnly"
                            label="Cancelar"
                            icon="pi pi-times-circle"
                            variant="text"
                            severity="danger"
                            class="!px-4 !py-2 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="cancel"
                        />
                        <Button
                            v-if="showBtn('save') && !isViewOnly"
                            :disabled="attachmentsState.uploading || attachmentsState.hasErrors"
                            label="Guardar"
                            icon="pi pi-save"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="submitWithOption('save')"
                        />
                        <Button
                            v-if="showBtn('anular') && !isViewOnly"
                            variant="outlined"
                            label="Anular"
                            icon="pi pi-trash"
                            severity="Danger"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="openDialogAnular(false)"
                        />
                        <Button
                            v-if="showBtn('rechazar') && !isViewOnly && !isAdminGroup"
                            variant="outlined"
                            label="Rechazar"
                            icon="pi pi-ban"
                            severity="Danger"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="openDialogAnular(false)"
                        />
                        <Button
                            v-if="(showBtn('print') && isEditMode && !isAdminGroup) || isViewOnly"
                            variant="outlined"
                            label="Imprimir"
                            icon="pi pi-print"
                            severity="contrast"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="onImprimir"
                        />
                        <Button
                            v-if="showBtn('reasigned') && !isViewOnly"
                            variant="outlined"
                            label="Reasignar"
                            icon="pi pi-user-plus"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg shadow-2xs border !border-(--color-surface-200) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="onImprimir"
                        />
                        <Button
                            v-if="showBtn('requested') && !isViewOnly"
                            :disabled="attachmentsState.uploading || attachmentsState.hasErrors"
                            label="Enviar"
                            icon="pi pi-pen-to-square"
                            severity="primary"
                            class="!px-5 !py-2.5 !rounded-lg [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="submitWithOption('request')"
                        />
                        <Button
                            v-if="showBtn('iniciar') && !isViewOnly"
                            label="Iniciar"
                            icon="pi pi-play"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg"
                            @click="onImprimir"
                        />
                        <Button
                            v-if="showBtn('liberar') && !isViewOnly"
                            label="Liberar"
                            icon="pi pi-play"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg"
                            @click="onImprimir"
                        />
                        <Button
                            v-if="showBtn('enviar') && !isViewOnly && !isAdminGroup"
                            :disabled="attachmentsState.uploading || attachmentsState.hasErrors"
                            label="Enviar"
                            icon="pi pi-send"
                            severity="secondary"
                            class="!px-5 !py-2.5 !rounded-lg"
                            @click="guardAndOpenEnviar(model)"
                        />
                        <Button
                            v-if="showBtn('aprobar') && !isViewOnly"
                            :disabled="attachmentsState.uploading || attachmentsState.hasErrors"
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

        <!-- ====================== CONTENIDO ====================== -->
        <div class="col-span-12 xl:col-span-10 2xl:col-span-10">
            <div class="w-full !rounded-xl overflow-hidden shadow-sm bg-white">
                <Skeleton v-if="loading" width="100%" height="200px" />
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
                    class="grid grid-cols-12 pb-10 px-6 pt-4 gap-4"
                >
                    <!-- ======= INFORMACIÓN GENERAL (solo lectura) ======= -->
                    <div v-if="isEditMode" class="col-span-12">
                        <!-- Totales globales -->
                        <div class="flex justify-end gap-6 mt-6 pr-6 pb-6">
                            <div class="text-right">
                                <p class="text-surface-500 font-medium">Importe recibido:</p>
                                <p class="text-lg font-bold text-surface-700">
                                    {{ model.currency_type?.curr_code || 'Bs' }} {{ utils.formatNumber(totalSolicitado) }}
                                </p>
                            </div>
                            <div class="text-right">
                                <p class="text-surface-500 font-medium">Monto Rendido:</p>
                                <p class="text-lg font-bold text-surface-700">
                                    {{ model.currency_type?.curr_code || 'Bs' }}
                                    {{ (totalCF + totalSF).toFixed(2) }}
                                </p>
                            </div>

                            <div class="text-right">
                                <p class="text-surface-500 font-medium">Total Depositos / Transferencias:</p>
                                <p class="text-lg font-bold text-surface-700">
                                    {{ model.currency_type?.curr_code || 'Bs' }}
                                    {{ totalDP.toFixed(2) }}
                                </p>
                            </div>

                            <div class="border-l pl-4 text-right">
                                <p class="text-surface-500 font-semibold">{{ saldoLabel }}:</p>
                                <p
                                    class="text-lg font-bold"
                                    :class="saldoNeto > 0 ? 'text-emerald-600' : saldoNeto < 0 ? 'text-red-600' : 'text-surface-700'"
                                >
                                    {{ model.currency_type?.curr_code || 'Bs' }} {{ saldoMostrar }}
                                </p>
                            </div>
                        </div>

                        <Accordion value="0">
                            <AccordionPanel value="1">
                                <AccordionHeader>
                                    <label class="font-bold text-gray-600">Información de Solicitud</label>
                                </AccordionHeader>
                                <AccordionContent>
                                    <div class="col-span-6 grid grid-cols-12 gap-4 mt-4">
                                        <!-- Importe -->
                                        <label class="col-span-12 md:col-span-2 flex items-center">Importe</label>
                                        <InputNumber
                                            :modelValue="ro.amount"
                                            :useGrouping="false"
                                            :minFractionDigits="2"
                                            :maxFractionDigits="2"
                                            :prefix="ro.currencyPrefix"
                                            disabled
                                            class="col-span-12 md:col-span-4 font-semibold"
                                        />
                                        <!-- Estado -->
                                        <label class="col-span-12 md:col-span-2 flex items-center">Estado</label>
                                        <Chip class="col-span-12 md:col-span-4 text-lg font-normal !p-2">{{ statusRequest }}</Chip>

                                        <!-- Solicitante / Beneficiario -->
                                        <label class="col-span-12 md:col-span-2 flex items-center">Solicitante</label>
                                        <InputText :modelValue="ro.solicitante" disabled class="col-span-12 md:col-span-4" />
                                        <label class="col-span-12 md:col-span-2 flex items-center">Beneficiario</label>
                                        <InputText :modelValue="ro.beneficiario" disabled class="col-span-12 md:col-span-4" />

                                        <!-- Cliente -->
                                        <label class="col-span-12 md:col-span-2 flex items-center">Cliente</label>
                                        <InputText :modelValue="ro.cliente" disabled class="col-span-12 md:col-span-10" />

                                        <!-- Proyecto -->
                                        <label class="col-span-12 md:col-span-2 flex items-center">Proyecto</label>
                                        <InputText
                                            :modelValue="`${ro.codeProyecto} - ${ro.proyecto}`"
                                            disabled
                                            class="col-span-12 md:col-span-10"
                                        />

                                        <!-- Título Solicitud -->
                                        <label class="col-span-12 md:col-span-2 flex items-center">Concepto del gasto</label>
                                        <InputText :modelValue="ro.titulo" disabled class="col-span-12 md:col-span-10" />
                                    </div>
                                    <div class="col-span-12 md:col-span-12 border-surface-100 border-1 rounded-lg">
                                        <AdjuntosSolicitud
                                            ref="adjuntosRef"
                                            tituloAdjunto="Adjuntos de Solicitud"
                                            :idSolicitud="model.id"
                                            requestType="SolicitudGasto"
                                            :readonly="true"
                                            @state="onAttachmentsState"
                                        />
                                        <Reasigned
                                            v-if="isReasigned && isHistory  && isLoaded"
                                            :group="model.group_id"
                                            :user-request-id="model.usuario_asignado_id"
                                            :solicitudId="model.id"
                                        />
                                    </div>
                                </AccordionContent>
                            </AccordionPanel>
                        </Accordion>
                    </div>

                    <!-- ======= TABS: REGISTRO & DETALLES ======= -->
                    <div class="col-span-12 w-full !rounded-2xl overflow-hidden !mt-4 bg-white">
                        <Tabs v-model:value="currentTab">
                            <TabList class="flex bg-gray-100">
                                <Tab value="0" v-if="!isTesoreria && !isViewOnly"> Registro de Gastos </Tab>
                                <Tab value="1" v-if="isEditMode"> Detalle de Gastos </Tab>
                            </TabList>
                            <TabPanels>
                                <!-- === TAB 0: FORM DETALLE (EMBEBIDO) === -->
                                <TabPanel value="0" v-if="!isTesoreria && !isViewOnly">
                                    <RendicionGastoDetalleForm
                                        context-mode="edit-solicitud"
                                        :initialData="model"
                                        :rendicion-cabecera-id="cabeceraRendicionId"
                                        :edit-mode="isEditMode"
                                        :currencyCode="model?.currency_type?.curr_code || 'Bs'"
                                        @save="onDetalleSaved"
                                        @deleted="onDetalleDeleted"
                                    />
                                </TabPanel>

                                <!-- === TAB 1: TABLAS POR TIPO DE RESPALDO === -->
                                <TabPanel value="1" v-if="isEditMode">
                                    <Accordion value="0">
                                        <AccordionPanel value="0">
                                            <AccordionHeader class="rendicion-acordion-header">
                                                <label class="font-bold text-gray-600">Gastos con Factura</label>
                                            </AccordionHeader>
                                            <AccordionContent class="rendicion-acordion-content">
                                                <TableRendicionDetalle
                                                    ref="tblCF"
                                                    :key="keyCF"
                                                    :tipo-vista="tipoVistaFromRoute"
                                                    :rendicion-cabecera-id="cabeceraRendicionId"
                                                    respaldo-tipo-filter="con-factura"
                                                    :currency-code="model?.currency_type?.curr_code || ''"
                                                    :history="isViewOnly"
                                                    :is-tesoreria="isTesoreria"
                                                    :show-liquidacion-fields="tipoVistaFromRoute === 'liquidacion'"
                                                    :edit-mode="isEditMode"
                                                    @total-change="totalCF = $event"
                                                    @refresh-all="refreshAllTables"
                                                    @required-missing="missingCF = $event"
                                                    :accounts="bankAccountUnitsList"
                                                    :expenseType="expenseType"
                                                />
                                            </AccordionContent>
                                        </AccordionPanel>
                                    </Accordion>

                                    <Accordion value="0">
                                        <AccordionPanel value="0">
                                            <AccordionHeader class="rendicion-acordion-header">
                                                <label class="font-bold text-gray-600">Gastos sin Factura</label>
                                            </AccordionHeader>
                                            <AccordionContent class="rendicion-acordion-content">
                                                <TableRendicionDetalle
                                                    ref="tblSF"
                                                    :key="keySF"
                                                    :tipo-vista="tipoVistaFromRoute"
                                                    :rendicion-cabecera-id="cabeceraRendicionId"
                                                    respaldo-tipo-filter="sin-factura"
                                                    :currency-code="model?.currency_type?.curr_code || ''"
                                                    :history="isViewOnly"
                                                    :is-tesoreria="isTesoreria"
                                                    :show-liquidacion-fields="tipoVistaFromRoute === 'liquidacion'"
                                                    :edit-mode="isEditMode"
                                                    @total-change="totalSF = $event"
                                                    @refresh-all="refreshAllTables"
                                                    @required-missing="missingSF = $event"
                                                    :accounts="bankAccountUnitsList"
                                                    :expenseType="expenseType"
                                                />
                                            </AccordionContent>
                                        </AccordionPanel>
                                    </Accordion>

                                    <Accordion value="0">
                                        <AccordionPanel value="0">
                                            <AccordionHeader class="rendicion-acordion-header">
                                                <label class="font-bold text-gray-600">Depósitos / Transferencias</label>
                                            </AccordionHeader>
                                            <AccordionContent class="rendicion-acordion-content">
                                                <TableRendicionDetalle
                                                    ref="tblDP"
                                                    :key="keyDP"
                                                    :tipo-vista="tipoVistaFromRoute"
                                                    :rendicion-cabecera-id="cabeceraRendicionId"
                                                    respaldo-tipo-filter="deposito-transferencia"
                                                    :currency-code="model?.currency_type?.curr_code || ''"
                                                    :history="isViewOnly"
                                                    :is-tesoreria="isTesoreria"
                                                    :show-liquidacion-fields="tipoVistaFromRoute === 'liquidacion'"
                                                    :edit-mode="isEditMode"
                                                    @total-change="totalDP = $event"
                                                    @refresh-all="refreshAllTables"
                                                    @required-missing="missingDP = $event"
                                                    :accounts="bankAccountUnitsList"
                                                    :expenseType="expenseType"
                                                />
                                            </AccordionContent>
                                        </AccordionPanel>
                                    </Accordion>
                                </TabPanel>
                            </TabPanels>
                        </Tabs>
                    </div>

                    <!-- === ADJUNTOS (si aplica en esta vista) === -->
                    <div class="col-span-12"></div>
                </Form>
            </div>
        </div>

        <!-- ====================== DIÁLOGO ANULAR ====================== -->
        <Dialog
            v-model:visible="showDialogAnular"
            modal
            :draggable="!isSubmitting"
            :closable="!isSubmitting"
            :dismissableMask="!isSubmitting"
            :closeOnEscape="!isSubmitting"
            class="w-260 mt-0 md:-mt-40 xl:-mt-40"
            header="Confirmación de rechazo"
        >
            <div class="text-surface-500 dark:text-surface-400 text-lg m-4">
                ¿Desea rechazar la solicitud <strong>{{ model.request_number }}</strong
                >? Esta acción devolvera la rendición como observada al solicitante.
            </div>

            <div class="col-span-12">
                <label class="block text-surface-500 font-semibold pb-2">Comentario</label>
                <Textarea
                    rows="4"
                    v-model="observacion"
                    class="w-full"
                    placeholder="Ingrese alguna observación, si corresponde."
                    :auto-resize="true"
                />
                <Message v-if="errorContains" severity="error" size="small" variant="simple">
                    {{ errorContainsMessage }}
                </Message>
            </div>

            <template #footer>
                <Button label="Cancelar" variant="outlined" severity="secondary" @click="showDialogAnular = false" autofocus />
                <Button
                    label="Rechazar"
                    icon="pi pi-ban"
                    severity="warning"
                    @click="confirmAprove('rejected')"
                    :disabled="isSubmitting"
                    :loading="isSubmitting && pendingAction === 'rejected'"
                />
            </template>
        </Dialog>

        <!-- ====================== DIÁLOGO ENVIAR ====================== -->
        <Dialog
            class="w-260 mt-0 md:-mt-40 xl:-mt-40"
            v-model:visible="showDialogEnviar"
            modal
            :draggable="false"
            header="Confirmación de envío de rendición"
        >
            <div class="w-full overflow-hidde px-0">
                <Form ref="formEnviarRef" v-slot="$form" class="grid grid-cols-12 gap-4">
                    <div class="col-span-12 flex justify-start items-start">
                        <p class="text-lg font-normal text-surface-700">{{ itemSelected.request_number }}</p>
                        &#160;&#160;-&#160;&#160;
                        <p class="text-lg font-normal text-surface-400">{{ itemSelected.title }}</p>
                    </div>

                    <label class="col-span-12 md:col-span-2 flex items-center">Fecha Solicitud</label>
                    <div class="col-span-12 md:col-span-4">
                        <DatePicker
                            name="register_date"
                            v-model="itemSelected.register_date"
                            dateFormat="dd/mm/yy"
                            showIcon
                            disabled
                            showButtonBar
                            class="w-full"
                        />
                    </div>

                    <label class="col-span-12 md:col-span-2 flex items-center">Fecha requerida</label>
                    <div class="col-span-12 md:col-span-4">
                        <DatePicker
                            name="rendition_date"
                            v-model="itemSelected.rendition_date"
                            dateFormat="dd/mm/yy"
                            showIcon
                            disabled
                            showButtonBar
                            class="w-full"
                        />
                    </div>

                    <label class="col-span-12 md:col-span-2 flex items-center">Solicitante</label>
                    <InputText
                        name="solicitante"
                        v-model="itemSelected.usuario_owner.username"
                        disabled
                        class="col-span-12 md:col-span-4"
                    />

                    <label class="col-span-12 md:col-span-2 flex items-center">Importe solicitado</label>
                    <div class="col-span-12 md:col-span-4">
                        <InputGroup class="flex items-center space-x-2">
                            <InputNumber
                                name="amount"
                                disabled
                                v-model="itemSelected.amount"
                                :useGrouping="false"
                                :minFractionDigits="2"
                                :maxFractionDigits="2"
                                class="flex-1 !w-25"
                            />
                            <Select
                                name="currency_type"
                                disabled
                                v-model="itemSelected.currency_type_id"
                                :options="listMoneda"
                                optionLabel="curr_code"
                                optionValue="id"
                            />
                        </InputGroup>
                    </div>
                    <!-- Proyecto -->
                    <label class="col-span-12 md:col-span-2 flex items-center">Proyecto</label>
                    <InputText :modelValue="ro.proyecto" disabled class="col-span-12 md:col-span-10" />
                    <div class="col-span-12">
                        <label class="block text-surface-500 font-semibold pb-2">Comentario</label>
                        <Textarea
                            rows="4"
                            v-model="observacion"
                            class="w-full"
                            placeholder="Ingrese alguna observación, si corresponde."
                            :auto-resize="true"
                        />
                        <Message v-if="errorContains" severity="error" size="small" variant="simple">
                            {{ errorContainsMessage }}
                        </Message>
                    </div>
                </Form>
            </div>
            <template #footer>
                <div class="flex sm:flex-row justify-end gap-4">
                    <Button
                        label="Cancelar"
                        icon="pi pi-times"
                        variant="text"
                        severity="danger"
                        class="!px-4 !py-2 !rounded-lg"
                        :disabled="sending"
                        @click="showDialogEnviar = false"
                    />
                    <Button
                        label="Enviar"
                        icon="pi pi-check-circle"
                        severity="primary"
                        class="!px-5 !py-2.5 !rounded-lg"
                        :disabled="sending"
                        :loading="sending"
                        loadingIcon="pi pi-spin pi-spinner"
                        @click="confirmEnviar(true)"
                    />
                </div>
            </template>
        </Dialog>

        <!-- ====================== DIÁLOGO FALTANTES (ACTUALIZADO) ====================== -->
        <Dialog
            v-model:visible="showDialogFaltantes"
            modal
            :draggable="false"
            header="Faltan datos obligatorios"
            :style="{ width: '560px' }"
        >
            <div class="space-y-3">
                <p class="text-surface-600">Se detectaron campos obligatorios pendientes. Revisa el detalle y completa lo faltante.</p>

                <div v-if="missingDetails.length" class="border border-surface-200 rounded-lg p-3 bg-surface-50">
                    <p class="text-surface-700 font-semibold mb-2">Campos faltantes detectados:</p>
                    <ul class="list-disc ml-5 text-surface-800">
                        <li v-for="(x, i) in missingDetails" :key="i">
                            <strong>{{ x.section }}</strong
                            >:
                            <span>{{ x.fields.join(', ') }}</span>
                            <span v-if="x.count > 0" class="text-surface-600"> ({{ x.count }})</span>
                        </li>
                    </ul>
                </div>
            </div>

            <template #footer>
                <div class="flex justify-end gap-2">
                    <Button label="Ir a Detalle" icon="pi pi-arrow-down" @click="goToDetalleTab(true)" />
                    <Button
                        label="Cerrar"
                        icon="pi pi-times"
                        severity="secondary"
                        variant="text"
                        @click="showDialogFaltantes = false"
                    />
                </div>
            </template>
        </Dialog>
    </div>
</template>

<script setup lang="ts">
// @ts-ignore
import utils from '@/utils/utils';
import { ref, onMounted, reactive, computed, toRaw, watch, nextTick } from 'vue';
// @ts-ignore
import { useRoute, useRouter } from 'vue-router';

import { z } from 'zod';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import AdjuntosSolicitud from '@/modules/gastos/components/InformacionGastoAdjuntos.vue';
import { useToast } from 'primevue/usetoast';
import Button from 'primevue/button';
import Tabs from 'primevue/tabs';
import TabList from 'primevue/tablist';
import TabPanels from 'primevue/tabpanels';
import Tab from 'primevue/tab';
import Accordion from 'primevue/accordion';
import AccordionPanel from 'primevue/accordionpanel';
import AccordionHeader from 'primevue/accordionheader';
import AccordionContent from 'primevue/accordioncontent';
import Skeleton from 'primevue/skeleton';
import Dialog from 'primevue/dialog';
import Chip from 'primevue/chip';
import InputText from 'primevue/inputtext';
import InputNumber from 'primevue/inputnumber';
import Reasigned from '@/modules/gastos/components/Reasigned.vue';
// @ts-ignore
import Solicitud from '@/modules/gastos/models/Solicitud';
// @ts-ignore
import requestService from '@/modules/gastos/services/SolicitudServices';
// @ts-ignore
import statusRequestService from '@/modules/adm/services/StatusRequestServices';
// @ts-ignore
import reportesService from '@/modules/gastos/services/SolicitudReporteServices';
// @ts-ignore
import { getSequence } from '@/modules/gastos/services/CodeFormServices';
// @ts-ignore
import rendicionService from '@/modules/gastos/services/RendicionServices';
// @ts-ignore
import utilsSla from '@/utils/flujosla.js';

import TableRendicionDetalle from '@/modules/gastos/components/TableRendicionGastoDetalle.vue';
import RendicionGastoDetalleForm from '@/modules/gastos/components/RendicionGastoDetalleForm.vue';
// @ts-ignore
import { useErrorHandler } from '@/composables/useErrorHandler';

// @ts-ignore
import {
    addComentarioToSolicitud,
    updateStatusRequest,
    getPendingEventByRequestNumber,
    rejectedReport
} from '@/modules/gastos/services/ProcesosService';

// @ts-ignore
import BankAccountsServices from '@/modules/sap/services/BankAccountService.js';
// @ts-ignore
import CurrencyService from '@/modules/adm/services/CurrencyService';

import DatePicker from 'primevue/datepicker';
import InputGroup from 'primevue/inputgroup';
import Select from 'primevue/select';
import Textarea from 'primevue/textarea';
import Message from 'primevue/message';
// @ts-ignore
import Utils from '@/utils/utils';

// @ts-ignore
import SolicitudService from '@/modules/gastos/services/SolicitudServices';

type BankAccountUnit = {
    id: number | string;
    business_unit_id?: number | string | null;
    status?: string;
    bank_name?: string;
    account_number?: string;
    currency_type_id?: number | string | null;
    currency_type?: { curr_code?: string };
};

type MissingDetailItem = {
    section: string;
    fields: string[];
    count: number;
};

const route = useRoute();
const router = useRouter();
const toast = useToast();
const { handleError } = useErrorHandler();

/* ===== cuentas ===== */
const bankAccountUnitsList = ref<BankAccountUnit[]>([]);
async function cargarCuentas() {
    try {
        const res = await BankAccountsServices.getAll();
        bankAccountUnitsList.value = Array.isArray(res) ? res : [];
    } catch (e) {
        bankAccountUnitsList.value = [];
        toast.add({ severity: 'error', summary: 'Cuentas', detail: 'No se pudieron cargar las cuentas bancarias.', life: 3000 });
    }
}

/* ===== Global/user ===== */
const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const isAdminGroup = Utils.isUserGroupAdmin(user.usuario_grupo[0].grupo.nombre);
const isReasigned =Utils.isReasignedGroup(user.usuario_grupo)
const isLoaded = ref(false);

const tipoVistaFromRoute = computed(() => String((route.query.parentTipo ?? route.params.tipo) || 'informe-rendicion'));
const expenseType = computed(() => String(route.params.expenseType) || '');
const isTesoreria = computed(() => tipoVistaFromRoute.value === 'conciliacion');
const isViewOnly = computed(() => route.query.action === 'view-only');
const historyLiquidacion = computed(() => route.query.history);
const asign = Utils.decodeQuery(route.query.asign);
const data = Utils.decodeQuery(route.query.history);
let isHistory = data==='1';

/* ===== estado faltantes (desde hijos) ===== */
const missingCF = ref(false);
const missingSF = ref(false);
const missingDP = ref(false);

const anyMissingRequired = computed(() => missingCF.value || missingSF.value || missingDP.value);

/* ===== NUEVO: detalle de campos faltantes (desde hijos) ===== */
const missingDetails = ref<MissingDetailItem[]>([]);

/**
 * El padre calcula el resumen leyendo las filas de cada tabla (sin tocar backend).
 * Asume que el hijo expone `getMissingSummary()` (te paso abajo el cambio mínimo a hacer en TableRendicionGastoDetalle.vue).
 */
const tblCF = ref<any>(null);
const tblSF = ref<any>(null);
const tblDP = ref<any>(null);

async function recomputeMissingDetails() {
    const parts: MissingDetailItem[] = [];

    const pushIf = (section: string, summary: any) => {
        if (!summary) return;

        const fields = Array.isArray(summary.fields) ? summary.fields : [];
        const count = Number(summary.count ?? 0);

        if (fields.length || count > 0) {
            parts.push({ section, fields, count });
        }
    };

    try {
        pushIf('Gastos con Factura', tblCF.value?.getMissingSummary?.());
        pushIf('Gastos sin Factura', tblSF.value?.getMissingSummary?.());
        pushIf('Depósitos/Transferencias', tblDP.value?.getMissingSummary?.());
    } catch (e) {
        // si el hijo aún no expone getMissingSummary, no rompas el flujo
        console.warn('[RendicionGastoForm] recomputeMissingDetails fallback:', e);
    }

    missingDetails.value = parts;
}

/* ===== UI state ===== */
const sending = ref(false);
const showDialogFaltantes = ref(false);
const showDialogEnviar = ref(false);
const showDialogAnular = ref(false);
const itemSelected = ref<any>({});
const observacion = ref('');
const errorContains = ref(false);
const errorContainsMessage = ref('');

const isSubmitting = ref(false);
const pendingAction = ref(null);

/* ===== Tabs ===== */
const defaultTab = computed(() => {
    if (isViewOnly.value) return 1;
    if (isTesoreria.value) return 1;
    return 0;
});
const currentTab = ref(String(defaultTab.value));
watch(defaultTab, (v) => (currentTab.value = String(v)), { immediate: true });

function goToDetalleTab(closeDialog = false) {
    currentTab.value = '1';
    if (closeDialog) showDialogFaltantes.value = false;

    nextTick(() => {
        const el = document.querySelector('.rendicion-acordion-header');
        if (el) (el as HTMLElement).scrollIntoView({ behavior: 'smooth', block: 'center' });
    });
}

function openDialogEnviar(item: any) {
    itemSelected.value = item;
    showDialogEnviar.value = true;
}

/* ===== Modelo principal ===== */
const isEditMode = ref(false);
const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();
const formRef = ref();

const model = reactive<Solicitud>(new Solicitud());
const initialValues = ref<any>({});

/* ===== Form validation (padre) ===== */
const parentSchema = z.object({
    expense_type: z.string().min(1, 'Seleccionar tipo de gasto')
});
const resolver = computed(() => zodResolver(parentSchema));

/* ===== Estado / nombre del estado ===== */
const statusRequest = ref<string | null>(null);
const listStatusRequests = ref<any[]>([]);

/* ===== Adjuntos state ===== */
const attachmentsState = ref<{ hasErrors: boolean; pending: number; uploading: boolean }>({
    hasErrors: false,
    pending: 0,
    uploading: false
});
function onAttachmentsState(v: { hasErrors: boolean; pending: number; uploading: boolean }) {
    attachmentsState.value = v;
}

/* ===== Botones por estado ===== */
const STATUS_BUTTONS: Record<string, { idEstado: number; buttons: string[] }> = {
    EDITING: { idEstado: 1, buttons: ['cancel', 'save', 'print', 'requested'] },
    PENDING_APPROVAL: { idEstado: 2, buttons: ['cancel', 'print'] },
    STARTED: { idEstado: 3, buttons: ['enviar'] },
    PENDING_REPORT: { idEstado: 4, buttons: ['print', 'enviar'] },
    REVIEW_REPORT: { idEstado: 5, buttons: ['print', 'enviar'] },
    PENDING_REIMBURSEMENT: { idEstado: 6, buttons: ['print', 'rechazar', 'enviar'] },
    COMPLETED: { idEstado: 7, buttons: ['print', 'enviar', 'rechazar'] },
    REJECT: { idEstado: 8, buttons: ['print'] },
    CANCEL: { idEstado: 9, buttons: ['print'] }
};

const showButtonsSet = computed<Set<string>>(() => {
    const idEstado = (model as any).request_status_id;
    const match = Object.values(STATUS_BUTTONS).find((s) => s.idEstado === idEstado);
    let botones = match?.buttons ?? [];

    if (idEstado === 2 && (model as any).usuario_asignado?.id === user?.id) {
        botones = ['cancel', 'rechazar', 'aprobar'];
    }

    return new Set(botones);
});
const showBtn = (name: string) => showButtonsSet.value.has(name);

/* ===== Render-only fields ===== */
const asCurrencyPrefix = (raw?: string) => (raw ? raw.replace(/\.$/, '') + ' ' : '');
const ro = computed(() => {
    const s: any = model || {};
    const solicitante = s.employee?.full_name || s.usuario_owner?.nombre_completo || '';
    const beneficiario = s.beneficiary?.name || s.usuario_owner?.nombre_completo || '';
    const clienteCode = s.client?.code ?? s.client_code ?? s.client?.customer_sap_code ?? '';
    const clienteName = s.client?.customer_name || s.client_name || '';
    const cliente = [clienteCode, clienteName].filter(Boolean).join(' - ');
    const proyecto = s.project?.Name || s.project_name || '';
    const codeProyecto = s.project?.Code || s.project_code || '';
    return {
        solicitante,
        beneficiario,
        amount: Number(s.amount ?? 0),
        currencyPrefix: asCurrencyPrefix(s.currency_type?.curr_code ?? ''),
        cliente,
        proyecto,
        codeProyecto,
        titulo: s.title || ''
    };
});

/* ===== Totales ===== */
const totalSolicitado = ref(0);
const totalCF = ref(0);
const totalSF = ref(0);
const totalDP = ref(0);

const totalRendido = computed(() => Number(totalCF.value) + Number(totalSF.value) + Number(totalDP.value));
const saldoNeto = computed(() => Number((totalRendido.value - Number(totalSolicitado.value)).toFixed(2)));
const saldoLabel = computed(() => (saldoNeto.value > 0 ? 'Saldo a favor' : saldoNeto.value < 0 ? 'Saldo en contra' : 'Saldo'));
const saldoMostrar = computed(() => Math.abs(saldoNeto.value).toFixed(2));

const hasDetalles = computed(() => {
    const total = Number(totalCF.value) + Number(totalSF.value) + Number(totalDP.value);
    return total > 0;
});

/* ===== Moneda ===== */
const listMoneda = ref([]);
const loadCurrency = async () => {
    try {
        listMoneda.value = await CurrencyService.getAll();
    } catch (err) {
        toast.add({ severity: 'error', summary: 'ERROR', detail: 'No se pudo cargar monedas.', life: 3000 });
    }
};

/* ===== Cabecera rendición ===== */
const cabeceraRendicionId = ref<number | null>(null);

/* ===== Lifecycle ===== */
onMounted(async () => {
    try {
        const id = Number(route.params.id);
        await loadStatusRequests();
        await loadCurrency();
        await cargarCuentas();
        currentTab.value = String(defaultTab.value);

        if (id) {
            isEditMode.value = true;
            await loadRequetsById(id);
            await loadStatusRequestById((model as any).request_status_id);
            await ensureRendicionCabecera();
        } else {
            await loadStatusRequestById(1);
            await ensureRendicionCabecera();
            initialValues.value = toRaw(model);
        }
    } catch (e: any) {
        errorLoading.value = true;
        errorMessage.value = e.message;
        handleError(e, 'Error al cargar datos iniciales');
    } finally {
        loading.value = false;
    }
    if (asign === true) {
       isHistory = true;
    }
});

/* ===== Cargas maestras ===== */
async function loadStatusRequests() {
    listStatusRequests.value = await statusRequestService.getAll();
}
async function loadStatusRequestById(_id: number) {
    // se mantiene tu lógica (si la usas para algo más, déjala aquí)
}

/* ===== Load solicitud ===== */
async function loadRequetsById(id: number) {
    const response = await requestService.getById(id);
    const data = new Solicitud(response.data?.data ?? response.data ?? response);
    statusRequest.value = utilsSla.getFlowStateDisplay(data);
    (data as any).rendition_date = (data as any).rendition_date ? new Date((data as any).rendition_date as any) : null;
    Object.assign(model, data);
    initialValues.value = toRaw({ ...model });

    totalSolicitado.value = Number(model.amount ?? 0);
    isLoaded.value = true;
}

/* ===== Asegurar cabecera rendición ===== */
async function ensureRendicionCabecera() {
    const reqNumber = (model as any).request_number;
    if (!reqNumber) return;

    try {
        let cab = await rendicionService.getCabeceraByRequestNumber(reqNumber);

        if (!cab || !cab.id) {
            const buId = user?.business_unit_id == null ? '1' : String(user?.business_unit_id);
            const seq = await getSequence('R');
            const rendicion_number = buId + seq;

            cab = await rendicionService.createCabecera({
                date_created: new Date().toISOString(),
                date_updated: new Date().toISOString(),
                estado_rendicion: 'EDITING',
                register_date: new Date().toISOString(),
                request_number: reqNumber,
                rendicion_number,
                status: 'A',
                user_created: user?.username || 'system',
                user_updated: user?.username || 'system'
            });
        }

        (model as any).rendicion_number = cab.rendicion_number;
        cabeceraRendicionId.value = cab.id;
    } catch (e: any) {
        const status = e?.response?.status || e?.status;

        if (status === 404 || status === 400) {
            const buId = user?.business_unit_id == null ? '1' : String(user?.business_unit_id);
            const seq = await getSequence('R');
            const rendicion_number = buId + seq;

            const cab = await rendicionService.createCabecera({
                date_created: new Date().toISOString(),
                date_updated: new Date().toISOString(),
                estado_rendicion: 'EDITING',
                register_date: new Date().toISOString(),
                request_number: reqNumber,
                rendicion_number,
                status: 'A',
                user_created: user?.username || 'system',
                user_updated: user?.username || 'system'
            });

            (model as any).rendicion_number = cab.rendicion_number;
            cabeceraRendicionId.value = cab.id;
            return;
        }

        handleError(e, 'No se pudo preparar la cabecera de rendición');
    }
}

/* ===== Actualizar evento plazo_dias ===== */
async function updateEventPresentationIfPossible() {
    const requestNumber = model.request_number;
    if (!requestNumber) return;

    try {
        const pendingRaw = await getPendingEventByRequestNumber(requestNumber);
        const event: any = pendingRaw?.data ?? pendingRaw;
        if (!event || !event.id) return;

        const deadlineRaw = event.deadline_status ?? event.DeadlineStatus ?? null;
        const now = new Date();

        let plazoDias: number | null = null;
        if (deadlineRaw) {
            const deadline = new Date(deadlineRaw);
            if (!Number.isNaN(deadline.getTime())) {
                const msPerDay = 24 * 60 * 60 * 1000;
                const startDate = new Date(now.getFullYear(), now.getMonth(), now.getDate());
                const endDate = new Date(deadline.getFullYear(), deadline.getMonth(), deadline.getDate());
                plazoDias = Math.round((endDate.getTime() - startDate.getTime()) / msPerDay);
            }
        }

        await SolicitudService.updateEventPresentation(event.id, {
            plazoDias: plazoDias,
            registerDatePresentationMB: now.toISOString()
        });
    } catch (e) {
        console.error('[RendicionGastoForm] Error actualizando plazo_dias / register_date_presentation_mb:', e);
    }
}

/* ===== Click Enviar (antes de abrir diálogo) ===== */
function guardAndOpenEnviar(item: any) {
    const totalRendidoLocal = Number(totalCF.value) + Number(totalSF.value) + Number(totalDP.value);
    const importeSolicitud = Number(model.amount ?? 0);

    if (!hasDetalles.value) {
        goToDetalleTab(false);
        toast.add({
            severity: 'warn',
            summary: 'Faltan respaldos',
            detail: 'Debes registrar al menos un respaldo antes de enviar.',
            life: 4500
        });
        return;
    }

    if (anyMissingRequired.value) {
        showDialogFaltantes.value = true;
        goToDetalleTab(false);

        recomputeMissingDetails();

        toast.add({
            severity: 'warn',
            summary: 'Campos obligatorios faltantes',
            detail: 'Completa los campos obligatorios antes de enviar.',
            life: 4500
        });
        return;
    }

    let totalRendicionFixed = totalRendidoLocal.toFixed(2);
    if (Number(totalRendicionFixed) < importeSolicitud) {
        toast.add({
            severity: 'warn',
            summary: 'Total insuficiente',
            detail: `El total rendido (${model.currency_type?.curr_code || 'Bs'} ${totalRendidoLocal.toFixed(2)})
                     es menor al importe de la solicitud (${model.currency_type?.curr_code || 'Bs'} ${importeSolicitud.toFixed(2)}).
                     Verifica tus respaldos antes de enviar.`,
            life: 6000
        });
        return;
    }

    openDialogEnviar(item);
}

/* ===== Confirmar enviar ===== */
async function confirmEnviar(aprobado: boolean) {
    if (sending.value) return;

    if (aprobado && anyMissingRequired.value) {
        showDialogFaltantes.value = true;
        goToDetalleTab();
        recomputeMissingDetails();
        return;
    }

    const targetId = itemSelected.value.id || (model as any).id;
    if (!targetId) return;

    try {
        sending.value = true;

        const requestNumber = model.request_number;
        const estado = aprobado ? 'completed' : 'observed';
        if (isSubmitting.value) return;

        isSubmitting.value = true;
        pendingAction.value = aprobado ? 'approve' : 'rejected';

        if (observacion.value?.trim()) {
            await addComentarioToSolicitud(targetId, observacion.value);
        }

        await updateEventPresentationIfPossible();

        const payload = { obs: observacion.value };
        await updateStatusRequest(targetId, estado, payload, user.username);

        await new Promise((res) => setTimeout(res, 1800));

        const pending = await getPendingEventByRequestNumber(requestNumber);

        if (tipoVistaFromRoute.value !== 'conciliacion' && (model as any).task_name !== 'Rendicion de Gastos' && pending) {
            await completeNextTask(targetId, estado, 'Aprobación automática del sistema', user.username);
        }

        toast.add({
            severity: 'success',
            summary: aprobado ? 'Aprobación enviada' : 'Solicitud observada',
            detail: 'Se procesó correctamente.',
            life: 3500
        });

        showDialogEnviar.value = false;
        observacion.value = '';

        router.push({
            name: 'rendicion',
            params: { tipo: route.query.parentTipo as string }
        });
    } catch (error: unknown) {
        const msg = error instanceof Error ? error.message : 'Ocurrió un error al enviar la rendición.';
        toast.add({ severity: 'error', summary: 'Error', detail: msg, life: 4000 });
    } finally {
        sending.value = false;
        isSubmitting.value = false;
        pendingAction.value = null;
    }
}

const completeNextTask = async (requestNumber: string, action: 'completed' | 'observed', _comentario: string, userName: string) => {
    const payload = { obs: observacion.value };
    try {
        await updateStatusRequest(requestNumber, action, payload, userName);
    } catch (error) {
        console.log('Error en completeNextTask:', error);
        handleError(error);
    }
};

/* ===== Envío del form padre ===== */
type SubmitOption = 'save' | 'request';
const submitOption = ref<SubmitOption>('save');

function submitWithOption(option: SubmitOption) {
    submitOption.value = option;
    formRef.value?.submit();
}

function onFormSubmit({ valid }: { valid: boolean }) {
    if (!valid) return;

    if (attachmentsState.value.uploading || attachmentsState.value.hasErrors) {
        const detalle = attachmentsState.value.uploading ? 'Hay cargas de adjuntos en curso.' : 'Hay errores en adjuntos.';
        toast.add({ severity: 'warn', summary: 'Adjuntos', detail: `${detalle} No se guardó la solicitud.`, life: 5000 });
        return;
    }

    if (submitOption.value === 'save') handleGuardar();
    else if (submitOption.value === 'request') handleSolicitar();
}

async function handleGuardar() {
    try {
        const timestamp = new Date().toISOString();
        const raw = toRaw(model);
        const payload = {
            ...raw,
            ...(isEditMode.value
                ? { user_updated: user?.username || 'system', date_updated: timestamp }
                : { user_created: user?.username || 'system', date_created: timestamp })
        };

        if (isEditMode.value) {
            const requestId = Number(route.params.id) || (model as any).id;
            if (!requestId) throw new Error('ID de solicitud no disponible.');
            await requestService.update(payload, requestId);
            toast.add({ severity: 'success', summary: 'Éxito', detail: 'Solicitud actualizada correctamente', life: 4000 });
            router.push({ name: 'rendicion', params: { tipo: route.query.parentTipo as string } });
        } else {
            const res = await requestService.create(payload, 'GG');
            const newId = res?.data?.id ?? res?.id ?? res?.data?.data?.id;
            if (!newId) throw new Error('No se pudo obtener el ID de la solicitud creada.');
            toast.add({ severity: 'success', summary: 'Éxito', detail: 'Solicitud creada correctamente', life: 4000 });
            router.push({ name: 'rendicion', params: { tipo: route.query.parentTipo as string } });
        }
    } catch (e) {
        useErrorHandler().handleError(e, 'Error al guardar');
    }
}

async function handleSolicitar() {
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
        (model as any).request_status_id = 2;
        toast.add({ severity: 'success', summary: 'Solicitud', detail: 'Enviada', life: 3000 });
        router.push({ name: 'resumen-solicitudes' });
    } catch (e) {
        useErrorHandler().handleError(e, 'Error al enviar');
    }
}

/* ===== Imprimir ===== */
const onImprimir = async () => {
    try {
        const id = Number(route.params.id);
        await reportesService.openExpenseRequestPdf(id);
    } catch (e: any) {
        const msg = e?.message || 'Error al abrir el PDF';
        toast.add({ severity: 'error', summary: 'Reporte', detail: msg, life: 4000 });
    }
};

/* ===== Acciones generales ===== */
const cancel = async () => {
    router.push({
        name: 'rendicion',
        params: { tipo: route.query.parentTipo as string, tab: '1' }
    });
};

function openDialogAnular(_soft: boolean) {
    showDialogAnular.value = true;
}

async function confirmAprove(_action: any) {
    if (isSubmitting.value) return;
    isSubmitting.value = true;

    try {
        const targetId = itemSelected.value.id || (model as any).id;

        if (observacion.value && observacion.value.trim() !== '') {
            await addComentarioToSolicitud(targetId, observacion.value);
        }

        await rejectedReport(targetId);

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa',
            detail: 'La solicitud fue rechazada correctamente.',
            life: 3500
        });

        observacion.value = '';
        showDialogAnular.value = false;
    } catch (error) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Ocurrió un error durante el proceso.', life: 3000 });
    } finally {
        isSubmitting.value = false;
        pendingAction.value = null;
    }
}

/* ===== Interacción con tablas ===== */
const keyCF = ref(0);
const keySF = ref(0);
const keyDP = ref(0);

async function refreshAllTables() {
    await Promise.allSettled([tblCF.value?.reload?.(), tblSF.value?.reload?.(), tblDP.value?.reload?.()]);
    keyCF.value++;
    keySF.value++;
    keyDP.value++;
    await nextTick();
    await Promise.allSettled([tblCF.value?.reload?.(), tblSF.value?.reload?.(), tblDP.value?.reload?.()]);

    recomputeMissingDetails();
}

function onDetalleSaved() {
    refreshAllTables();
}
function onDetalleDeleted() {
    refreshAllTables();
}

const goBackToList = () => {
    const tipoRaw = route.query?.parentTipo;
    const tipo = typeof tipoRaw === 'string' ? tipoRaw : '';

    if (tipo === 'general') {
        router.push({ name: 'reportes-general' });
        return;
    }
    if (tipo === 'liquidacion') {
        router.push({ name: 'liquidacion-gasto-cliente' });
        return;
    }
    router.push({ name: 'rendicion', params: { tipo: tipo || 'gasto-cliente' } });
};
</script>

<style scoped>
.font-semibold {
    font-weight: 600;
}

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
