<template>
    <div
        @click="goTo(route)"
        class="flex justify-between shadow-xs items-center p-4 rounded-2xl cursor-pointer transition border border-white/30"
        :class="gradientClass"
    >
        <div class="flex items-center">
            <Avatar :icon="icon" size="large" class="mr-4 !bg-white/40 text-gray-800" />
            <span class="text-md font-bold text-gray-800">{{ title }}</span>
        </div>
        <Button icon="pi pi-arrow-right" class="p-button-text p-button-plain" @click.stop="goTo(route)" />
    </div>
</template>

<script setup>
import Avatar from 'primevue/avatar';
import Button from 'primevue/button';
import { useRouter } from 'vue-router';

const props = defineProps({
    title: String,
    icon: String, // ejemplo: 'pi pi-lock'
    route: String, // path o nombre de la ruta
    gradientClass: {
        type: String,
        default: 'bg-gradient-to-r from-gray-100 to-gray-200 bg-opacity-30 backdrop-blur-lg'
    }
});

const router = useRouter();

function goTo(route) {
    if (route.startsWith('/')) {
        router.push(route);
    } else {
        router.push({ name: route });
    }
}
</script>
