<template>
    <div>
        <div class="card">
            <Toolbar class="mb-6">
                <template #start>
                    <Button label="Nuevo" icon="pi pi-plus" severity="secondary" class="mr-2" @click="nuevaOperacion" />
                </template>
            </Toolbar>
            <DataTable :value="operaciones" :loading="cargando" dataKey="id">
                <Column field="id" header="ID" />
                <Column field="title" header="Título" />
                <Column field="description" header="Descripción" />
                <Column field="container_id" header="Container ID" />
                <Column field="process_id" header="Process ID" />
                <Column field="status" header="Activo">
                    <template #body="slotProps">
                        <Tag :value="slotProps.data.status==='A' ? 'Sí' : 'No'" :severity="slotProps.data.status==='A' ? 'success' : 'danger'" />
                    </template>
                </Column>
                <Column header="Acciones">
                    <template #body="slotProps">
                        <Button icon="pi pi-pencil" class="p-button-text" @click="editarOperacion(slotProps.data)" />
                    </template>
                </Column>
            </DataTable>
            <Dialog v-model:visible="mostrarDialogo" header="Operación" modal>
                <form @submit.prevent="guardarOperacion">
                    <div class="flex flex-col gap-6">
                        <div class="field col-12">
                            <label for="titulo">Título</label>
                            <InputText v-model="form.titulo" class="w-full" />
                        </div>

                        <div class="field col-12">
                            <label for="descripcion">Descripción</label>
                            <InputText v-model="form.descripcion" class="w-full" />
                        </div>

                        <div class="field col-12 md:col-6">
                            <label for="containerId">Container ID</label>
                            <InputText v-model="form.containerId" class="w-full" />
                        </div>

                        <div class="field col-12 md:col-6">
                            <label for="processId">Process ID</label>
                            <InputText v-model="form.processId" class="w-full" />
                        </div>

                        <div class="field col-12 md:col-6">
                            <label for="icon">Icon</label>
                            <InputText v-model="form.icon" class="w-full" />
                        </div>

                        <div class="field col-12 md:col-6">
                            <label for="active">Activo</label>
                            <InputSwitch v-model="form.active" />
                        </div>
                    </div>

                    <div class="mt-3 flex gap-2 justify-content-end">
                        <Button label="Guardar" icon="pi pi-check" type="submit" />
                        <Button label="Cancelar" icon="pi pi-times" severity="secondary" @click="cerrarDialogo" />
                    </div>
                </form>
            </Dialog>
        </div>
    </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import InputText from 'primevue/inputtext';
import InputSwitch from 'primevue/inputswitch';
import Button from 'primevue/button';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import Dialog from 'primevue/dialog';
import Tag from 'primevue/tag';
import { actualizar, crear, obtenerTodos } from '../services/Operaciones';

const operaciones = ref([]);
const cargando = ref(false);
const mostrarDialogo = ref(false);

const form = ref({
    id: null,
    title: '',
    description: '',
    container_id: '',
    process_id: '',
    icon: 0,
    status: 'A'
});

const fetchOperaciones = async () => {
    cargando.value = true;
    const rest = await obtenerTodos();
    operaciones.value = rest;
    cargando.value = false;
};

const nuevaOperacion = () => {
    form.value = {
        id: null,
        title: '',
        description: '',
        container_id: '',
        process_id: '',
        icon: 0,
        status: 'A'
    };
    mostrarDialogo.value = true;
};

const editarOperacion = (op) => {
    form.value = { ...op };
    mostrarDialogo.value = true;
};

const eliminarOperacion = async (id) => {
    await fetch(`/operaciones/${id}`, { method: 'DELETE' });
    fetchOperaciones();
};

const guardarOperacion = async () => {
    form.value.id ? await actualizar(form.value) : await crear(form.value);

    cerrarDialogo();
};

const cerrarDialogo = () => {
    mostrarDialogo.value = false;
    fetchOperaciones();
};

onMounted(async () => {
    fetchOperaciones();
});
</script>

<style scoped>
.formgrid .field {
    padding: 0.5rem;
}
</style>
