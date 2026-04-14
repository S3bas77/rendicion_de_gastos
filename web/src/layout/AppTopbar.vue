<template>
    <div class="layout-topbar">
        <div class="layout-topbar-logo-container">
            <button class="layout-menu-button layout-topbar-action" @click="toggleMenu">
                <i class="pi pi-bars text-gray-300 hover:text-gray-700"></i>
            </button>
            <router-link to="/" class="layout-topbar-logo">
                <img src="/src/assets/images/logo-white2.png" alt="Image" width="100" />
            </router-link>
        </div>

        <div class="layout-topbar-actions">
           <!--  <div class="layout-config-menu">
                <Button icon="pi pi-chevron-down" severity="contrast" variant="text" rounded @click="toggleDarkMode">
                    <i :class="['pi', { 'pi-moon': isDarkTheme, 'pi-sun text-gray-400 hover:text-gray-700': !isDarkTheme }]"></i>
                </Button>
            </div>
 -->
            <button
                class="layout-topbar-menu-button layout-topbar-action"
                v-styleclass="{
                    selector: '@next',
                    enterFromClass: 'hidden',
                    enterActiveClass: 'animate-scalein',
                    leaveToClass: 'hidden',
                    leaveActiveClass: 'animate-fadeout',
                    hideOnOutsideClick: true
                }"
            >
                <i class="pi pi-ellipsis-v"></i>
            </button>

            <div class="layout-topbar-menu hidden lg:block">
                <div class="layout-topbar-menu-content">
                    <div class="flex">
                        <Avatar class="mr-4" icon="pi pi-user" size="large" shape="circle" />
                        <div class="flex flex-col justify-center items-end pl-2">
                            <span class="font-extrabold line-height-3 text-gray-900 truncate max-w-[10rem]">
                                {{ username ?? '--' }}
                            </span>
                        </div>
                        <Button icon="pi pi-chevron-down" severity="contrast" variant="text" rounded @click="toggleLogout" />
                    </div>

                    <div v-if="showMenu" class="absolute right-0 mt-12 w-40 bg-white rounded shadow-md z-50">
                        <ul class="py-1 text-sm text-gray-700">
                            <li>
                                <button @click="toggleChangePassword" class="w-full text-left px-4 py-2 hover:bg-gray-100">
                                    Cambiar contraseña
                                </button>
                            </li>
                            <li>
                                <button @click="logoutSesion" class="w-full text-left px-4 py-2 hover:bg-gray-100">
                                    Cerrar sesión
                                </button>
                            </li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <Dialog v-model:visible="visible" modal header="Cambiar contraseña" :style="{ width: '35rem' }">
        <!-- Mensaje de éxito -->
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
                autocomplete="current-password"
            />
        </div>
        <small v-if="submitted && errors.currentPassword" class="text-red-600 mb-4 block pl-45">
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
                autocomplete="new-password"
            />
        </div>
        <small v-if="submitted && errors.newPassword" class="text-red-600 mb-4 block pl-45">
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
                autocomplete="new-password"
            />
        </div>
        <small v-if="submitted && errors.confirmPassword" class="text-red-600 block pl-45">
            {{ errors.confirmPassword }}
        </small>

        <div class="flex justify-end gap-2 pt-6">
            <Button type="button" label="Cancelar" severity="secondary" @click="onCancel" :disabled="saving" />
            <Button type="button" :label="saving ? 'Guardando...' : 'Guardar'" :disabled="saving" @click="savePassword" />
        </div>
    </Dialog>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useLayout } from '@/layout/composables/layout';
import authService from '@/modules/auth/services/authService';

// Estados para el diálogo
const visible = ref(false);
const success = ref(false);
const submitted = ref(false);
const saving = ref(false);

// Campos del formulario
const currentPassword = ref('');
const newPassword = ref('');
const confirmPassword = ref('');

const errors = reactive({
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
});

const { toggleMenu, toggleDarkMode, isDarkTheme } = useLayout();

const showMenu = ref(false);
const toggleLogout = () => (showMenu.value = !showMenu.value);

const username = localStorage.getItem('app-user-name');
const user = JSON.parse(localStorage.getItem('app-user-info') || 'null') || {};

function resetForm() {
    success.value = false;
    submitted.value = false;
    saving.value = false;

    currentPassword.value = '';
    newPassword.value = '';
    confirmPassword.value = '';

    Object.keys(errors).forEach((k) => (errors[k] = ''));
}

function toggleChangePassword() {
    visible.value = !visible.value;
    if (visible.value) resetForm();
}

// Validación local simple (mismos criterios que en la vista dedicada)
function validate() {
    submitted.value = true;

    errors.currentPassword = currentPassword.value.trim() ? '' : 'La contraseña actual es obligatoria';
    errors.newPassword = newPassword.value.trim() ? '' : 'La nueva contraseña es obligatoria';
    errors.confirmPassword = confirmPassword.value.trim() ? '' : 'La confirmación de la contraseña es obligatoria';

    if (newPassword.value && confirmPassword.value && newPassword.value !== confirmPassword.value) {
        errors.confirmPassword = 'Las contraseñas no coinciden';
    }

    // Si hay algún error, no continúa
    return !(errors.currentPassword || errors.newPassword || errors.confirmPassword);
}

async function savePassword() {
    if (!validate()) return;

    try {
        saving.value = true;

        console.log('[savePassword] ENVIANDO ->', {
            current: currentPassword.value,
            password: newPassword.value,
            confirm: confirmPassword.value
        });

        const resp = await authService.changePassword({
            current: currentPassword.value,
            password: newPassword.value,
            confirm: confirmPassword.value
        });

        console.log('[savePassword] OK resp ->', resp);

        // Solo aquí, si NO hubo excepción:
        success.value = true;

        // Limpia flag first login por si aplica:
        const u = JSON.parse(localStorage.getItem('app-user-info') || 'null') || {};
        u.must_change_password = false;
        u.last_password_changed_at = new Date().toISOString();
        localStorage.setItem('app-user-info', JSON.stringify(u));

        setTimeout(() => {
            visible.value = false;
            resetForm();
        }, 1200);
    } catch (err) {
        console.log('[savePassword] ERROR ->', err?.response?.status, err?.response?.data || err);

        // Limpia mensajes previos:
        errors.currentPassword = '';
        errors.newPassword = '';
        errors.confirmPassword = '';

        const status = err?.response?.status;
        const msg = err?.response?.data?.message || err?.message || 'No se pudo cambiar la contraseña';

        if (status === 401) {
            errors.currentPassword = 'La contraseña actual no es correcta';
        } else if (status === 409) {
            errors.newPassword = 'La nueva contraseña no puede ser igual a la actual';
        } else if (status === 422) {
            errors.newPassword = 'La nueva contraseña no cumple los requisitos mínimos';
        } else if (status === 400 && /no coinciden/i.test(msg)) {
            errors.confirmPassword = 'Las contraseñas no coinciden';
        } else {
            errors.confirmPassword = msg;
        }
    } finally {
        saving.value = false;
    }
}

// Al presionar "Cancelar"
function onCancel() {
    visible.value = false;
    success.value = false;
    resetForm();
}

const logoutSesion = () => {
    authService.logout();
};
</script>
