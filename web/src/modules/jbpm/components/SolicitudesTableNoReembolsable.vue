<template>
    <DataTable
        dataKey="id"
        :value="processList"
        :loading="loading"
        lazy
        :ref="tableId"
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
        scroll-height="calc(100vh - 125px)"
        @lazyLoad="$emit('lazy-load', $event)"
    >
        <template #header>
            <div class="w-full">
                <div class="grid grid-cols-12 gap-6 !p-0 !m-0">
                    <div class="col-span-12 md:col-span-3 md:-ml-4">
                        <InputGroup>
                            <InputText v-model="filters.global.value" placeholder="Buscar..." />
                            <InputGroupAddon>
                                <Button icon="pi pi-search" severity="secondary" variant="text" />
                            </InputGroupAddon>
                        </InputGroup>
                    </div>

                    <!--<Dropdown
                        v-model="tipoGastoSeleccionado"
                        :options="expensesType"
                        optionLabel="name"
                        optionValue="id"
                        class="col-span-12 md:col-span-3"
                    />-->

                    <!--<div class="col-span-12 md:col-span-6 flex items-end justify-start md:justify-end gap-2">
                        <Button
                            label="Nueva Solicitud"
                            variant="outlined"
                            icon="pi pi-plus"
                            severity="primary"
                            class="col-span-12 md:col-span-2 !px-5 !py-2.5 !rounded-lg shadow border !border-(--color-white) [&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                            @click="newProcess()"
                        />
                    </div>
                    -->
                </div>
            </div>
        </template>

        <Column field="request_number" header="ID Sol." sortable class="min-w-42"> </Column>
        <Column field="register_date" header="Fecha Sol." sortable class="min-w-38">
            <template #body="{ data }"> {{ formatearFecha(data.register_date) }}</template>
            <!-- <template #body="{ data }">
              <router-link
                :to="{
                  name: 'JbpmProcessDetails',
                  state: {
                    containerId: data['container-id'],
                    processInstanceId: data['process-instance-id'],
                  },
                }"
                class="text-blue-600 hover:underline"
              >
                {{ data['process-instance-id'] }}
              </router-link>
            </template> -->
        </Column>
        <Column field="business_partner" header="Empresa" sortable class="min-w-60"> </Column>
        <Column field="title" header="Titulo Solicitud" sortable class="min-w-80"> </Column>
        <Column field="amount" header="Monto" sortable class="min-w-25">
            <template #body="{ data }"> {{ data.amount + ',00' }}</template>
        </Column>
        <Column field="priority" header="Prioridad" sortable class="min-w-10">
            <!--  <template #body="slotProps">
                <span :class="getSeverityClass(slotProps.data.priority)">
                    {{ slotProps.data.priority }}
                </span>
            </template> -->
        </Column>
        <!--  <Column field="prioridad" header="Prioridad" sortable style="min-width: 8rem"> </Column> -->
        <Column field="asigned_to" header="Asignado a" sortable class="min-w-60"> </Column>
        <Column field="sla" header="SLA" sortable class="min-w-32"> </Column>
        <Column field="status" header="Estado" sortable ortable class="min-w-40">
            <!--    <template #body="slotProps">
                <span :class="getEstadoClass(slotProps.data.status)">
                    {{ slotProps.data.status }}
                </span>
            </template> -->
        </Column>
        <Column frozen :exportable="false" header="" class="min-w-20">
            <template #body="{ data }">
                <Button
                    class="shadow !rounded-2xl"
                    icon="pi pi-search"
                    variant="text"
                    size="small"
                    severity="primary"
                    @click="editRequest(data)"
                    v-tooltip="'Editar Solicitud'"
                />
            </template>
        </Column>
    </DataTable>
</template>
<script setup>
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import InputText from 'primevue/inputtext';

const router = useRouter();
const selecteds = ref([]);

//const filters = ref({});
/* onMounted(() => {
    try {
        initFilters();
    } catch (e) {
        handleError(e, 'No se pudieron cargar los parámetros');
    }
}); */
// Props

const props = defineProps({
    tableId: String,
    processList: Array,
    loading: Boolean,
    rows: Number,
    first: Number,
    totalRecords: Number,
    filters: Object,
    sortField: String,
    sortOrder: Number
});
const tipoGastoSeleccionado = ref('Reembolsable');

const expensesType = ref([
    { id: 'Reembolsable', name: 'Gasto Servicio al cliente' },
    { id: 'No Reembolsable', name: 'Gasto Operativo Interno' }
]);

// Emits
const emit = defineEmits(['lazy-load', 'clear-filters']);

// Puedes mover esto a utilidades si deseas centralizar
const getEstadoTexto = (estado) => {
    switch (estado) {
        case 0:
            return 'Creado';
        case 1:
            return 'Activo';
        case 2:
            return 'Completado';
        case 3:
            return 'Abortado';
        default:
            return 'Desconocido';
    }
};

function editRequest(data) {
    /*  await ProcessInstances.processCreate(containerId.value, processId.value, variables)*/
    console.log('Editando solicitud', data);

    router.push({
        name: 'RequestEdit',
        params: { id: data.id }
    });
}

function formatearFecha(fechaRaw) {
    const fecha = new Date(fechaRaw);
    const year = String(fecha.getFullYear());
    const month = String(fecha.getMonth() + 1).padStart(2, '0');
    const day = String(fecha.getDate()).padStart(2, '0');
    const hours = String(fecha.getHours()).padStart(2, '0');
    const minutes = String(fecha.getMinutes()).padStart(2, '0');
    return `${day}/${month}/${year} ${hours}:${minutes}`;
}
function newProcess() {
    router.push({
        name: 'ProcessForm'
    });
}
function getSeverityClass(status) {
    switch (status) {
        case 'Baja':
            return 'estado estado-baja';
        case 'Media':
            return 'estado estado-media';
        case 'Alta':
            return 'estado estado-alta';
        case 'Crítica':
            return 'estado estado-critica';
        default:
            return 'estado';
    }
}

function getEstadoClass(estado_flujo) {
    const clases = {
        Borrador: 'estado_flujo estado-borrador',
        'Aprobacion Proyecto': 'estado_flujo estado-aprob-proy',
        'Aprobacion Area': 'estado_flujo estado-aprob-area',
        'Aprobacion Direccion': 'estado_flujo estado-aprob-dir',
        'Desembolso SAP': 'estado_flujo estado-sap',
        'Desembolso Banc WEB': 'estado_flujo estado-banc',
        Rendicion: 'estado_flujo estado-rendicion',
        'Aprobacion Cliente': 'estado_flujo estado-cliente',
        Conciliacion: 'estado_flujo estado-conciliacion',
        Liquidacion: 'estado_flujo estado-liquidacion',
        Reembolso: 'estado_flujo estado-reembolso',
        Concluido: 'estado_flujo estado-concluido',
        Rechazado: 'estado_flujo estado-rechazado',
        Eliminado: 'estado_flujo estado-eliminado'
    };
    return clases[estado_flujo] || 'estado_flujo';
}
</script>

<style scoped>
.estado {
    padding: 0.4em 0.8em;
    border-radius: 0.5em;
    font-weight: bold;
    color: white;
    display: inline-block;
    text-align: center;
}

.estado-baja {
    background-color: #4caf50; /* verde */
}
.estado-media {
    background-color: #ff9800; /* naranja */
}
.estado-alta {
    background-color: #f44336; /* rojo claro */
}
.estado-critica {
    background-color: #b71c1c; /* rojo oscuro */
}
/* flujo */
.estado_flujo {
    padding: 0.4em 0.8em;
    border-radius: 0.5em;
    font-weight: bold;
    color: white;
    display: inline-block;
    text-align: center;
}

.estado-borrador {
    background-color: #9e9e9e;
}
.estado-aprob-proy {
    background-color: #2196f3;
}
.estado-aprob-area {
    background-color: #03a9f4;
}
.estado-aprob-dir {
    background-color: #1e88e5;
}
.estado-sap {
    background-color: #4caf50;
}
.estado-banc {
    background-color: #2e7d32;
}
.estado-rendicion {
    background-color: #fb8c00;
}
.estado-cliente {
    background-color: #26a69a;
}
.estado-conciliacion {
    background-color: #fdd835;
    color: black;
}
.estado-liquidacion {
    background-color: #a1887f;
}
.estado-reembolso {
    background-color: #ab47bc;
}
.estado-concluido {
    background-color: #43a047;
}
.estado-rechazado {
    background-color: #e53935;
}
.estado-eliminado {
    background-color: #b71c1c;
}
</style>
