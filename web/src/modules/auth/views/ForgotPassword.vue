<!-- src/modules/auth/pages/ForgotPassword.vue -->
<template>
    <div class="min-h-screen flex items-center justify-center">
        <Toast />
        <Card class="w-full max-w-md">
            <template #title>Restablecer contraseña</template>
            <template #content>
                <p class="mb-4 text-sm text-gray-600">Ingresa tu correo. Te enviaremos un enlace para restablecer tu contraseña.</p>

                <div class="mb-2">
                    <label class="font-semibold mb-1 block">Correo</label>
                    <InputText
                        v-model="email"
                        placeholder="tucorreo@dominio.com"
                        class="w-full"
                        :class="{ 'p-invalid': submitted && !!error }"
                        @keyup.enter="onSubmit"
                    />
                    <Message v-if="submitted && error" severity="error" size="small" variant="simple">{{ error }}</Message>
                </div>

                <Button
                    label="Enviar enlace"
                    class="w-full mt-3"
                    :disabled="loading"
                    :icon="loading ? 'pi pi-spin pi-spinner' : 'pi pi-envelope'"
                    @click="onSubmit"
                />

                <Message v-if="success" severity="success" class="mt-4" icon="pi pi-check">
                    Si el correo existe, te enviamos un enlace para continuar.
                </Message>

                <div class="mt-4 text-center">
                    <router-link :to="{ name: 'login' }" class="text-primary">Volver al inicio de sesión</router-link>
                </div>
            </template>
        </Card>
    </div>
</template>

<script setup>
import { ref } from 'vue';
import { useToast } from 'primevue/usetoast';
import { requestPasswordReset } from '../services/passwordResetService';

const email = ref('');
const loading = ref(false);
const submitted = ref(false);
const success = ref(false);
const error = ref('');
const toast = useToast();

function isValidEmail(v) {
    return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(String(v).trim());
}

async function onSubmit() {
    submitted.value = true;
    error.value = '';

    if (!email.value.trim()) {
        error.value = 'El correo es obligatorio';
        return;
    }
    if (!isValidEmail(email.value)) {
        error.value = 'Formato de correo inválido';
        return;
    }

    try {
        loading.value = true;
        await requestPasswordReset(email.value.trim());
        success.value = true;
        toast.add({ severity: 'success', summary: 'Solicitud enviada', detail: 'Revisa tu correo.', life: 3500 });
    } catch (e) {
        // Errores comunes:
        // 400 -> email inválido, 404 -> usuario no existe (según política puedes no revelar)
        toast.add({
            severity: 'info',
            summary: 'Solicitud registrada',
            detail: 'Si el correo existe, recibirás un enlace.',
            life: 3500
        });
        success.value = true; // UX: no revelar existencia
    } finally {
        loading.value = false;
    }
}
</script>
