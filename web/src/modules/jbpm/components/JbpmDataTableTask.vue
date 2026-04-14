<template>
    <div class="p-4 bg-white shadow-md rounded">
        <DataTable :value="solicitudes" responsiveLayout="scroll" :paginator="true" :rows="5" class="w-full text-sm">
            <Column field="id" header="ID Sol." style="min-width: 8rem" />
            <Column field="tarea" header="Tarea" style="min-width: 12rem">
                <template #body="{ data }">
                    <router-link
                        :to="{
                            name: 'JbpmTask',
                            state: {
                                taskId: data['task-id'],
                                estado: data['estado'],
                                taskConstainerId: data['task-container-id'],
                                taskName: data['task-name'],
                                processDefInstanceId: data['task-proc-def-id'],
                                processInstanceId: data['task-proc-inst-id']
                            }
                        }"
                        class="text-blue-600 hover:underline"
                    >
                        {{ data['tarea'] }}
                    </router-link>
                </template>
            </Column>
            <Column field="obs" header="Observaciones" style="min-width: 12rem" />
            <Column field="agente" header="Agente" style="min-width: 10rem" />
            <Column field="area" header="Area" style="min-width: 10rem" />
            <Column field="estado" header="Estado" style="min-width: 8rem">
                <template #body="{ data }">
                    <span :class="estadoClase(data.estado)" class="px-2 py-1 rounded font-medium text-xs">
                        {{ data.estado }}
                    </span>
                </template>
            </Column>
            <!-- <Column :exportable="false" style="width: 50px">
                <template #body="{ data }">
                    <div class="flex gap-2">
                        <Button
                            icon="pi pi-file-edit"
                            class="p-button-sm p-button-text p-button-primary"
                            @click="editTask(data)"
                            v-tooltip="'Revisar Solicitud'"
                        />
                        <Button
                            icon="pi pi-trash"
                            class="p-button-sm p-button-text p-button-danger"
                            @click="eliminarRegistro(data)"
                            v-tooltip="'Eliminar Solicitud'"
                        />
                    </div>
                </template>
            </Column> -->
        </DataTable>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';

const router = useRouter();
// Datos simulados
const solicitudes = ref([
    {
        id: 10001,
        tarea: 'Revision solicitud',
        obs: 'Detallar gastos',
        agente: 'Juan Pérez',
        area: 'Contabilidad',
        estado: 'Observado'
    },
    {
        id: 10002,
        tarea: 'Registro solicitud',
        obs: 'No cumple con los parametros de solicitud',
        agente: 'Juan Pérez',
        area: 'Direccion',
        estado: 'Rechazado'
    },
    {
        id: 10003,
        tarea: 'Registro solicitud',
        obs: 'No cumple con las politicas de desembolso',
        agente: 'Juan Pérez',
        area: 'Tesoreria',
        estado: 'Rechazado'
    },
    {
        id: 10004,
        tarea: 'Aprobacion solicitud',
        obs: 'No cumple con las politicas de desembolso',
        agente: 'Juan Pérez',
        area: 'Tesoreria',
        estado: 'Pen. Aprobacion'
    }
]);

// Estilo visual para estados
function estadoClase(estado) {
    switch (estado) {
        case 'Observado':
            return 'bg-yellow-100 text-yellow-800';
        case 'Completado':
            return 'bg-green-100 text-green-800';
        case 'Rechazado':
            return 'bg-red-100 text-red-800';
        default:
            return 'bg-gray-100 text-gray-800';
    }
}
function editTask(data) {
    /*  await ProcessInstances.processCreate(containerId.value, processId.value, variables)*/
    console.log('Editando solicitud', data);

    router.push({
        name: 'RequestEdit',
        params: { id: data.id }
    });
}
</script>
