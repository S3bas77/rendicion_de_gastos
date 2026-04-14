<!-- src/modules/auth/pages/ResetPassword.vue -->
<template>
    <div class="min-h-screen flex items-center justify-center">
        <Toast />
        <Card class="w-full max-w-md">
            <template #title>Nueva contraseña</template>
            <template #content>
                <Message v-if="topError" severity="error" class="mb-3">{{ topError }}</Message>

                <div class="mb-2">
                    <label class="font-semibold mb-1 block">Nueva contraseña</label>
                    <Password v-model="password" toggleMask :feedback="true" class="w-full" input-class="w-full" />
                    <small v-if="submitted && errors.password" class="text-red-600">{{ errors.password }}</small>
                </div>

                <div class="mb-2">
                    <label class="font-semibold mb-1 block">Confirmar contraseña</label>
                    <Password v-model="confirm" toggleMask :feedback="false" class="w-full" input-class="w-full" />
                    <small v-if="submitted && errors.confirm" class="text-red-600">{{ errors.confirm }}</small>
                </div>

                <Button
                    class="w-full mt-3"
                    :label="saving ? 'Guardando…' : 'Restablecer contraseña'"
                    :disabled="saving || !!topError"
                    @click="onSubmit"
                />

                <Message v-if="success" severity="success" class="mt-4" icon="pi pi-check">
                    ¡Listo! Ya puedes iniciar sesión con tu nueva contraseña.
                </Message>

                <div class="mt-4 text-center">
                    <router-link :to="{ name: 'login' }" class="text-primary">Ir a iniciar sesión</router-link>
                </div>
            </template>
        </Card>
    </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { confirmPasswordReset } from '../services/passwordResetService';

const route = useRoute();
const router = useRouter();
const toast = useToast();

const token = ref('');
const password = ref('');
const confirm = ref('');
const submitted = ref(false);
const saving = ref(false);
const success = ref(false);
const topError = ref('');

const errors = reactive({
    password: '',
    confirm: ''
});

function validate() {
    submitted.value = true;
    errors.password = '';
    errors.confirm = '';

    if (!password.value.trim()) errors.password = 'La nueva contraseña es obligatoria';
    if (!confirm.value.trim()) errors.confirm = 'Debe confirmar la contraseña';

    if (!errors.password && password.value.length < 8) {
        errors.password = 'Debe tener al menos 8 caracteres';
    }
    if (!errors.confirm && password.value !== confirm.value) {
        errors.confirm = 'Las contraseñas no coinciden';
    }
    return !(errors.password || errors.confirm);
}

onMounted(() => {
    token.value = String(route.query.token || '').trim();
    if (!token.value) {
        // también permitimos ?t= para flexibilidad
        token.value = String(route.query.t || '').trim();
    }
    if (!token.value) {
        topError.value = 'Falta el token de restablecimiento.';
    }
});

async function onSubmit() {
    if (!validate()) return;
    if (!token.value) return;

    try {
        saving.value = true;
        await confirmPasswordReset({
            token: token.value,
            password: password.value,
            confirm: confirm.value
        });

        success.value = true;
        toast.add({ severity: 'success', summary: 'Contraseña actualizada', detail: 'Inicia sesión de nuevo.', life: 3000 });

        setTimeout(() => router.replace({ name: 'login' }), 1200);
    } catch (e) {
        // Mapeo típico desde el backend:
        // 410 -> token expirado, 404/400 -> token inválido, 422 -> reglas de contraseña
        if (e.status === 410) {
            topError.value = 'El enlace ha expirado. Solicita uno nuevo.';
        } else if (e.status === 422) {
            errors.password = 'La contraseña no cumple los requisitos mínimos';
        } else if (e.status === 400 && /no coinciden/i.test(e.message)) {
            errors.confirm = 'Las contraseñas no coinciden';
        } else {
            topError.value = e.message || 'No se pudo restablecer la contraseña';
        }
    } finally {
        saving.value = false;
    }
}
</script>
