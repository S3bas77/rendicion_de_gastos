<template>
    <!-- FORMULARIO EN 4 COLUMNAS -->
    <Form ref="formRef" @submit.prevent="onFormSubmit" class="grid grid-cols-12 gap-4">
        <!-- Cliente -->
        <label for="cliente" class="col-span-12 md:col-span-2 flex items-center">Ttitulo</label>
        <InputText v-model="expenseType" class="col-span-12 md:col-span-10" />
        <!-- Área Práctica -->
        <label for="area_practica" class="col-span-12 md:col-span-2 flex items-center max-h-[40px]">Detalle de solicitud 2</label>
        <Textarea
            id="descripcion"
            name="descripcion"
            v-model="selectClientAutoValue"
            placeholder="Ingrese el Detalle"
            fluid
            autoResize="true"
            class="col-span-12 md:col-span-10"
        />

        <label for="area_practica" class="col-span-12 md:col-span-2 flex items-center max-h-[40px]">Adjunto</label>
        <div class="col-span-12 md:col-span-10">
            <FileUpload mode="basic" name="demo[]" url="/api/upload" :multiple="true" :maxFileSize="10000000">
                <template #empty> </template>
            </FileUpload>
        </div>
    </Form>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import AutoComplete from 'primevue/autocomplete';
import Dropdown from 'primevue/dropdown';
import InputText from 'primevue/inputtext';
import Button from 'primevue/button';
import Indicador from './indicadorSolicitudGastos.vue';

// estado reactivo para los campos
const formRef = ref(null);
const selectClientAutoValue = ref(null);
const clientFilteredValue = ref([]);
const responsible = ref('');
const expenseType = ref('');
const projectsClient = ref([]);
const tipoServicioOptions = ref([]);

// modelo simplificado
const model = ref({
    proyecto_id: null,
    tipo_solicitud_id: null,
    area_practica_id: null,
    tipo_servicio_id: null
});

// datos de ejemplo (reemplaza con tus servicios)
const clientes = ref([
    { id: 1, label: 'Coca cola', responsible: 'Perla Cangrejo' },
    { id: 2, label: 'YPFB', responsible: 'Karen Plankton' },
    { id: 3, label: 'Fidalga', responsible: 'Calamardo Tentáculos' },
    { id: 4, label: 'Hipermaxi', responsible: 'Patricio Estrella' },
    { id: 5, label: 'ROHO', responsible: 'Bob Esponja' }
]);
const proyectos = ref([
    { id: 1, label: 'C001-Servicios legales 1', clienteid: 1 },
    { id: 6, label: 'C002-Servicio legales 2', clienteid: 1 },
    { id: 5, label: 'Y001-Servicio legales 1', clienteid: 2 },
    { id: 9, label: 'Y003-Servicio legales 3', clienteid: 2 }
]);
const expensesType = ref([
    { id: '1', name: 'Reembolsable' },
    { id: '2', name: 'No Reembolsable' }
]);
const requestType = ref([
    { id: '1', name: 'Anticipo a Empleado' },
    { id: '2', name: 'Fondo a Empleado' },
    { id: '3', name: 'Anticipo a proveedor' },
    { id: '4', name: 'Fondo a proveedor' }
]);
const depto = ref([
    { id: 1, name: 'Registros sanitario' },
    { id: 2, name: 'Registros cobros' },
    { id: 3, name: 'Recursos humanos' },
    { id: 4, name: 'Contabilidad' },
    { id: 5, name: 'Tesoreria' },
    { id: 6, name: 'Gerencia' },
    { id: 7, name: 'Riesgos' },
    { id: 8, name: 'Cobranzas' }
]);

// inicializar valores al montar
onMounted(() => {
    clientFilteredValue.value = clientes.value;
    tipoServicioOptions.value = proyectos.value;
    expenseType.value = expensesType.value[0].name;
});

// filtrar clientes en el autocomplete
function searchClients(event) {
    setTimeout(() => {
        if (!event.query.trim().length) {
            clientFilteredValue.value = [...clientes.value];
        } else {
            clientFilteredValue.value = clientes.value.filter((c) => c.label.toLowerCase().startsWith(event.query.toLowerCase()));
        }
    }, 250);
}

// al seleccionar cliente, actualizo proyectos y responsable
function onClientSelect(e) {
    const c = e.value;
    projectsClient.value = proyectos.value.filter((p) => p.clienteid === c.id);
    responsible.value = c.responsible;
}

// manejo de envío
function onFormSubmit() {
    console.log('Datos del formulario:', {
        cliente: selectClientAutoValue.value,
        proyecto: model.value.proyecto_id,
        responsable: responsible.value,
        tipoGasto: expenseType.value,
        tipoSolicitud: model.value.tipo_solicitud_id,
        areaPractica: model.value.area_practica_id,
        tipoServicio: model.value.tipo_servicio_id
    });
    // aquí tu lógica de guardado…
}
</script>
