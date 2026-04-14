<template>
    <label class="font-semibold text-xl">Gasto Operativo Interno</label>
    <div class="col-span-12 md:col-span-6 grid grid-cols-4 gap-2 mt-4">
        <!-- Tipo de Gasto -->
        <div class="col-span-12 grid grid-cols-12 gap-2 mb-2">
            <label for="tipo_gasto" class="flex items-center col-span-12 md:col-span-4">Tipo de Gasto</label>
            <div class="col-span-12 md:col-span-8 pb-2 md:pb-0 mr-2">
                <Dropdown
                    id="tipo_gasto"
                    v-model="Object.proyecto_id"
                    :options="projectsClient"
                    optionLabel="label"
                    optionValue="id"
                    placeholder="--Seleccione--"
                    class="w-full"
                />
            </div>
        </div>
        <!-- Tipo de Solicitud -->
        <div class="col-span-12 grid grid-cols-12 gap-2 mb-2">
            <label for="tipo_solicitud" class="flex items-center col-span-12 md:col-span-4">Tipo de Solicitud</label>
            <div class="col-span-12 md:col-span-8 pb-2 md:pb-0 mr-2">
                <Dropdown
                    id="tipo_solicitud"
                    v-model="Object.tipo_solicitud_id"
                    :options="projectsClient"
                    optionLabel="label"
                    optionValue="id"
                    placeholder="--Seleccione--"
                    class="w-full"
                />
            </div>
        </div>
        <!-- Area practica -->
        <div class="col-span-12 grid grid-cols-12 gap-2 mb-2">
            <label for="tipo_gasto" class="flex items-center col-span-12 md:col-span-4">Categoria de Gasto</label>
            <div class="col-span-12 md:col-span-8 pb-2 md:pb-0 mr-2">
                <Dropdown
                    id="tipo_gasto"
                    v-model="Object.proyecto_id"
                    :options="projectsClient"
                    optionLabel="label"
                    optionValue="id"
                    placeholder="--Seleccione--"
                    class="w-full"
                />
            </div>
        </div>

        <!-- Tipo Servicio -->
        <div class="col-span-12 grid grid-cols-12 gap-2 mb-2">
            <label for="tipo-servicio" class="flex items-center col-span-12 md:col-span-4">Subcategoria Gasto</label>
            <div class="col-span-12 md:col-span-8 pb-2 md:pb-0 mr-2">
                <Dropdown
                    id="tipo-servicio"
                    v-model="Object.proyecto_id"
                    :options="projectsClient"
                    optionLabel="label"
                    optionValue="id"
                    placeholder="--Seleccione--"
                    class="w-full"
                />
            </div>
        </div>
    </div>
</template>

<script setup>
defineProps({
    modelValue: Object,
    projectsClient: Array
});
const emit = defineEmits(['update:modelValue']);

function updateField(field, value) {
    emit('update:modelValue', {
        ...modelValue,
        [field]: value
    });
}
</script>
