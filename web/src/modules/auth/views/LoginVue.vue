<!-- src/modules/auth/pages/Login.vue -->
<template>
    <div class="login-page-root">
        <Toast />

        <!-- Overlay de carga (v-show evita errores de fragment/unmount) -->
        <div v-show="isLoadingLoad" class="loading-overlay">
            <div class="loader"></div>
        </div>

        <div v-show="!isLoadingLoad">
            <FloatingConfigurator />
            <div
                class="bg-surface-50 dark:bg-surface-950 flex items-center justify-center min-h-screen min-w-[100vw] overflow-hidden bg-[linear-gradient(135deg,_#f5f7fa_0%,_#ededed_100%)] dark:bg-[linear-gradient(135deg,_#1c1c1c_0%,_#333333_100%)]"
            >
                <div class="flex flex-col items-center justify-center scale-100">
                    <div
                        class="w-full bg-surface-0 dark:bg-surface-500 pb-18 px-8 sm:px-12 rounded-[2.5rem] flex flex-col items-center shadow"
                    >
                        <Image :src="logo" alt="Logo" height="65" width="220" class="mx-auto" />

                        <!-- FORMULARIO: usar SOLO submit del form -->
                        <form @submit.prevent="onSubmit" novalidate>
                            <label for="email1" class="block font-bold text-surface-600 dark:text-surface-0 text-md mb-1">
                                Usuario
                            </label>
                            <IconField class="mb-6">
                                <InputIcon class="pi pi-user" />
                                <InputText
                                    id="email1"
                                    type="text"
                                    placeholder="Ingrese su usuario"
                                    class="w-full md:w-[24rem]"
                                    v-model="email"
                                    autocomplete="username"
                                />
                            </IconField>
                            <small v-if="submitted && errors.email" class="text-red-600 block pl-1 mb-4 -mt-5">
                                {{ errors.email }}
                            </small>

                            <label for="password1" class="block font-bold text-surface-600 dark:text-surface-0 text-md mb-1">
                                Contraseña
                            </label>
                            <IconField class="mb-6">
                                <InputIcon class="pi pi-lock" />
                                <Password
                                    id="password1"
                                    v-model="password"
                                    placeholder="Ingrese su contraseña"
                                    :toggleMask="true"
                                    class="mb-2"
                                    fluid
                                    :feedback="false"
                                    :inputProps="{ autocomplete: 'current-password' }"
                                />
                            </IconField>
                            <small v-if="submitted && errors.password" class="text-red-600 mb-4 -mt-5 block pl-1">
                                {{ errors.password }}
                            </small>

                            <div class="flex items-center justify-between mt-2 mb-8 gap-8">
                                <div class="flex items-center mr-2"></div>
                                <span class="font-medium no-underline ml-8 text-right cursor-pointer text-primary">
                                    <router-link to="/forgot-password">Olvidaste tu contraseña?</router-link>
                                </span>
                            </div>

                            <!-- BOTÓN SUBMIT (sin @click) -->
                            <Button
                                type="submit"
                                label="Iniciar sesión"
                                class="w-full mb-2"
                                :disabled="isLoadingButton || isSubmitting"
                            />

                            <Divider><label class="text-surface-500 dark:text-surface-0">o</label></Divider>

                            <Button
                                class="w-full p-button-outlined dark:bg-white mt-2"
                                @click.prevent="onGoogleLogin"
                                :disabled="isLoadingButton || isSubmitting"
                                severity="secondary"
                            >
                                <Image :src="googleIcon" alt="Google" />
                                <span v-if="isLoadingButton" class="animate-spin h-5 w-5 mr-2">🔄</span>
                                <span v-if="isLoadingButton">Validando sesión...</span>
                                <span v-else class="text-md font-semibold text-surface-600">Iniciar con Google</span>
                            </Button>
                        </form>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.loading-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(255, 255, 255, 0.8);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 9999;
}
.loader {
    width: 50px;
    aspect-ratio: 1;
    display: grid;
    border: 4px solid transparent;
    border-radius: 50%;
    border-top-color: #ccc;
    animation: l16 1s infinite linear;
}
.loader::before,
.loader::after {
    content: '';
    grid-area: 1/1;
    margin: 2px;
    border: inherit;
    border-radius: 50%;
}
.loader::before {
    border-top-color: #f03355;
    animation: inherit;
    animation-duration: 0.5s;
    animation-direction: reverse;
}
@keyframes l16 {
    to {
        transform: rotate(360deg);
    }
}
.pi-eye,
.pi-eye-slash {
    transform: scale(1.6);
    margin-right: 1rem;
}
</style>

<script setup>
import FloatingConfigurator from '@/components/FloatingConfigurator.vue';
import { ref, reactive, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import authService from '../services/authService';
import { useToast } from 'primevue/usetoast';
import { useGoogleAuth } from '@/composables/useGoogleAuth';
import { setTokenManagerSuspended } from '@/shared/services/tokenManager';

import logo from '@/assets/images/logo-svg.svg';
import googleIcon from '@/assets/icons/icon-google.svg';

const { signIn } = useGoogleAuth();

const email = ref('');
const password = ref('');
const checked = ref(false);
const isLoadingLoad = ref(false);
const isLoadingButton = ref(false);
const isSubmitting = ref(false); // 🔒 evita envíos duplicados
const submitted = ref(false);
const errors = reactive({ email: '', password: '' });

const router = useRouter();
const route = useRoute();
const toast = useToast();

const isFormValid = computed(() => email.value.trim() !== '' && password.value.trim() !== '');

onMounted(async () => {
    // Suspender TM mientras estamos en /login (no refrescar/agenda aquí)
    setTokenManagerSuspended(true);

    // Quitar ?reason=idle&t=... de la URL
    if (route.query.reason || route.query.t) {
        router.replace({ path: route.path });
    }

    // Evitar ecos cross-tab de inactividad
    localStorage.removeItem('app_last_activity');

    // Limpiar header Authorization global por si venías con sesión previa
    try {
        const { default: axios } = await import('axios');
        delete axios.defaults.headers.common['Authorization'];
    } catch {}

    // Reset UI flags
    isLoadingLoad.value = false;
    isLoadingButton.value = false;
    isSubmitting.value = false;
    submitted.value = false;
    errors.email = '';
    errors.password = '';

    // Si usas Keycloak y llegas con code=...
    const hasAuthParams = window.location.hash.includes('code=');
    if (window.location.pathname === '/login' && hasAuthParams) {
        isLoadingLoad.value = true;
        await authService.initKey?.();
        router.replace({ name: 'home' });
    }
});

// 🔸 Centralizamos el post-login para ambos flujos
async function afterAuthSuccess() {
    setTokenManagerSuspended(false);
    localStorage.setItem('app_last_activity', String(Date.now()));
    window.dispatchEvent(new Event('idle:reset'));
    await router.replace({ name: 'home' });
}

async function onGoogleLogin() {
    if (isSubmitting.value) return;
    isSubmitting.value = true;
    isLoadingButton.value = true;
    try {
        const ok = await signIn();
        if (ok) await afterAuthSuccess();
    } finally {
        isLoadingButton.value = false;
        isSubmitting.value = false;
    }
}

const handleLogin = async (provider) => {
    if (isSubmitting.value) return; // ⛔️ doble submit guard
    isSubmitting.value = true;
    if (provider === 'local') isLoadingButton.value = true;

    submitted.value = true;

    if (provider === 'local') {
        errors.email = email.value.trim() ? '' : 'El usuario es obligatorio';
        errors.password = password.value.trim() ? '' : 'La contraseña es obligatoria';
        if (!isFormValid.value) {
            isLoadingButton.value = false;
            isSubmitting.value = false;
            return;
        }
    }

    try {
        const payload = provider === 'local' ? { user: email.value, pass: password.value } : {};
        await authService.loginWithProvider(provider, payload);
        await afterAuthSuccess();
    } catch (err) {
        const backendMessage =
            err?.response?.data?.message || err?.response?.data?.error?.[0]?.message || err?.message || 'Error en la autenticación';

        // Un solo Toast (resumen + detalle en la misma tarjeta)
        toast.add({
            severity: 'error',
            summary: 'Error en la autenticación',
            detail: backendMessage,
            life: 4000
        });

        console.error(`Error en login (${provider}):`, err);
    } finally {
        isLoadingButton.value = false;
        isSubmitting.value = false;
    }
};

const onSubmit = () => {
    // Solo dispara el flujo local; Enter y botón llaman a lo mismo
    handleLogin('local');
};
</script>
