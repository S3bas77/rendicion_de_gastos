<template>
    <Breadcrumb
        class="p-1 !bg-transparent"
        :home="{ icon: 'pi pi-home', route: '/' }"
        :model="[{ label: 'Administración' }, { label: 'Roles' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]"
    />
    <div class="flex flex-col md:flex-row gap-2">
        <Card class="flex flex-col md:w-4/10 xl:w-5/10 2xl:w-5/10">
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
                    <label for="nombre" class="flex items-center col-span-12 md:col-span-2"> Nombre </label>
                    <div class="col-span-12 md:col-span-4">
                        <InputText
                            id="nombre"
                            name="nombre"
                            v-model="model.nombre"
                            maxlength="255"
                            placeholder="Ingrese nombre"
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
                            maxlength="500"
                            name="descripcion"
                            v-model="model.descripcion"
                            placeholder="Ingrese descripción"
                            fluid
                            rows="3"
                        />
                        <Message v-if="$form.descripcion?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.descripcion.error?.message }}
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
                            placeholder="Seleccione estado"
                            class="w-full"
                        />
                        <Message v-if="$form.estado?.invalid" severity="error" size="small" variant="simple">
                            {{ $form.estado.error?.message }}
                        </Message>
                    </div>
                </Form>
            </template>
        </Card>
        <div class="card md:w-6/10 xl:w-4/10 2xl:w-4/10">
            <TreeTable
                :value="treeTableData"
                selectionMode="checkbox"
                v-model:selectionKeys="selectedPermissions"
                :propagateSelectionUp="true"
                :propagateSelectionDown="true"
                scrollable
                scrollHeight="400px"
            >
                <Column expander header="Permiso de rol" class="min-w-90">
                    <template #body="slotProps">
                        <i :class="slotProps.node.data.icono" class="mr-2"></i>
                        {{ slotProps.node.data.nombre }}
                    </template>
                </Column>
                <Column field="ruta" header="Ruta" />
                <Column field="tipo" header="Tipo" />
            </TreeTable>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import TreeTable from 'primevue/treetable';
import Column from 'primevue/column';
import { z } from 'zod';
import { toRaw } from 'vue';
import { zodResolver } from '@primevue/forms/resolvers/zod';
// @ts-ignore
import globals from '@/utils/globales';
// @ts-ignore
import RolModel from '../models/RolModel';
// @ts-ignore
import servicesRoles from '@/modules/adm/services/RolesServices';
// @ts-ignore
import servicesPermiso from '@/modules/adm/services/PermisosServices';
// @ts-ignore
import servicesRolPermisos from '@/modules/adm/services/RolPermisoServices';

import { useErrorHandler } from '@/composables/useErrorHandler';
const { handleError } = useErrorHandler();

// Validación del formulario principal
const modelSchema = z.object({
    nombre: z.string().min(1, { message: 'El nombre es requerido.' }).default(''),
    descripcion: z.string().min(1, { message: 'La descripción es requerida.' }).default(''),
    estado: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default('')
});

// Referencias de estado
const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref<string>();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

// Datos del modelo y validación
const model = reactive<RolModel>(new RolModel());
const resolver = zodResolver(modelSchema);

// Permisos y selección
const treeTableData = ref<any[]>([]);
const selectedPermissions = ref<Record<string, boolean>>({});

// Opciones de estado
const estadoOptions = globals.estadoOptions;

// Títulos dinámicos
const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Rol`);

// Montaje inicial
onMounted(async () => {
    const id = Number(route.params.id);
    try {
        await cargaPermisos();

        if (id) {
            isEditMode.value = true;
            // 2) Cargar datos del rol
            await cargaDatosPorId(id);
            // 3) Cargar permisos asociados
            await cargaPermisosRoles(id);
        } else {
            initializarModel();
        }
    } catch (e) {
        errorLoading.value = true;
        errorMessage.value = (e as Error).message;
        handleError(e, 'Error al cargar datos iniciales');
    } finally {
        loading.value = false;
    }
});

// Inicialización para creación
function initializarModel() {
    model.estado = estadoOptions[0].code;
    initialValues.value = toRaw(model);
    selectedPermissions.value = {};
}

// Carga de datos del rol (sin permisos)
async function cargaDatosPorId(id: number) {
    const resp = await servicesRoles.getById(id);
    Object.assign(model, new RolModel(resp.data?.data ?? resp.data ?? resp));
    initialValues.value = toRaw(model);
}

// Carga del árbol de permisos
async function cargaPermisos() {
    const resp = await servicesPermiso.getAll();
    const lista = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
    treeTableData.value = buildTree(lista);
}

// Construye estructura anidada
function buildTree(list: any[] = []) {
    const map: Record<number, any> = {};
    list.forEach((item) => {
        map[item.id] = {
            key: String(item.id),
            data: {
                nombre: item.nombre,
                ruta: item.ruta,
                tipo: item.tipo,
                icono: item.icono
            },
            children: [] as any[]
        };
    });
    const roots: any[] = [];
    list.forEach((item) => {
        const node = map[item.id];
        if (item.id_padre != null && map[item.id_padre]) {
            map[item.id_padre].children.push(node);
        } else {
            roots.push(node);
        }
    });
    function sortRec(nodes: any[]) {
        nodes.sort((a, b) => {
            const ai = list.find((l) => String(l.id) === a.key)?.orden ?? 0;
            const bi = list.find((l) => String(l.id) === b.key)?.orden ?? 0;
            return ai - bi;
        });
        nodes.forEach((n) => sortRec(n.children));
    }
    sortRec(roots);
    return roots;
}

// Carga de permisos ya asignados al rol
async function cargaPermisosRoles(roleId: number) {
    const resp = await servicesRolPermisos.getByIdRol(roleId);
    const lista = resp.data?.data ?? resp.data ?? (Array.isArray(resp) ? resp : []);
    const permisoIds = lista.map((r: any) => r.permiso_id);

    // Inicializa todas las hojas seleccionadas
    selectedPermissions.value = Object.fromEntries(permisoIds.map((id) => [String(id), { checked: true, partialChecked: false }]));

    // Recorre recursivamente el árbol para marcar partialChecked en los padres
    const computePartial = (nodes: any[]) => {
        nodes.forEach((node) => {
            if (node.children?.length) {
                computePartial(node.children);

                const childStates = node.children.map((child) => selectedPermissions.value[child.key]);
                const checkedCount = childStates.filter((s) => s && s.checked).length;

                if (checkedCount > 0 && checkedCount < node.children.length) {
                    // Algunos hijos están marcados → partialChecked en el padre
                    selectedPermissions.value[node.key] = { checked: false, partialChecked: true };
                } else if (checkedCount === node.children.length) {
                    // Todos los hijos están marcados → checked en el padre
                    selectedPermissions.value[node.key] = { checked: true, partialChecked: false };
                }
            }
        });
    };

    computePartial(treeTableData.value);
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

// Formularios
function submitForm() {
    formRef.value?.submit();
}
function onFormSubmit({ valid }: { valid: boolean }) {
    if (valid) handleSubmit();
}

// Guardado principal + tabla intermedia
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
            const roleId = Number(route.params.id);
            await servicesRoles.update(roleId, payload);
            await guardarRolPermisos(roleId);
        } else {
            const nuevo = await servicesRoles.create(payload);
            await guardarRolPermisos(nuevo.data?.data.id ?? nuevo.id);
        }

        toast.add({
            severity: 'success',
            summary: 'Operación exitosa.',
            detail: 'Los datos se grabaron correctamente.',
            life: 3500
        });

        router.push({ name: 'roles-list' });
    } catch (e) {
        handleError(e, 'Error al guardar');
    }
}

// Elimina y vuelve a crear todos los permisos para el rol
async function guardarRolPermisos(roleId: number) {
    // Borrar existentes (se asume que existe este método en el servicio)
    await servicesRolPermisos.deleteByRolID(roleId);

    // Crear nuevos según selección
    const selectedIds = Object.entries(selectedPermissions.value)
        .filter(([_, sel]) => {
            if (typeof sel === 'boolean') {
                return sel; // si es true, se guarda
            }
            if (typeof sel === 'object') {
                return sel.checked === true || sel.partialChecked === true; // ✅ incluye padres parciales
            }
            return false;
        })
        .map(([key]) => parseInt(key, 10));

    await creaRolPermisos(roleId, selectedIds);
}

async function creaRolPermisos(roleId: number, permisoIds: number[]) {
    const timestamp = new Date().toISOString();
    await Promise.all(
        permisoIds.map((pid) => {
            const payload = {
                rol_id: roleId,
                permiso_id: pid,
                estado: 'A',
                user_created: 'system',
                date_created: timestamp
            };
            return servicesRolPermisos.create(payload);
        })
    );
}

function onCancel() {
    router.push({ name: 'roles-list' });
}
</script>
