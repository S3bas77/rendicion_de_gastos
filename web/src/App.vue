<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import Dialog from 'primevue/dialog';
import Button from 'primevue/button';
import { useIdleTimeout } from '@/composables/useIdleTimeout';
import { setTokenManagerSuspended, stopTokenManager, clearAuthCompletely } from '@/shared/services/tokenManager';

const IDLE_MIN = Number(import.meta.env.VITE_IDLE_TIMEOUT_MINUTES) || 15;
const WARN_SEC = Number(import.meta.env.VITE_IDLE_WARN_SECONDS) || 60;
const DEBUG = String(import.meta.env.VITE_IDLE_DEBUG || '').toLowerCase() === 'true';

const router = useRouter();
const route = useRoute();

const warnOpen = ref(false);
const warnSeconds = ref(0);

const isExcludedRoute = computed(() => {
    const name = (route.name as string) || '';
    const byName = name.toLowerCase() === 'login';
    const byMeta = route.matched.some((r) => r.meta?.public === true);
    const byPath = route.path.includes('/login');
    return byName || byMeta || byPath;
});

async function logout() {
    setTokenManagerSuspended(true);
    stopTokenManager();
    clearAuthCompletely();
    const base = (import.meta.env.BASE_URL || '/').replace(/\/$/, '');
    window.location.replace(`${location.origin}${base}/login?reason=idle&t=${Date.now()}`);
}

const { reset, start, stop } = useIdleTimeout({
    idleMs: IDLE_MIN * 60 * 1000,
    warnMsBefore: WARN_SEC * 1000,
    onWarn: (ms) => {
        const s = Math.max(0, Math.ceil(ms / 1000));
        warnSeconds.value = s;
        warnOpen.value = s > 0;
    },
    onActivity: () => {},
    onIdle: logout,
    lockDuringWarning: () => warnOpen.value,
    isExcluded: () => isExcludedRoute.value,
    crossTab: true,
    debug: DEBUG
});

// 🔹 Responder a un “reset” explícito que mandaremos desde Login.vue
function onIdleReset() {
    localStorage.setItem('app_last_activity', String(Date.now()));
    reset(); // asegura que el contador arranque desde ahora
    if (DEBUG) console.log('[idle] explicit reset received');
}

onMounted(() => {
    window.addEventListener('idle:reset', onIdleReset);
});

onUnmounted(() => {
    window.removeEventListener('idle:reset', onIdleReset);
});

// 🔹 Arrancar/parar idle y suspender/reactivar token manager según ruta
watch(
    isExcludedRoute,
    (excluded) => {
        if (excluded) {
            warnOpen.value = false;
            stop();
            setTokenManagerSuspended(true);
            localStorage.removeItem('app_last_activity');
            if (DEBUG) console.log('[idle] route excluded:', route.fullPath);
        } else {
            // ✅ Al entrar a protegidas: marca actividad actual y resetea el contador
            localStorage.setItem('app_last_activity', String(Date.now()));
            setTokenManagerSuspended(false);
            reset(); // <-- clave para que no dispare idle de inmediato
            start();
            if (DEBUG) console.log('[idle] route protected:', route.fullPath);
        }
    },
    { immediate: true }
);

function stayLoggedIn() {
    warnOpen.value = false;
    // Actualiza marca y resetea
    localStorage.setItem('app_last_activity', String(Date.now()));
    reset();
}
</script>

<template>
    <router-view />

    <Dialog
        v-model:visible="warnOpen"
        modal
        :closable="false"
        :closeOnEscape="false"
        :draggable="false"
        :unmountOnHide="true"
        appendTo="body"
        :style="{ width: '28rem' }"
    >
        <template #header>
            <div class="flex items-center gap-2">
                <i class="pi pi-exclamation-triangle" />
                <span class="font-semibold">¿Seguir conectado?</span>
            </div>
        </template>

        <p class="mb-4">
            Tu sesión se cerrará por inactividad en <b>{{ warnSeconds }}</b> segundos.
        </p>

        <template #footer>
            <Button label="Seguir" severity="secondary" @click="stayLoggedIn" />
            <Button label="Cerrar sesión" @click="logout" />
        </template>
    </Dialog>
</template>

<style scoped></style>
