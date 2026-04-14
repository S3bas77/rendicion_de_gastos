<template>
    <Breadcrumb
        :home="{
            icon: 'pi pi-home',
            route: '/'
        }"
        :model="[{ label: 'Gastos' }, { label: 'Tareas' }, { label: 'Listado' }]"
        style="padding-bottom: 1rem; background: transparent"
    />
    <Card>
        <template #title>Aprobación solicitud</template>
        <template #subtitle>                <!-- Cabecera -->
                <div class="flex justify-between items-center border-b pb-2">
                    <label class="font-semibold text-xl">Solicitud N°: {{ solicitud.codigo_solicitud }}</label>
                    <span class="font-semibold text-gray-500">Estado:  {{ estado }}</span>
                </div></template>
        <template #content>
            <div class="p-6 space-y-6 bg-white rounded shadow-md text-sm">

                <!-- Datos generales -->
                <div class="grid grid-cols-12 gap-4">
                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Fecha Solicitud</label>
                        <div>{{ solicitud.fecha_solicitud }}</div>
                    </div>

                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Fecha Rendición</label>
                        <div>{{ solicitud.fecha_rendicion }}</div>
                    </div>

                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Unidad de negocio</label>
                        <div>{{ solicitud.unidad_negocio }}</div>
                    </div>

                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Regional</label>
                        <div>{{ solicitud.regional }}</div>
                    </div>
                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Registrado por</label>
                        <div>Juan Perez</div>
                    </div>
                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Registrado para</label>
                        <div>Juan Perez</div>
                    </div>
                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Cuenta bancaria</label>
                        <div>2233465676879789</div>
                    </div>
                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Medio de pago</label>
                        <div>Transferencia</div>
                    </div>

                    <!-- Continúa con otros campos similares... -->

                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Importe</label>
                        <div>Bs {{ solicitud.monto.toLocaleString() }}</div>
                    </div>

                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Prioridad</label>
                        <div>{{ solicitud.prioridad }}</div>
                    </div>
                    <div class="col-span-6 md:col-span-3">
                        <label class="text-gray-500">Fecha Rendición</label>
                        <div>{{ solicitud.fecha_rendicion }}</div>
                    </div>
                </div>

                <!-- Indicadores visuales de Mora -->
                <div class="mt-4">
                    <h3 class="font-bold text-red-700 mb-2">Mora</h3>
                    <div class="grid grid-cols-3 gap-4">
                        <div :class="boxClass(solicitud.dias_mora > 60)">{{ solicitud.dias_mora }} > 60</div>
                        <div class="bg-red-600 text-white px-3 py-1 rounded">Bs {{ solicitud.monto.toLocaleString() }}</div>
                        <div :class="boxClass(solicitud.gasto_real < solicitud.limite_gasto, true)">
                            Bs {{ solicitud.gasto_real.toLocaleString() }} > Bs {{ solicitud.limite_gasto.toLocaleString() }}
                        </div>
                    </div>
                </div>

                <!-- Formulario de Aprobación -->
                <div v-if="estado=='Pen. Aprobacion'" class="border-t pt-4">
                    <label class="font-semibold text-xl">Formulario de Aprobación</label>
                    <div class="grid grid-cols-12 gap-4">
                        <div class="col-span-12">
                            <label class="text-gray-600 mb-1 block">Observaciones</label>
                            <Textarea v-model="observacion" rows="3" class="w-full" />
                        </div>
                        <div  class="col-span-12 flex justify-end gap-2">
                            <Button label="Modificar" icon="pi pi-pencil" severity="warning" />
                            <Button label="Rechazar" icon="pi pi-times" severity="danger" />
                            <Button label="Aprobar" icon="pi pi-check" severity="success" />
                        </div>
                    </div>
                </div>
                <div v-if="estado=='Observado'" class="border-t pt-4">

                    <div class="grid grid-cols-12 gap-4">
                        <div class="col-span-12">
                            <label class="text-gray-600 mb-1 block">Observaciones</label>
                            <label class="text-gray-600 mb-1 block">La Solicitud fue observada por favor revise datos faltantes</label>

                        </div>
                        <div  class="col-span-12 flex justify-end gap-2">
                            <Button label="Modificar Solicitud" icon="pi pi-pencil" severity="warning" @click="editTask(solicitud)" />
                        </div>
                    </div>
                </div>
                 <div v-if="estado=='Rechazado'" class="border-t pt-4">

                    <div class="grid grid-cols-12 gap-4">
                        <div class="col-span-12">
                            <label class="text-gray-600 mb-1 block">Observaciones</label>
                            <label class="text-gray-600 mb-1 block">La Solicitud fue rechazada por favor revise datos faltantes</label>

                        </div>
                        <div  class="col-span-12 flex justify-end gap-2">
                            <Button label="Finalizar" icon="pi pi-pencil" severity="warning" @click="editTask(solicitud)" />
                        </div>
                    </div>
                </div>
            </div>
        </template>
    </Card>
</template>

<script setup>
import { ref } from 'vue';
import Button from 'primevue/button';
import Textarea from 'primevue/textarea';
import { useRouter } from 'vue-router';

const router = useRouter();

const estado = window.history.state?.estado
const solicitud = ref({
    id:1111,
    codigo_solicitud: '0000000',
    fecha_solicitud: '28/05/2025',
    fecha_rendicion: '28/05/2025',
    unidad_negocio: 'Unidad 1',
    regional: 'La Paz',
    monto: 5000,
    moneda: '$us.',
    prioridad: 'Alta',
    dias_mora: 70,
    gasto_real: 1000,
    limite_gasto: 3000
});

const observacion = ref('');

function boxClass(condicion, verdeSiCumple = false) {
    return condicion
        ? 'bg-red-600 text-white font-bold px-3 py-1 rounded text-center'
        : verdeSiCumple
          ? 'bg-green-500 text-white font-bold px-3 py-1 rounded text-center'
          : 'bg-red-600 text-white font-bold px-3 py-1 rounded text-center';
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
