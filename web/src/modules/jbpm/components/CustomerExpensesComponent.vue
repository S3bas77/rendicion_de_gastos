<template>
    <!-- FORMULARIO EN 4 COLUMNAS -->
    <Form ref="formRef" @submit.prevent="onFormSubmit" class="grid grid-cols-12 gap-4">
        <!-- DASHBOARD DE INDICADORES (SIN CAMBIOS) -->
        <div class="col-span-12 grid grid-cols-12 md:grid-cols-2 2xl:grid-cols-4 gap-6 pb-2">
            <Indicador
                title="Mora factura"
                :monto="7350"
                subtitulo1="Facturas vencidas: 5"
                subtitulo2="Días atraso: 70"
                colorBase="red-600"
                icon="pi pi-clock"
            />
            <Indicador
                title="Mora notas de débito"
                :monto="10350"
                subtitulo1="Notas vencidas: 3"
                subtitulo2="Días atraso: 45"
                colorBase="surface-700"
                icon="pi pi-clock"
            />
            <Indicador
                title="Límite de gastos cliente"
                :monto="600"
                subtitulo1="Límite de gastos: Bs 3.000,00"
                subtitulo2=""
                colorBase="surface-700"
                icon="pi pi-dollar"
            />
            <Indicador
                title="Gastos acumulados solicitante"
                :monto="1500"
                subtitulo1="Límite de gastos: Bs 1.500,00"
                subtitulo2=""
                colorBase="surface-700"
                icon="pi pi-dollar"
            />
        </div>

        <!-- Cliente -->
        <label for="cliente" class="col-span-12 md:col-span-2 flex items-center">Cliente</label>
        <AutoComplete
            id="cliente"
            v-model="model.cliente"
            :suggestions="clientFilteredValue"
            optionLabel="label"
            placeholder="-- Seleccionar --"
            dropdown
            display="chip"
            @complete="searchClients"
            @item-select="onClientSelect"
            showClear
            class="col-span-12 md:col-span-4 w-full"
        />

        <!-- Proyecto / Asunto -->
        <label for="proyecto" class="col-span-12 md:col-span-2 flex items-center">Asunto</label>
        <Dropdown
            id="proyecto"
            v-model="model.proyecto_id"
            :options="projectsClient"
            optionLabel="label"
            optionValue="id"
            placeholder="-- Seleccionar --"
            class="col-span-12 md:col-span-4"
        />

        <!-- Responsable -->
        <label for="responsable" class="col-span-12 md:col-span-2 flex items-center">Responsable</label>
        <InputText id="responsable" v-model="model.responsable" class="col-span-12 md:col-span-4" readonly />

        <!-- Cliente solicitante (ejemplo de segundo autocomplete) -->
        <div class="col-span-12 md:col-span-5 !p-0 !m-0"></div>
        <label for="cliente2" class="col-span-12 md:col-span-2 flex items-center">Cliente solicitante</label>
        <AutoComplete
            id="cliente2"
            v-model="model.clienteSolicitante"
            :suggestions="clientFilteredValue"
            optionLabel="label"
            placeholder="-- Seleccionar --"
            dropdown
            display="chip"
            @complete="searchClients"
            @item-select="onClientSolicitanteSelect"
            showClear
            class="col-span-12 md:col-span-4 w-full"
        />

        <!-- Título solicitud -->
        <div class="col-span-12 md:col-span-5 !p-0 !m-0"></div>
        <label for="titulo" class="col-span-12 md:col-span-2 flex items-center">Concepto del gasto</label>
        <InputText
            id="titulo"
            v-model="model.titulo"
            class="col-span-12 md:col-span-10"
            placeholder="Ingrese el concepto de la solicitud"
        />

        <!-- Detalle Solicitud -->
        <label for="descripcion" class="col-span-12 md:col-span-2 flex items-center">Detalle Solicitud</label>
        <Textarea
            id="descripcion"
            v-model="model.descripcion"
            placeholder="Ingrese el Detalle"
            fluid
            autoResize="true"
            class="col-span-12 md:col-span-10"
        />

        <!-- Adjuntos -->
        <label for="adjunto" class="col-span-12 md:col-span-2 flex items-center">Adjunto</label>
        <div class="col-span-12 md:col-span-4">
            <FileUpload
                id="adjunto"
                v-model="model.adjuntos"
                mode="basic"
                name="files[]"
                url="/api/upload"
                :multiple="true"
                :maxFileSize="10000000"
            >
                <template #empty>Selecciona archivos</template>
            </FileUpload>
        </div>
    </Form>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue';

// PrimeVue Components
import AutoComplete from 'primevue/autocomplete';
import Dropdown from 'primevue/dropdown';
import InputText from 'primevue/inputtext';
import Textarea from 'primevue/textarea';
import FileUpload from 'primevue/fileupload';
import Button from 'primevue/button';

// Tu componente de indicadores
import Indicador from './indicadorSolicitudGastos.vue';

// Datos de ejemplo (reemplaza con tu servicio si los obtienes vía API)
const clientes = [
    { id: 1, label: 'Arturo Cuellar', responsible: 'Luis Rodríguez' },
    { id: 2, label: 'María López', responsible: 'Carlos Martínez' },
    { id: 3, label: 'Juan Pérez', responsible: 'Ana Rodríguez' },
    { id: 4, label: 'Carla Fernández', responsible: 'Luis Morales' },
    { id: 5, label: 'José García', responsible: 'María Suárez' }
];
const proyectos = [
    { id: 1, label: 'C001-Servicios legales 1', clienteid: 1 },
    { id: 6, label: 'C002-Servicio legales 2', clienteid: 1 },
    { id: 5, label: 'Y001-Servicio legales 1', clienteid: 2 },
    { id: 9, label: 'Y003-Servicio legales 3', clienteid: 2 }
];
const expensesType = [
    { id: '1', name: 'Reembolsable' },
    { id: '2', name: 'No Reembolsable' }
];
const requestType = [
    { id: '1', name: 'Anticipo a Empleado' },
    { id: '2', name: 'Fondo a Empleado' },
    { id: '3', name: 'Anticipo a proveedor' },
    { id: '4', name: 'Fondo a proveedor' }
];
const depto = [
    { id: 1, name: 'Registros sanitario' },
    { id: 2, name: 'Registros cobros' },
    { id: 3, name: 'Recursos humanos' },
    { id: 4, name: 'Contabilidad' },
    { id: 5, name: 'Tesoreria' },
    { id: 6, name: 'Gerencia' },
    { id: 7, name: 'Riesgos' },
    { id: 8, name: 'Cobranzas' }
];

// Modelo reactivo con valores iniciales
const model = reactive({
    cliente: null,
    proyecto_id: null,
    responsable: '',
    clienteSolicitante: null,
    titulo: '',
    descripcion: '',
    adjuntos: [],
    tipo_solicitud_id: null,
    tipo_servicio_id: null,
    area_practica_id: null
});

// Estados para autocomplete y dropdowns
const clientFilteredValue = ref([]);
const projectsClient = ref([]);
const tipoServicioOptions = ref([]);
const formRef = ref(null);

onMounted(() => {
    // Inicializa sugerencias de clientes
    clientFilteredValue.value = [...clientes];

    // Inicializa listas de proyectos y servicio
    tipoServicioOptions.value = [...proyectos];

    // Asigna defaults basados en la primera opción disponible
    if (clientes.length) {
        model.cliente = clientes[0];
        model.responsable = clientes[0].responsible;
        // Filtra proyectos según ese cliente
        projectsClient.value = proyectos.filter((p) => p.clienteid === clientes[0].id);
    }
    model.clienteSolicitante = clientes[0] || null;

    if (expensesType.length) {
        model.tipo_solicitud_id = expensesType[0].id;
    }
    if (requestType.length) {
        model.tipo_servicio_id = requestType[0].id;
    }
    if (depto.length) {
        model.area_practica_id = depto[0].id;
    }
    // **Asigna proyecto inicial** si hay alguno
    if (projectsClient.value.length) {
        model.proyecto_id = projectsClient.value[0].id;
    }
});

// Función de autocomplete
function searchClients(event) {
    const query = event.query?.toLowerCase() || '';
    clientFilteredValue.value = query ? clientes.filter((c) => c.label.toLowerCase().startsWith(query)) : [...clientes];
}

// Al seleccionar cliente principal
function onClientSelect(e) {
    const c = e.value;
    model.responsable = c.responsible;
    // actualiza proyectos disponibles
    projectsClient.value = proyectos.filter((p) => p.clienteid === c.id);
    // limpia selección de proyecto si no corresponde
    if (model.proyecto_id && !projectsClient.value.some((p) => p.id === model.proyecto_id)) {
        model.proyecto_id = null;
    }
}

// Al seleccionar cliente solicitante (si es distinto)
function onClientSolicitanteSelect(e) {
    model.clienteSolicitante = e.value;
}

// Envío de formulario
function onFormSubmit() {
    console.log('Datos del formulario:', { ...model });
    // aquí lógica para guardar o llamar tu API
}
</script>
