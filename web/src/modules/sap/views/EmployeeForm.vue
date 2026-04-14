<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Empleado' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />
    <div class="flex flex-col md:flex-row gap-2">
        <Card class="order-last md:order-first flex flex-col md:w-8/10 xl:w-8/10 2xl:w-8/10">
            <template #title>
                <div class="fixed-buttons-form">
                    <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
                        <template #start>
                            <span class="inline-block md:hidden ml-1">{{ titleShort }}</span>
                            <span class="hidden md:inline-block ml-1">{{ titleFull }}</span>
                        </template>
                        <template #end>
                            <div class="flex gap-2">
                                <Button
                                    class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                    label="Guardar"
                                    icon="pi pi-save"
                                    severity="success"
                                    @click="submitForm"
                                />
                                <Button
                                    type="button"
                                    class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                    label="Cancelar"
                                    icon="pi pi-times"
                                    severity="danger"
                                    @click="onCancel"
                                />
                            </div>
                        </template>
                    </Toolbar>
                </div>
            </template>

            <template #content>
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
                    class="grid grid-cols-12 gap-2 xs:mt-20 md:mt-0"
                >
                    <!-- Código SAP -->
                    <label for="employee_sap_code" class="flex items-center col-span-12 md:col-span-2 mb-4"> Código SAP </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.employee_sap_code }}</span>
                    </div>

                    <label for="employee_tm_code" class="flex items-center col-span-12 md:col-span-2 mb-4"> Código TM </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.employee_tm_code }}</span>
                    </div>

                    <label for="first_name" class="flex items-center col-span-12 md:col-span-2 mb-4"> Primer Nombre</label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.first_name }}</span>
                    </div>

                    <label for="last_name" class="flex items-center col-span-12 md:col-span-2 mb-4"> Apellido</label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.last_name }}</span>
                    </div>

                    <label for="full_name" class="flex items-center col-span-12 md:col-span-2 mb-4"> Nombre completo </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.full_name }}</span>
                    </div>

                    <label for="regional_id" class="flex items-center col-span-12 md:col-span-2 mb-4"> ID de la Región </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.regional_id }}</span>
                    </div>

                    <label for="business_type" class="flex items-center col-span-12 md:col-span-2 mb-4"> Tipo de Negocio </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.business_type }}</span>
                    </div>

                    <label for="business_parterns_type" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Tipo Socio de Negocio
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.business_parterns_type }}</span>
                    </div>

                    <label for="identification_number" class="flex items-center col-span-12 md:col-span-2 mb-4">
                        Número de Identificación
                    </label>
                    <div class="col-span-12 md:col-span-4 mb-4 mb-4">
                        <span>{{ model.identification_number }}</span>
                    </div>

                    <label for="mail" class="flex items-center col-span-12 md:col-span-2 mb-4"> Correo Electrónico </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.mail }}</span>
                    </div>

                    <label for="phone_number" class="flex items-center col-span-12 md:col-span-2 mb-4">Número de Teléfono </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.phone_number }}</span>
                    </div>

                    <label for="cellular" class="flex items-center col-span-12 md:col-span-2 mb-4">Celular </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.cellular }}</span>
                    </div>

                    <label for="associated_account" class="flex items-center col-span-12 md:col-span-2 mb-4">Cuenta Asociada </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.associated_account }}</span>
                    </div>

                    <label for="currency" class="flex items-center col-span-12 md:col-span-2 mb-4">Moneda </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.currency }}</span>
                    </div>

                    <label for="depto_id" class="flex items-center col-span-12 md:col-span-2 mb-4">ID del Departamento </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.depto_id }}</span>
                    </div>

                    <label for="position_id" class="flex items-center col-span-12 md:col-span-2 mb-4">ID del Cargo </label>
                    <div class="col-span-12 md:col-span-4 mb-4">
                        <span>{{ model.position_id }}</span>
                    </div>

                    <!-- Configuraciones de gasto y rendiciones -->
                    <div class="col-span-12 mt-6 border-t pt-4">
                        <h3 class="text-lg font-semibold col-span-12 mb-2">Configuraciones</h3>
                    </div>
                    <!-- Límite de gasto -->
                    <label for="cfg_expense_limit" class="flex items-center col-span-12 md:col-span-2"> Límite de gasto </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputNumber
                            id="cfg_expense_limit"
                            name="cfg_expense_limit"
                            v-model="model.cfg_expense_limit"
                            mode="currency"
                            currency="BOB"
                            locale="es-BO"
                            placeholder="0"
                            :min="0"
                            :max="999999999"
                            :minFractionDigits="0"
                            :maxFractionDigits="0"
                            :step="1"
                            class="w-10/12"
                        />
                        <Message v-if="$form.cfg_expense_limit?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.cfg_expense_limit.error?.message }}
                        </Message>
                    </div>

                    <!-- Límite de gasto responsable proyecto
                    <label for="project_responsible_limit" class="flex items-center col-span-12 md:col-span-2"
                        >Límite de gasto responsable proyecto</label
                    >
                    <div class="col-span-12 md:col-span-4">
                        <InputNumber
                            id="project_responsible_limit"
                            name="project_responsible_limit"
                            v-model="model.project_responsible_limit"
                            mode="currency"
                            currency="BOB"
                            locale="es-BO"
                            placeholder="0.00"
                            :min="0"
                            class="w-10/12"
                        />
                        <Message v-if="$form.project_responsible_limit?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.project_responsible_limit.error?.message }}
                        </Message>
                    </div>-->

                    <!-- Límite de gasto responsable dirección
                    <label for="direction_responsible_limit" class="flex items-center col-span-12 md:col-span-2"
                        >Límite de gasto responsable dirección</label
                    >
                    <div class="col-span-12 md:col-span-4">
                        <InputNumber
                            id="direction_responsible_limit"
                            name="direction_responsible_limit"
                            v-model="model.direction_responsible_limit"
                            mode="currency"
                            currency="BOB"
                            locale="es-BO"
                            placeholder="0.00"
                            :min="0"
                            class="w-10/12"
                        />
                        <Message v-if="$form.direction_responsible_limit?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.direction_responsible_limit.error?.message }}
                        </Message>
                    </div>-->

                    <!-- Fecha corte rendiciones -->
                    <!-- <label for="cfg_limit_date_report" class="flex items-center col-span-12 md:col-span-2">Fecha corte
            rendiciones</label>
          <div class="col-span-12 md:col-span-4">
            <Calendar id="cfg_limit_date_report" name="cfg_limit_date_report" v-model="model.cfg_limit_date_report"
              dateFormat="dd/mm/yy" showIcon class="w-10/12" />
            <Message v-if="$form.cfg_limit_date_report?.invalid" severity="error" size="small" variant="simple">
              {{ $form.cfg_limit_date_report.error?.message }}
            </Message>
          </div> -->
                    <!-- Dias -->
                    <label for="cfg_dia_mes_rendition" class="flex items-center col-span-12 md:col-span-2">
                        Día del mes máximo para presentar la rendición
                    </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputNumber
                            name="cfg_dia_mes_rendition"
                            :useGrouping="false"
                            :max="99"
                            v-model="model.cfg_dia_mes_rendition"
                            class="w-10/12"
                        />
                    </div>
                    <!-- SLA rendición -->
                    <label v-if="false" for="sla" class="flex items-center col-span-12 md:col-span-2"> SLA rendición (días) </label>
                    <div v-if="false" class="col-span-12 md:col-span-4">
                        <InputNumber id="sla" name="sla" v-model="model.sla" :min="0" :max="99" showButtons class="w-10/12" />
                        <Message v-if="$form.sla?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.sla.error?.message }}
                        </Message>
                    </div>

                    <!-- Banco Nombre -->
                    <label for="bank_name" class="flex items-center col-span-12 md:col-span-2"> Banco Nombre </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="bank_name"
                            name="bank_name"
                            v-model="model.bank_name"
                            placeholder="Ingrese nombre del banco"
                            class="w-10/12"
                            maxlength="200"
                        />
                    </div>

                    <!-- Banco Cuenta -->
                    <label for="bank_account" class="flex items-center col-span-12 md:col-span-2"> Banco Cuenta </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="bank_account"
                            name="bank_account"
                            v-model="model.bank_account"
                            placeholder="Ingrese cuenta bancaria"
                            class="w-10/12"
                            maxlength="255"
                        />
                    </div>

                    <!-- Unidad de Negocio -->
                    <label for="business_unit" class="flex items-center col-span-12 md:col-span-2"> Unidad de Negocio </label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="business_unit"
                            v-model="model.business_unit_id"
                            optionLabel="company_name"
                            optionValue="id"
                            :options="listBusinessUnits"
                            placeholder="Seleccione una Unidad de Negocio"
                            class="w-10/12"
                        />
                    </div>

                    <!-- Estado -->
                    <label for="status" class="flex items-center col-span-12 md:col-span-2"> Estado </label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="status"
                            v-model="model.status"
                            optionLabel="name"
                            optionValue="code"
                            :options="estadoOptions"
                            placeholder="Seleccione estado"
                            class="w-10/12"
                        />
                    </div>

                    <!--                     <label for="manager_id" class="flex items-center col-span-12 md:col-span-2"> Jefe Directo </label>
                    <div class="col-span-12 md:col-span-4">
                        <Select
                            name="manager_id"
                            v-model="model.manager_id"
                            optionLabel="full_name"
                            optionValue="id"
                            :options="listEmpleados"
                            placeholder="Seleccione Jefe"
                            class="w-10/12"
                        />
                    </div> -->
                    <label for="manager_id" class="col-span-12 md:col-span-2 flex items-center">Jefe Directo</label>
                    <div class="col-span-12 md:col-span-4">
                        <AutoComplete
                            name="manager_id"
                            v-model="selectBossAutoValue"
                            :suggestions="bossFilteredValue"
                            optionLabel="full_name"
                            placeholder="-- Seleccionar --"
                            dropdown
                            display="chip"
                            :minLength="0"
                            :delay="0"
                            forceSelection
                            showClear
                            @complete="searchBoss"
                            @clear="onBossClear"
                            @item-select="onBossSelect"
                            @update:modelValue="onBossModelUpdate"
                            class="w-full"
                        />
                    </div>
                </Form>
            </template>
        </Card>
    </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import globals from '@/utils/globales';
import empledoModel from '@/modules/sap/models/EmpleadoModel';
import empleadoService from '@/modules/sap/services/EmpleadoService';
import businessUnitService from '@/modules/sap/services/BusinessUnitService';
import practicalAreaService from '@/modules/sap/services/PracticalAreaService';
import positionService from '@/modules/sap/services/PositionService';

import { useErrorHandler } from '@/composables/useErrorHandler';
import EmpleadoModel from '@/modules/sap/models/EmpleadoModel';
import EmployeeList from './EmployeeList.vue';
const { handleError } = useErrorHandler();

// Validación del formulario principal
const modelSchema = z.object({
    business_unit_id: z.number().min(1, { message: 'Unidad de negocio es requerido.' }).default(0),
    contact_name: z.string().min(1, { message: 'Nombre del Contacto  es requerido.' }).default(''),
    contact_email: z.string().min(1, { message: 'Email del Contacto.' }).default(''),
    bank_name: z.string().min(1, { message: 'Banco es requerido.' }).default(''),
    bank_account: z.string().min(1, { message: 'Cuenta bancaria es requerida.' }).default(''),
    estado: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default('')
});

// Referencias de estado
const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

// Datos del modelo y validación
const model = reactive<empledoModel>(new empledoModel());
const resolver = zodResolver(modelSchema);

const listBusinessUnits = ref([]);
const listEmpleados = ref([]);
const practicalArea = ref([]);
const positions = ref([]);

// Permisos y selección
const treeTableData = ref<any[]>([]);
const selectedPermissions = ref<Record<string, boolean>>({});

// Opciones de estado
const estadoOptions = globals.estadoOptions;

// Títulos dinámicos
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Empleado`);

const selectBossAutoValue = ref<any>(null);
const bossFilteredValue = ref<any[]>([]);
const idBossSelected = ref<number | null>(null);
type Boss = { manager_id: number | string; full_name: string };

// Montaje inicial
onMounted(async () => {
    const id = Number(route.params.id);
    try {
        loadBusinessUnit();
        await loadEmployes();
        //loadPraticalAreas();
        //loadPositions();
        if (id) {
            isEditMode.value = true;
            // 2) Cargar datos del rol
            await cargaDatosPorId(id);
            initializarModel();
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = (e as Error).message;
        handleError(e, 'Error al cargar datos iniciales');
    } finally {
        loading.value = false;
    }
});

// Inicialización para creación
function initializarModel() {
    model.estado = estadoOptions[0].code;
    initialValues.value = toRaw(model);
    selectedPermissions.value = {};
}

// Carga de datos de Unidades de negocio
async function loadBusinessUnit() {
    const resp = await businessUnitService.getAll();
    listBusinessUnits.value = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
}

//cargar empleados
async function loadEmployes() {
    const resp = await empleadoService.getAll();
    listEmpleados.value = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
}

// Carga de datos de Departamento areas practicas
async function loadPraticalAreas() {
    const resp = await practicalAreaService.getAll();
    const areas = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
    practicalArea.value = areas.map((area) => ({
        id: area.id,
        label: area.areaCode + ' - ' + area.areaName
    }));
}
// Carga de datos de Cargos
async function loadPositions() {
    const resp = await positionService.getAll();
    const position = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
    positions.value = position.map((position) => ({
        id: position.id,
        label: position.position_code + ' - ' + position.position_name
    }));
}

// Validación extra
function validate() {
    /*if (!model.last_name.trim() || model.last_name.trim().length < 5) {
      toast.add({
          severity: 'warn',
          summary: 'Advertencia',
          detail: 'El apellido debe tener al menos 5 caracteres',
          life: 4000
      });
      return false;
  }*/
    return true;
}
async function cargaDatosPorId(id) {
    const data = await empleadoService.getById(id);
    // idBossSelected.value = data.manager_id;
    //bossFilteredValue.value = data;

    if (!isEditMode.value == true) return;
    let found: Boss | null = null;
    if (listEmpleados.value?.length) {
        found = listEmpleados.value.find((b) => String(b.id) === String(data.manager_id)) ?? null;
    }
    if (found) {
        selectBossAutoValue.value = found;
    }

    Object.assign(model, new EmpleadoModel(data));
    initialValues.value = toRaw(model);
}
// Formularios
function submitForm() {
    console.log('handleSubmit');
    formRef.value?.submit();
}
function onFormSubmit({ valid }: { valid: boolean }) {
    if (valid) handleSubmit();
}

// Guardado principal + tabla intermedia
async function handleSubmit() {
    if (!validate()) return;

    try {
        const timestamp = new Date().toISOString();
        const raw = toRaw(model);
        const payload = {
            ...raw,
            ...(isEditMode.value
                ? { user_updated: 'system', date_updated: timestamp }
                : { user_created: 'system', date_created: timestamp })
        };

        if (isEditMode.value) {
            const empId = Number(route.params.id);
            await empleadoService.update(empId, payload);
        } else {
            await empleadoService.create(payload);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'configuracion-maestros-empleados' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

function onCancel() {
    router.push({ name: 'configuracion-maestros-empleados' });
}

async function onBossSelect(e) {
    const boss = e.value;

    resetClientSelection({ preserveTitle: true, preserveClient: true });
    selectBossAutoValue.value = boss;
    model.manager_id = boss.id;
}
function searchBoss(event) {
    const query = (event.query || '').toLowerCase();
    bossFilteredValue.value = listEmpleados.value.filter((c) => c.full_name.toLowerCase().startsWith(query)).slice(0, 10);
}
function onBossClear() {
    resetClientSelection();
}

function resetClientSelection(opts: { preserveTitle?: boolean; preserveClient?: boolean } = {}) {
    const { preserveTitle = false, preserveClient = false } = opts;
    if (!preserveClient) {
        selectBossAutoValue.value = null;
        model.manager_id = null;

        // props.form?.setValue?.('manage_id', null);
    }
}
function onBossModelUpdate(val: any) {
    if (val == null || (typeof val === 'string' && val.trim() === '')) {
        resetClientSelection();
    }
}
</script>
