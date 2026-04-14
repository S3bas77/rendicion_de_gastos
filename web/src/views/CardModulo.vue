<template>
    <div
        role="button"
        tabindex="0"
        @click="goTo(route)"
        class="bg-white rounded-xl shadow-xs p-4 cursor-pointer hover:shadow-lg transition"
    >
        <div class="flex justify-center mb-2">
            <span class="text-xl font-bold text-surface-600">{{ title }}</span>
        </div>
        <div class="p-4 rounded-br-4xl flex justify-center">
            <i :class="['pi', icon, 'text-surface-500', '!text-4xl']"></i>
        </div>
        <p class="flex justify-center text-center text-md text-surface-400 mb-4">{{ description }}</p>
        <span class="hidden flex justify-center text-primary-500 text-md font-semibold">
            Acceder <i class="pi pi-angle-right ml-2"></i>
        </span>
    </div>
</template>

<script setup>
import { useRouter } from 'vue-router';

const props = defineProps({
    title: String,
    description: String,
    icon: String, // solo el nombre del ícono, ej: 'pi-dollar'
    route: String // nombre o path de la ruta a redireccionar
});

const router = useRouter();

function goTo(route) {
    // Acepta tanto nombres de rutas como paths directos
    if (route.startsWith('/')) {
        router.push(route);
    } else {
        router.push({ name: route });
    }
}
</script>
