<template>
    <div class="min-h-screen w-full flex items-center justify-center bg-surface-50 dark:bg-surface-950">
        <!-- WRAP en <form> y maneja submit -->
        <form class="w-full max-w-[35rem] bg-white dark:bg-surface-500 rounded-[1.25rem] shadow p-6" @submit.prevent="savePassword">
            <h1 class="text-xl font-bold mb-4">Cambia tu contraseña</h1>

            <div v-if="success" class="mb-4 p-2 bg-green-100 text-green-800 rounded">¡Contraseña cambiada exitosamente!</div>

            <!-- Contraseña actual -->
            <div class="flex items-center gap-4 mb-2">
                <label for="currentPassword" class="font-semibold w-60">Contraseña actual</label>
                <Password
                    id="currentPassword"
                    v-model="currentPassword"
                    placeholder="Ingrese su contraseña actual"
                    toggleMask
                    :feedback="false"
                    class="w-full"
                    input-class="w-full"
                    :inputProps="{ name: 'current-password', autocomplete: 'current-password' }"
                />
            </div>
            <small v-if="submitted && errors.currentPassword" class="text-red-600 mb-4 block pl-60">
                {{ errors.currentPassword }}
            </small>

            <!-- Nueva contraseña -->
            <div class="flex items-center gap-4 mb-2">
                <label for="newPassword" class="font-semibold w-60">Nueva contraseña</label>
                <Password
                    id="newPassword"
                    v-model="newPassword"
                    placeholder="Ingrese la nueva contraseña"
                    toggleMask
                    :feedback="true"
                    class="w-full"
                    input-class="w-full"
                    :inputProps="{ name: 'new-password', autocomplete: 'new-password' }"
                />
            </div>
            <small v-if="submitted && errors.newPassword" class="text-red-600 mb-4 block pl-60">
                {{ errors.newPassword }}
            </small>

            <!-- Confirmar contraseña -->
            <div class="flex items-center gap-4 mb-2">
                <label for="confirmPassword" class="font-semibold w-60">Confirmar contraseña</label>
                <Password
                    id="confirmPassword"
                    v-model="confirmPassword"
                    placeholder="Repita la nueva contraseña"
                    toggleMask
                    :feedback="false"
                    class="w-full"
                    input-class="w-full"
                    :inputProps="{ name: 'new-password', autocomplete: 'new-password' }"
                />
            </div>
            <small v-if="submitted && errors.confirmPassword" class="text-red-600 block pl-60">
                {{ errors.confirmPassword }}
            </small>

            <div class="flex justify-end gap-2 pt-6">
                <!-- Importante: que Cancelar NO envíe el form -->
                <Button type="button" label="Cancelar" severity="secondary" :disabled="saving" @click="onCancel" />
                <!-- Guardar como SUBMIT para que Enter dispare el submit -->
                <Button type="submit" label="Guardar" :disabled="saving" />
            </div>
        </form>
    </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import authService from '@/modules/auth/services/authService';

const router = useRouter();

const success = ref(false);
const submitted = ref(false);
const saving = ref(false);

const currentPassword = ref('');
const newPassword = ref('');
const confirmPassword = ref('');

const errors = reactive({
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
});

function resetErrors() {
    errors.currentPassword = '';
    errors.newPassword = '';
    errors.confirmPassword = '';
}

function validate() {
    submitted.value = true;
    resetErrors();

    if (!currentPassword.value) errors.currentPassword = 'La contraseña actual es obligatoria';
    if (!newPassword.value) errors.newPassword = 'La nueva contraseña es obligatoria';
    if (!confirmPassword.value) errors.confirmPassword = 'La confirmación de la contraseña es obligatoria';
    if (newPassword.value && confirmPassword.value && newPassword.value !== confirmPassword.value) {
        errors.confirmPassword = 'Las contraseñas no coinciden';
    }
    return !(errors.currentPassword || errors.newPassword || errors.confirmPassword);
}

async function savePassword() {
    if (!validate()) return;

    // limpia errores previos
    errors.currentPassword = '';
    errors.newPassword = '';
    errors.confirmPassword = '';

    try {
        saving.value = true;

        await authService.changePassword({
            current: currentPassword.value,
            password: newPassword.value,
            confirm: confirmPassword.value
        });

        // asegura flags locales
        const u = JSON.parse(localStorage.getItem('app-user-info') || 'null') || {};
        u.must_change_password = false;
        u.last_password_changed_at = new Date().toISOString();
        localStorage.setItem('app-user-info', JSON.stringify(u));

        // feedback + redirect
        success.value = true;
        setTimeout(() => router.replace({ name: 'home' }), 1200);
    } catch (err) {
        const status = err?.response?.status;
        const data = err?.response?.data || {};
        const msg = data?.message || err?.message || 'No se pudo cambiar la contraseña';

        // 1) Detalles por campo del backend (opcional)
        const details = data?.error || data?.errors;
        if (Array.isArray(details) && details.length) {
            for (const d of details) {
                const field = (d.field || '').toLowerCase();
                const text = d.message || msg;
                if (field === 'current' || field === 'currentpassword') {
                    errors.currentPassword = text;
                } else if (field === 'password' || field === 'newpassword') {
                    errors.newPassword = text;
                } else if (field === 'confirm' || field === 'confirmpassword') {
                    errors.confirmPassword = text;
                }
            }
            if (!errors.currentPassword && !errors.newPassword && !errors.confirmPassword) {
                errors.confirmPassword = msg;
            }
            return;
        }

        // 2) Mapeo por status HTTP
        if (status === 401) {
            errors.currentPassword = 'La contraseña actual no es correcta';
        } else if (status === 409) {
            errors.newPassword = 'La nueva contraseña no puede ser igual a la actual';
        } else if (status === 422) {
            errors.newPassword = 'La nueva contraseña no cumple los requisitos mínimos';
        } else if (status === 400) {
            if (/no coinciden/i.test(msg)) {
                errors.confirmPassword = 'Las contraseñas no coinciden';
            } else if (/json inválido/i.test(msg)) {
                errors.confirmPassword = 'Solicitud inválida. Inténtalo de nuevo.';
            } else {
                errors.confirmPassword = msg;
            }
        } else {
            errors.confirmPassword = status === 0 || !status ? 'No se pudo contactar al servidor' : msg;
        }
    } finally {
        saving.value = false;
    }
}

function onCancel() {
    // Como el cambio es obligatorio, mejor salir de sesión
    authService.logout();
}
</script>
