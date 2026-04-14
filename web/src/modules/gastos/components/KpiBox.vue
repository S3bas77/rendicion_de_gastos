<template>
    <div class="bg-surface-50 grid grid-cols-2 rounded-2xl p-4 cursor-pointer hover:shadow-lg transition shadow">
        <div class="grid items-center justify-center">
            <div class="flex tems-center justify-center">
                <span class="text-md font-bold text-surface-500">{{ titulo }}</span>
            </div>
            <div class="flex items-end justify-center">
                <span class="text-2xl font-black text-surface-700">{{ monto }}</span>
                <span class="text-xs mb-1 font text-surface-400">.00</span>
            </div>
        </div>
        <div class="flex items-center justify-center">
            <Avatar :icon="icono" size="large" shape="circle" class="!bg-surface-100" />
        </div>
    </div>
</template>

<script setup>
defineProps({
    titulo: {
        type: String,
        required: true
    },
    monto: {
        type: [String, Number],
        required: true
    },
    icono: {
        type: String,
        required: true
    }
});
</script>

<style scoped></style>
