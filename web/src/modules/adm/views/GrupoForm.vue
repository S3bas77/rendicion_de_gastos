<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Grupo de Roles' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />
    <Card class="flex flex-col md:w-full xl:w-6/10 2xl:w-4/10">
        <template #title>
            <div class="fixed-buttons-form">
                <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
                    <template #start>
                        <span class="inline-block md:hidden ml-1">{{ titleShort }}</span>
                        <span class="hidden md:inline-block ml-1">{{ titleFull }}</span>
                    </template>
                    <template #end>
                        <div class="flex gap-2">
                            <Button
                                class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                label="Guardar"
                                icon="pi pi-save"
                                severity="success"
                                @click="submitForm"
                            />
                            <Button
                                type="button"
                                class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                                label="Cancelar"
                                icon="pi pi-times"
                                severity="danger"
                                @click="onCancel"
                            />
                        </div>
                    </template>
                </Toolbar>
            </div>
        </template>

        <template #content>
            <Skeleton v-if="loading" width="100%" height="200px" />
            <div v-else-if="errorLoading" class="p-4 text-red-600">
                Ocurrió un error al cargar el formulario. <br />
                {{ errorMessage }}
            </div>
            <Form
                v-else
                ref="formRef"
                v-slot="$form"
                :resolver="resolver"
                :initialValues="initialValues"
                @submit="onFormSubmit"
                class="grid grid-cols-6 gap-2 mt-4"
                aria-busy="loading"
            >
                <!-- Nombre -->
                <label for="nombre" class="flex items-center col-span-12 md:col-span-2"> Nombre del Grupo de Roles</label>
                <div class="col-span-12 md:col-span-4">
                    <InputText
                        id="nombre"
                        name="nombre"
                        maxlength="255"
                        v-model="model.nombre"
                        placeholder="Ingrese el nombre del grupo de roles"
                        fluid
                        :disabled="isEditMode"
                    />
                    <Message v-if="$form.nombre?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.nombre.error?.message }}
                    </Message>
                </div>

                <!-- Descripción -->
                <label for="descripcion" class="flex items-center col-span-12 md:col-span-2"> Descripción </label>
                <div class="col-span-12 md:col-span-4">
                    <Textarea
                        id="descripcion"
                        name="descripcion"
                        maxlength="500"
                        v-model="model.descripcion"
                        placeholder="Ingrese descripción"
                        fluid
                        rows="3"
                    />
                    <Message v-if="$form.descripcion?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.descripcion.error?.message }}
                    </Message>
                </div>
                <!-- Grupo de roles -->
                <label for="roles" class="flex items-center col-span-12 md:col-span-2">Roles</label>
                <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
                    <MultiSelect
                        class="w-full"
                        name="roles"
                        v-model="model.roles"
                        optionLabel="nombre"
                        :options="listRoles"
                        filter
                        placeholder="Seleccione rol"
                    />
                    <Message v-if="$form.roles?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.roles.error?.message }}
                    </Message>
                </div>

                <!-- Estado -->
                <label for="tipo" class="flex items-center col-span-12 md:col-span-2">Estado</label>
                <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
                    <Select
                        name="estado"
                        v-model="model.estado"
                        optionLabel="name"
                        optionValue="code"
                        :options="estadoOptions"
                        placeholder="Seleccione tipo"
                        class="w-full"
                    />
                    <Message v-if="$form.estado?.invalid" severity="error" size="small" variant="simple">
                        {{ $form.estado.error?.message }}
                    </Message>
                </div>
            </Form>
        </template>
    </Card>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import globals from '@/utils/globales';
import GrupoModel from '../models/GrupoModel';
import servicesGrupo from '@/modules/adm/services/GrupoServices';
import servicesRoles from '@/modules/adm/services/RolesServices';
import servicesGrupoRol from '@/modules/adm/services/GrupoRolService';

import { useErrorHandler } from '@/composables/useErrorHandler';
import RolModel from '../models/RolModel';
const { handleError } = useErrorHandler();

// Validación
const modelSchema = z.object({
    nombre: z.string().min(1, { message: 'El nombre es requerido.' }).default(''),
    descripcion: z.string().min(1, { message: 'La descripción es requerida.' }).default(''),
    estado: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default(''),
    roles: z.preprocess(
        (val) => {
            return Array.isArray(val) ? val : [];
        },
        z.array(z.string()).min(1, { message: 'Debe seleccionar al menos un rol.' })
    )
});

// Estado y referencias
const route = useRoute();
const router = useRouter();

const toast = useToast();
const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const model = reactive<GrupoModel>(new GrupoModel());
const resolver = zodResolver(modelSchema);

// Options
const estadoOptions = globals.estadoOptions;

const listRoles = ref([]);
const listTempRolIds = ref<number[]>([]);

// Computados
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Grupo de Roles`);

// Carga inicial
onMounted(async () => {
    await cargarRoles();

    const id = Number(route.params.id);
    if (id) {
        isEditMode.value = true;
        try {
            await cargaDatosPorId(id);
        } catch (e) {
            errorLoading.value = true;
            errorMessage.value = e;
            handleError(e, 'Error al cargar datos de inicio');
        }
    } else {
        initializarModel();
    }
    loading.value = false;
});

function initializarModel() {
    model.estado = globals.estadoOptions[0].code; // Asignar estado por defecto
    initialValues.value = toRaw(model);
}

async function cargaDatosPorId(id) {
    const data = await servicesGrupo.getById(id);
    Object.assign(model, new GrupoModel(data));

    await cargaDatosPorIdRol(id);
    listTempRolIds.value = Array.isArray(model.roles) ? model.roles.map((g) => g.id) : [];
    initialValues.value = toRaw(model);
}

async function cargaDatosPorIdRol(id) {
    const data = await servicesGrupoRol.getByIdGrupo(id);
    const dataRolesId = data.map((a) => a.rol_id);
    console.log(data);
    model.roles = listRoles.value.filter((g) => dataRolesId.includes(g.id));
}

async function cargarRoles() {
    listRoles.value = await servicesRoles.getAll();
}

// Validación extra
function validate() {
    if (!model.nombre.trim() || model.nombre.trim().length < 5) {
        toast.add({
            severity: 'warn',
            summary: 'Advertencia',
            detail: 'El nombre debe tener al menos 5 caracteres',
            life: 4000
        });
        return false;
    }
    return true;
}

// Helpers de formulario
function submitForm() {
    formRef.value?.submit();
}

function onFormSubmit({ valid }) {
    if (valid) handleSubmit();
}

// Submit final e interacciones con el servicio
async function handleSubmit() {
    if (!validate()) return;

    try {
        const timestamp = new Date().toISOString();
        const raw = toRaw(model);
        const payload = {
            ...raw,
            ...(isEditMode.value
                ? { user_updated: 'system', date_updated: timestamp }
                : { user_created: 'system', date_created: timestamp })
        };

        if (isEditMode.value) {
            const idGrupo = Number(route.params.id);
            await servicesGrupo.update(idGrupo, payload);
            await guardarGrupoRoles(idGrupo);
        } else {
            const nuevo = await servicesGrupo.create(payload);
            await guardarGrupoRoles(nuevo.id);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'grupo-list' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}
async function guardarGrupoRoles(grupoId: number) {
    const newRolesId = model.roles.map((g: Rol) => g.id);

    if (isEditMode.value) {
        if (!arraysIguales(newRolesId, listTempRolIds.value)) {
            await servicesGrupoRol.deleteByGrupoID(grupoId);
            await creaGrupoRoles(grupoId, newRolesId);
        }
    } else {
        await creaGrupoRoles(grupoId, newRolesId);
    }
}

async function creaGrupoRoles(grupoId: number, rolesIds: number[]) {
    console.log(' grupoId:' + grupoId + ' rolesIds:' + rolesIds);
    await Promise.all(
        rolesIds.map((rolId) => {
            const payload = {
                grupo_id: grupoId,
                rol_id: rolId,
                estado: 'A',
                user_created: 'system',
                date_created: new Date().toISOString()
            };

            return servicesGrupoRol.create(payload);
        })
    );
}

function onCancel() {
    router.push({ name: 'grupo-list' });
}

function arraysIguales(a: number[], b: number[]): boolean {
    if (a.length !== b.length) return false;
    return a.every((x) => b.includes(x));
}
</script>
