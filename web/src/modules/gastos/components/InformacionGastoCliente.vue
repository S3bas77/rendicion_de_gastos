<template>
    <!-- FORMULARIO EN 4 COLUMNAS -->
    <div class="grid grid-cols-12 gap-4">
        <!-- Cliente -->
        <label for="client_id" class="col-span-12 md:col-span-2 flex items-center">Cliente</label>
        <div class="col-span-12 md:col-span-4">
            <AutoComplete

                v-model="selectClientAutoValue"
                :suggestions="clientFilteredValue"
                optionLabel="customer_name"
                placeholder="-- Seleccionar --"
                dropdown
                display="chip"
                :minLength="0"
                :delay="0"
                forceSelection
                showClear
                @complete="searchClients"
                @clear="onClientClear"
                @item-select="onClientSelect"
                @update:modelValue="onClientModelUpdate"
                class="w-full"
                :disabled="props.readonly || (isEditMode && props.statusId != 1)"
            />
            <Message v-if="form?.client_id?.invalid" severity="error" size="small" variant="simple">
                {{ form?.client_id?.error?.message }}
            </Message>
        </div>
        <!-- Proyecto / Asunto -->
        <label for="project_id" class="col-span-12 md:col-span-2 flex items-center">Asunto</label>
        <div class="col-span-12 md:col-span-4">
            <Select
                name="project_id"
                v-model="model.project_id"
                :options="projectList"
                :optionLabel="(model) => `${model.Code} – ${model.Name}`"
                optionValue="ID"
                placeholder="-- Seleccionar --"
                class="w-full"
                @change="onProjectSelect"
                :disabled="props.readonly || (isEditMode && props.statusId != 1)"
            />
            <Message v-if="form?.project_id?.invalid" severity="error" size="small" variant="simple">
                {{ form?.project_id?.error?.message }}
            </Message>
        </div>

        <!-- Responsable -->
        <label for="respo" class="col-span-12 md:col-span-2 flex items-center">Responsable</label>
        <InputText v-model="model.responsible" class="col-span-12 md:col-span-4" disabled />
        <!-- Cliente solicitante (ejemplo de segundo autocomplete) -->
        <div class="col-span-12 md:col-span-5 !p-0 !m-0"></div>
        <label for="requesting_client" class="col-span-12 md:col-span-2 flex items-center">Contacto Cliente que Solicita Gasto</label>
        <div class="col-span-12 md:col-span-4">
            <AutoComplete

                v-model="selectClientProjectAutoValue"
                :suggestions="clientProjectFilteredValue"
                optionLabel="requesting_client_name"
                dataKey="id"
                :forceSelection="true"
                placeholder="-- Seleccione o ingrese un nombre para crear --"
                dropdown
                display="chip"
                showClear
                class="w-full"
                @complete="searchClientProject"
                @item-select="onClientSolicitanteSelect"
                :disabled="props.readonly || !model?.client_id || (isEditMode && props.statusId != 1)"
            >
                <template #option="{ option }">{{ option.requesting_client_name }}</template>
                <template #chip="{ value }">{{ value?.requesting_client_name }}</template>
            </AutoComplete>
            <Message v-if="form?.requesting_client_id?.invalid" severity="error" size="small" variant="simple">
                {{ form?.requesting_client_id?.error?.message }}
            </Message>
        </div>

        <!-- Título solicitud -->
        <div class="col-span-12 md:col-span-5 !p-0 !m-0"></div>
        <label for="title" class="col-span-12 md:col-span-2 flex items-center">Concepto del gasto</label>
        <div class="col-span-12 md:col-span-10">
            <Textarea
                name="title"
                v-model="model.title"
                class="w-full"
                maxlength="160"
                placeholder="Ingrese el concepto de la solicitud"
                :disabled="props.readonly || (isEditMode && props.statusId != 1)"
            />
            <!-- Contador -->
            <div class="text-right text-sm mt-1" :class="{
              'text-gray-500': (model.title?.length || 0) < 120,
              'text-yellow-500': (model.title?.length || 0) >= 120 && (model.title?.length || 0) < 140,
              'text-red-500': (model.title?.length || 0) >= 140
            }">
              {{ 160 - (model.title?.length || 0) }} caracteres restantes
            </div>
            <Message v-if="form?.title?.invalid" severity="error" size="small" variant="simple">
                {{ form?.title?.error?.message }}
            </Message>
        </div>

        <!-- Detalle Solicitud -->
        <label for="descripcion" class="col-span-12 md:col-span-2 flex items-center">Detalle del gasto </label>
          <Textarea
              v-model="model.description"
              placeholder="Ingrese el Detalle"
              maxlength="1000"
              fluid
              class="col-span-12 md:col-span-10"
              :disabled="props.readonly || (isEditMode && props.statusId != 1)"
          />

        <!-- 🔸 Bloque condicional: mensaje + checkbox -->
        <div v-if="excepcion.requiere" class="col-span-12 md:col-span-10">
            <Message severity="warn" size="small" variant="simple" class="mb-2">
                <!-- Si hay varios detalles, mostrarlos como lista -->
                <template v-if="excepcion.detalles && excepcion.detalles.length > 1">
                    <ul class="list-disc ml-5">
                        <li v-for="(detalle, index) in excepcion.detalles" :key="index">{{ detalle }}</li>
                    </ul>
                </template>
                <!-- Si solo hay uno, mostrarlo directamente -->
                <template v-else>
                    {{ excepcion.mensaje || excepcion.detalles?.[0] }}
                </template>
            </Message>

            <!-- Checkbox para solicitar excepción -->
            <div class="flex items-center mt-2">
                <Checkbox
                    v-model="model.is_exception"
                    :binary="true"
                    inputId="solicitar_excepcion"
                    :disabled="props.readonly || (isEditMode && props.statusId != 1)"
                />
                <label for="solicitar_excepcion" class="ml-2 text-sm">Solicitar excepción</label>
            </div>
        </div>
    </div>
</template>
<style>
iframe {
    width: 100%;
    height: 80vh;
}
.preview-wrapper {
    width: 100%;
    height: 100%;
}
/* Asegúrate de que no haya paddings extra en el diálogo */
.vue-files-preview {
    text-align: center;
    align-items: center;
    align-content: center;
}
</style>
<script setup lang="ts">
import { z } from 'zod';
import { reactive, ref, onMounted, onBeforeUnmount, watch, watchEffect, toRefs, inject } from 'vue';

// PrimeVue Components
import AutoComplete from 'primevue/autocomplete';

import InputText from 'primevue/inputtext';
import Textarea from 'primevue/textarea';

// @ts-ignore
import Indicador from './IndicadorSolicitudGastos.vue';
// @ts-ignore
import customerService from '@/modules/sap/services/CustomerService';
// @ts-ignore
import projectsService from '@/modules/sap/services/ProjectService';
// @ts-ignore
import requetingClientService from '@/modules/gastos/services/RequestingClientServices';
// @ts-ignore
import { validateClientAmount } from '@/modules/gastos/services/ProcesosService';


const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');

//const emit = defineEmits(['update:modelValue']);

const clientId = ref(null);
const customerList = ref(null);
const selectClientAutoValue = ref(null);
const clientFilteredValue = ref([]);

const projectList = ref([]); //lista de proyectos

const listClientProject = ref([]); // lista de clientes solicitantes
const clientProjectFilteredValue = ref([]); // filtro para autocomplete de clientes solicitantes
const selectClientProjectAutoValue = ref(null); // Cliente solicitante seleccionado

const selectedResponsibleProject = ref('');

const registerSchema = inject<(s: any | null) => void>('formSchema:cliente', () => {});

const excepcion = ref({ requiere: false, mensaje: '', detalles: [] });

async function validarMontoCliente(clienteId: any, monto: any) {
    // Validaciones básicas antes de llamar al backend
    if (!clienteId || clienteId <= 0) {
        excepcion.value = { requiere: false, mensaje: '', detalles: [] };
        console.warn('Cliente inválido para validación');
        return;
    }

    if (monto == null || isNaN(monto) || Number(monto) <= 0) {
        excepcion.value = { requiere: false, mensaje: '', detalles: [] };
        console.warn('Monto inválido para validación');
        return;
    }

    try {
        const data = await validateClientAmount(clienteId, user.employee.id,Number(monto));

        excepcion.value.requiere = data?.valid === false;
        excepcion.value.mensaje = data?.details?.[0] || '';
        excepcion.value.detalles = Array.isArray(data?.details) ? data.details : [];

        console.log('✅ Validación monto-cliente:', excepcion.value);
    } catch (error: any) {
        console.error('❌ Error al validar monto cliente:', error);
        excepcion.value.requiere = true;
        excepcion.value.mensaje = error?.message || 'Error al validar la solicitud.';
        excepcion.value.detalles = [];
    }
}

// Esquema
const localSchema = z.object({
    // client_id: z.any().refine((v) => !!(v && (v.id ?? v.value)), { message: 'Selecciona un cliente' }),
    client_id: z.preprocess((v) => (v == null ? '' : String(v)), z.string().min(1, 'Selecciona un cliente')),
    project_id: z.preprocess((v) => (v == null ? '' : String(v)), z.string().min(1, 'Selecciona un asunto')),
    business_unit_id: z.preprocess((v) => (v == null ? '' : String(v)), z.string().min(1, 'Selecciona una unidad de negocio')),

    requesting_client_id: z.preprocess((v) => (v == null ? '' : String(v)), z.string().min(1, 'Debe seleccionar el solicitante.')),
    //requesting_client_id: z.string().min(1, { message: 'Debe seleccionar el solicitante.' }).default(''),
    title: z.string().min(1, 'Debe ingresar o modifcar el titulo').default('')
});

type Modelo = { client_id?: number; business_unit_id?: number; project_id?: number | string | null };
type Cliente = { id: number | string; business_unit_id: number | string; customer_sap_code: number | string; customer_name: string };

const model = defineModel<Modelo>('model', { local: true });
const props = defineProps<{
    form: any;
    isEditMode?: boolean;
    statusId?: number | null;
    readonly?: boolean;
}>();

const { form } = toRefs(props);

let nextCode = 1;

onMounted(async () => {
    registerSchema?.(localSchema);
    await loadCustomers();

    if (!props.isEditMode) return;
    const clienteID = model.value?.client_id;

    if (clienteID == null || clienteID === '') return;

    let found: Cliente | null = null;
    if (customerList.value?.length) {
        found = customerList.value.find((b) => String(b.id) === String(clienteID)) ?? null;
    }

    if (found) {
        selectClientAutoValue.value = found;

        await Promise.all([
            loadProjects(found.customer_sap_code),
            loadClientRequesting(found.id) // ← esto termina antes de la siguiente línea
        ]);

        // model.value.client_id = found.customer_sap_code;
        if (props.isEditMode && model.value.project_id) {
            props.form?.setValue?.('project_id', String(model.value.project_id));
            onProjectSelect({ value: model.value.project.ID });
        }

        props.form?.setValue?.('client_id', found);

        const rid = model.value?.requesting_client_id;
        selectClientProjectAutoValue.value = (listClientProject.value ?? []).find((x) => String(x.id) === String(rid)) ?? null;
    }
});

onBeforeUnmount(() => registerSchema?.(null));

async function loadCustomers() {
    const response = await customerService.getAll('A');
    customerList.value = response;
    clientFilteredValue.value = response;
}

async function loadProjects(sapCode) {
    const response = await projectsService.getBySapCodeClient(sapCode);
    projectList.value = response;
}

async function loadClientRequesting(id) {
    try {
        const response = await requetingClientService.getByClientProjectId(id);
        listClientProject.value = response;
        clientProjectFilteredValue.value = response;
    } catch (error) {
        console.log('error:', error);
        if (error.response && error.response.status === 404) {
            console.error('No se encontró el proyecto del cliente con ID:', id);
            listClientProject.value = [];
        }
    }
}

// Función de autocomplete
function searchClients(event) {
    const query = (event.query || '').toLowerCase();
    clientFilteredValue.value = customerList.value.filter((c) => c.customer_name.toLowerCase().startsWith(query)).slice(0, 10);
}

function onClientModelUpdate(val: any) {
    if (val == null || (typeof val === 'string' && val.trim() === '')) {
        resetClientSelection();
    }
}

function onClientClear() {
    resetClientSelection();
}

async function onClientSelect(e) {
    const cliente = e.value;

    // Limpia solo derivados (no borres título ni client_id)
    resetClientSelection({ preserveTitle: true, preserveClient: true });

    // v-model del Autocomplete
    selectClientAutoValue.value = cliente;

    // Sincroniza modelo y store del Form *de inmediato*
    model.value.client_id = cliente.id;
    props.form?.setValue?.('client_id', String(cliente.id));
    /*poner sufijo al Titulo
    if (props.isEditMode) {
        model.value.title = cliente.customer_name + ' - ' + model.value.title;
    } else {
        model.value.title = cliente.customer_name + ' - ';
    }
    props.form?.setValue?.('title', cliente.customer_name);
    form.value?.title?.setValue?.(cliente.customer_name);
    */

    // Limpia solicitante en modelo y Form
    model.value.requesting_client_id = '';
    props.form?.setValue?.('requesting_client_id', '');

    // Cargas en paralelo (no bloquees la UI ni la validación)
    clientId.value = cliente.id;
    loadProjects(cliente.customer_sap_code);
    loadClientRequesting(cliente.id);
}

function resetClientSelection(opts: { preserveTitle?: boolean; preserveClient?: boolean } = {}) {
    const { preserveTitle = false, preserveClient = false } = opts;

    if (!preserveClient) {
        selectClientAutoValue.value = null;
        model.value.client_id = null; // <-- Solución
        props.form?.setValue?.('client_id', null); // <-- Solución
    }

    if (!preserveTitle) {
        model.value.title = '';
        props.form?.setValue?.('title', '');
    }

    // Derivados del cliente
    model.value.project_id = '';
    props.form?.setValue?.('project_id', '');

    model.value.responsible = '';
    model.value.responsible_project_id = null;

    projectList.value = [];

    // Solicitante
    listClientProject.value = [];
    clientProjectFilteredValue.value = [];
    selectClientProjectAutoValue.value = null;
    form.requesting_client_id = '';
    props.form?.setValue?.('requesting_client_id', '');
}

function searchClientProject(event) {
    const query = (event.query || '').toLowerCase();
    const matches = listClientProject.value.filter((c) => c.requesting_client_name.toLowerCase().includes(query)).slice(0, 10);

    if (matches.length === 0 && query !== '') {
        clientProjectFilteredValue.value = [
            { id: 'new', requesting_client_name: `Crear "${event.query}"`, isNew: true, newName: event.query }
        ];
    } else {
        clientProjectFilteredValue.value = matches;
    }
}

// Al seleccionar cliente solicitante (si es distinto)
// Crear Nuevo Cliente y Cargarlo
async function onClientSolicitanteSelect(e) {
    const c = e.value;

    if (c.isNew) {
        if (!c.newName || c.newName.trim() === '') {
            console.warn('No se puede crear un cliente solicitante sin nombre');
            return;
        }

        if (props.isEditMode) {
            clientId.value = model.value.client_id;
        }

        const newClient = await requetingClientService.create({
            client_project_id: clientId.value,
            requesting_client_name: c.newName,
            status: 'A'
        });

        selectClientProjectAutoValue.value = newClient;
        model.value.requesting_client_id = newClient.id ?? null;
        await loadClientRequesting(clientId.value);
    } else {
        selectClientProjectAutoValue.value = c;
        model.value.requesting_client_id = c.id ?? null;
        props.form?.setValue?.('requesting_client_id', String(c.id ?? ''));
    }
}

// @ts-ignore
function onProjectSelect(e) {
    const selectedCodeId = e.value;

    // Validar si se ha seleccionado un proyecto válido
    if (!selectedCodeId) {
        console.error('No se ha seleccionado un proyecto válido');
        return;
    }
    // Buscar el proyecto en la lista de proyectos
    const selectedProject = projectList.value.find((p) => p.ID === selectedCodeId);

    // Verificar si el proyecto seleccionado es válido
    if (!selectedProject) {
        console.error(`Proyecto con ID ${selectedCodeId} no encontrado en la lista`);
        return;
    }

    // Validación de datos del proyecto
    if (!selectedProject.CompanyDB) {
        console.warn('El proyecto seleccionado no tiene CompanyDB definido');
    }

    if (!selectedProject.UAbogadoEncargado) {
        console.warn('El proyecto seleccionado no tiene responsable asignado');
    }

    // Asignar valores al modelo
    model.value.project_id = selectedCodeId;

    // Validar CompanyDB antes de asignar
    model.value.business_unit_id = toIntOrNull(selectedProject?.CompanyDB) ?? 1; // Si CompanyDB no es válido, asigna 1 por defecto

    // Asignar responsable del proyecto
    model.value.responsible = selectedProject?.UAbogadoEncargado || ''; // Asignar valor o vacío si no está definido

    // Asignar ID del responsable del proyecto
    model.value.responsible_project_id = selectedProject?.responsible_id ?? null; // Si no tiene responsable_id, asigna null

    // Asegurarse de que todos los valores importantes estén presentes
    if (!model.value.project_id || !model.value.business_unit_id || !model.value.responsible) {
        console.error('Faltan datos importantes del proyecto:', model.value);
    }
}

const toIntOrNull = (v) => {
    const n = Number.parseInt((v ?? '').toString().trim(), 10);
    return Number.isNaN(n) ? null : n;
};

watch(
    () => [model.value?.client_id, model.value?.amount],
    async ([clienteId, monto], [oldCliente, oldMonto]) => {
        if (clienteId === oldCliente && monto === oldMonto) return;
        await validarMontoCliente(clienteId, monto);
    }
);
</script>
