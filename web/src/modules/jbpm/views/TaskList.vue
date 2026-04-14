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
        <template #title>Tareas en ejecución</template>
        <template #subtitle> </template>
        <template #content>
            <Tabs :value="tareasTabPanel">
                <TabList>
                    <Tab value="0">Mis tareas asignadas</Tab>
                    <Tab value="1">Tareas en progreso</Tab>
                </TabList>
                <TabPanels>
                    <TabPanel value="0">
                        <JbpmDataTableTask :tasks="tasks" />
                    </TabPanel>
                    <TabPanel value="1">
                        <JbpmDataTableTask2 :tasks="tasks" />
                    </TabPanel>
                </TabPanels>
            </Tabs>
        </template>
    </Card>
</template>

<style scoped lang="scss"></style>
<script setup>
import { ref, onMounted, watch } from 'vue';

import ProcessQueries from '../services/ProcessQueries';
import { useToast } from 'primevue/usetoast';
import JbpmDataTableTask from '../components/JbpmDataTableTask.vue';
import JbpmDataTableTask2 from '../components/JbpmDataTableTask2.vue';

const toast = useToast();

const tasks = ref([]);

const loading = ref(true);

const  tareasTabPanel= ref('0')
const tareasTab = window.history.state?.tareasTab
// Cargar datos al montar el componente
onMounted(async () => {
    // process()
    tareasTabPanel.value = tareasTab
    estadoSeleccionado.value = 'Ready';
    loadTasks();
});

const estadoSeleccionado = ref(null);
const tab = ref('Ready');
watch(tab, async (action) => {
    console.log('----' + action);
    estadoSeleccionado.value = action;
    await loadTasks();
});

const activeTabClass = 'py-2 px-4 font-bold text-blue-600 border-b-2 border-blue-600';
const defaultTabClass = 'py-2 px-4 text-gray-600 hover:text-blue-500';

const loadTasks = async (filter = true) => {
    try {
        let status;
        if (!estadoSeleccionado.value) return;
        status = estadoSeleccionado.value;
        loading.value = true;
        const res = await ProcessQueries.taskAll(status);
        tasks.value = res['task-summary'] || [];
    } catch (error) {
        console.error('Error al consultar tareas por estado:', error);
        toast.add({
            severity: 'error',
            summary: 'Error',
            detail: 'No se pudieron cargar las tareas',
            life: 3000
        });
    } finally {
        loading.value = false;
    }
};

</script>
