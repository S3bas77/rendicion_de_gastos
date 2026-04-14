<template>
  <Breadcrumb class="p-1 !bg-transparent" :home="{ icon: 'pi pi-home', route: '/' }"
    :model="[{ label: 'Administración' }, { label: 'Usuarios' }, { label: isEditMode ? 'Editar' : 'Nuevo' }]" />
  <div class="flex flex-col md:flex-row gap-2">
    <Card class="order-last md:order-first flex flex-col md:w-8/10 xl:w-8/10 2xl:w-8/10">
      <template #title>
        <div class="fixed-buttons-form">
          <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
            <template #start>
              <span class="inline-block md:hidden ml-1">{{ titleShort }}</span>
              <span class="hidden md:inline-block ml-1">{{ titleFull }}</span>
            </template>
            <template #end>
              <div class="flex gap-2">
                <Button class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                  label="Restablecer Contraseña" icon="pi pi-envelope" severity="secondary"
                  :disabled="sendingReset || !isEditMode || !model.correo" @click="onSendResetLink" />
                <Button class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                  :label="checkingDup ? 'Verificando...' : 'Guardar'" icon="pi pi-save" severity="success"
                  :disabled="saveDisabled" @click="submitForm" />

                <Button type="button" class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                  label="Cancelar" icon="pi pi-times" severity="danger" @click="onCancel" />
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
        <Form v-else ref="formRef" v-slot="$form" :resolver="resolver" :initialValues="initialValues"
          @submit="onFormSubmit" class="grid grid-cols-12 gap-2 xs:mt-20 md:mt-0">
          <!-- Tipo de usuario -->
          <label for="tipo" class="flex items-center col-span-12 md:col-span-2">Tipo de usuario</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <Select name="tipo" v-model="model.tipo" optionLabel="name" optionValue="code" :options="tipoUsuarioOptions"
              placeholder="Seleccione tipo" class="w-full" @change="onTipoUsuarioSelect" />
            <Message v-if="$form.tipo?.invalid" severity="error" size="small" variant="simple">
              {{ $form.tipo.error?.message }}
            </Message>
          </div>

          <label for="user_code_sap" class="flex items-center col-span-12 md:col-span-2">Usuario SAP</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <InputText v-model="model.user_code_sap" name="user_code_sap" placeholder="Código SAP" maxlength="255" fluid
              :class="{ 'p-invalid': !!$form.user_code_sap?.invalid }" />
            <Message v-if="$form.user_code_sap?.invalid" severity="error" size="small" variant="simple">
              {{ $form.user_code_sap?.error?.message }}
            </Message>
          </div>

          <!-- Empleado SAP -->
          <label v-if="model.tipo === 'empleado'" for="sap_codigo_empleado"
            class="flex items-center col-span-12 md:col-span-2">
            Empleado
          </label>
          <div v-if="model.tipo === 'empleado'" class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <AutoComplete name="sap_codigo_empleado" class="w-full" v-model="selectedEmpleado"
              :suggestions="listEmpleadosFiltered" @item-select="onEmpleadoSelect" @complete="searchDropdownEmpleado"
              :optionLabel="(emp) => `${emp.employee_sap_code} – ${emp.full_name}`" dropdown
              placeholder="Buscar empleado..." :forceSelection="false" :showClear="true"
              @update:modelValue="onEmpleadoInput" @clear="onEmpleadoCleared">
              <template #item="slotProps">
                <div class="flex flex-col">
                  <span class="font-semibold">{{ slotProps.option.employee_sap_code }}</span>
                  <small class="text-sm text-gray-600">{{ slotProps.option.full_name }}</small>
                </div>
              </template>
            </AutoComplete>

            <Message v-if="$form.sap_codigo_empleado?.invalid" severity="error" size="small" variant="simple">
              {{ $form.sap_codigo_empleado.error?.message }}
            </Message>
            <Message v-if="duplicateUser" severity="warn" size="small" variant="simple">
              Ya existe un usuario con el código {{ model.sap_codigo_empleado }}
              <template v-if="duplicateUser.username || duplicateUser.correo">
                ({{ duplicateUser.username || duplicateUser.correo }}).
              </template>
              No podrás guardar hasta cambiar el código.
            </Message>
          </div>

          <!-- Cliente SAP -->
          <label v-if="model.tipo === 'cliente'" for="sap_codigo_empleado"
            class="flex items-center col-span-12 md:col-span-2">
            Cliente
          </label>
          <div v-if="model.tipo === 'cliente'" class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <AutoComplete name="sap_codigo_empleado" class="w-full" v-model="selectedCliente"
              :suggestions="listClientesFiltered" @item-select="onClienteSelect" @complete="searchDropdownCliente"
              :optionLabel="(cli) => `${getClienteCode(cli)} – ${getClienteName(cli)}`" dropdown
              placeholder="Buscar cliente..." :class="{ 'p-invalid': !!duplicateUser }" :forceSelection="false"
              :showClear="true" @update:modelValue="onClienteInput" @clear="onClienteCleared">
              <template #item="slotProps">
                <div class="flex flex-col">
                  <span class="font-semibold">{{ getClienteCode(slotProps.option) }}</span>
                  <small class="text-sm text-gray-600">{{ getClienteName(slotProps.option) }}</small>
                </div>
              </template>
            </AutoComplete>

            <Message v-if="$form.sap_codigo_empleado?.invalid" severity="error" size="small" variant="simple">
              {{ $form.sap_codigo_empleado.error?.message }}
            </Message>

            <!-- Aviso de duplicado (igual que en Empleado) -->
            <Message v-if="duplicateUser" severity="warn" size="small" variant="simple">
              Ya existe un usuario con el código {{ model.sap_codigo_empleado }}
              <template v-if="duplicateUser.username || duplicateUser.correo">
                ({{ duplicateUser.username || duplicateUser.correo }}).
              </template>
              No podrás guardar hasta cambiar el código.
            </Message>
          </div>

          <!-- Unidad de negocio -->
          <label for="business_unit_id" class="flex items-center col-span-12 md:col-span-2">Unidad de negocio</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <Dropdown class="w-full" v-model="model.business_unit_id" :options="listBusinessUnits"
              optionLabel="company_name" optionValue="id" placeholder="Selecciona una unidad de negocio" />
            <Message v-if="$form.business_unit_id?.invalid" severity="error" size="small" variant="simple">
              {{ $form.business_unit_id.error?.message }}
            </Message>
          </div>

          <!-- Nombre de usuario -->
          <label for="username" class="flex items-center col-span-12 md:col-span-2">Nombre de usuario</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <InputText v-model="model.username" name="username" placeholder="Usuario" maxlength="255" fluid
              :disabled="isEditMode" :class="{ 'p-invalid': !!serverErrors.username || $form.username?.invalid }" />
            <Message v-if="serverErrors.username || $form.username?.invalid" severity="error" size="small"
              variant="simple">
              {{ serverErrors.username || $form.username.error?.message }}
            </Message>
          </div>

          <!-- Correo electrónico -->
          <label for="correo" class="flex items-center col-span-12 md:col-span-2">Correo electrónico</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <InputText name="correo" v-model="model.correo" maxlength="255" placeholder="Ingrese el correo electrónico"
              fluid :class="{ 'p-invalid': !!serverErrors.correo || $form.correo?.invalid }" />
            <!-- error que viene del servidor (correo duplicado) -->
            <Message v-if="serverErrors.correo" severity="error" size="small" variant="simple">
              {{ serverErrors.correo }}
            </Message>
            <!-- error que viene del schema -->
            <Message v-if="$form.correo?.invalid" severity="error" size="small" variant="simple">
              {{ $form.correo.error?.message }}
            </Message>
          </div>

          <!-- Grupo de roles -->
          <label for="grupos" class="flex items-center col-span-12 md:col-span-2">Grupo de roles</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <MultiSelect class="w-full" name="grupos" v-model="model.grupos" optionLabel="nombre" :options="listGrupos"
              filter placeholder="Seleccione grupo" />
            <Message v-if="$form.grupos?.invalid" severity="error" size="small" variant="simple">
              {{ $form.grupos.error?.message }}
            </Message>
          </div>

          <!-- Estado -->
          <label for="estado" class="flex items-center col-span-12 md:col-span-2">Estado</label>
          <div class="col-span-12 md:col-span-4 pb-2 md:pb-0 mr-2">
            <Select name="estado" v-model="model.estado" optionLabel="name" optionValue="code" :options="estadoOptions"
              placeholder="Seleccione un estado" class="w-full" />
            <Message v-if="$form.estado?.invalid" severity="error" size="small" variant="simple">
              {{ $form.estado.error?.message }}
            </Message>
          </div>
        </Form>
      </template>
    </Card>

    <div v-if="!isEditMode" class="order-first md:order-last md:w-3/10 xl:w-2/10 2xl:w-2/10">
      <Message closable icon="pi pi-exclamation-triangle" severity="secondary" class="text-justify !bg-surface-50">
        El <span class="font-bold">usuario</span> se enviara las credencial al correo del usario, se solicitará al
        usuario
        que
        cambie obligatoriamente la contraseña en su primer acceso.
      </Message>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, onMounted, toRaw, nextTick, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { z } from 'zod';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import globals from '@/utils/globales';
import serviceEmpleado from '@/modules/sap/services/EmpleadoService';
import serviceGrupo from '@/modules/adm/services/GrupoServices';
import serviceUsuario from '@/modules/adm/services/UsuarioServices';
import serviceUsuarioGrupo from '@/modules/adm/services/UsuarioGrupoServices';
import businessUnitService from '@/modules/sap/services/BusinessUnitService';
import customerService from '@/modules/sap/services/CustomerService';

import UsuarioModel from '../models/UsuarioModel';

import { useErrorHandler } from '@/composables/useErrorHandler';
import { requestPasswordReset } from '@/modules/auth/services/passwordResetService';

const { handleError } = useErrorHandler();

function cleanText(v: any) {
  return String(v ?? '')
    .replace(/\u00A0/g, '')
    .replace(/[\u200B-\u200D\uFEFF]/g, '')
    .trim();
}

// validación
const modelSchema = z.object({
  username: z.preprocess((v) => cleanText(v), z.string().min(1, { message: 'El usuario es requerido.' })),
  correo: z.string().min(1, { message: 'El correo es requerido.' }).default(''),
  fecha_validez: z.date({ required_error: 'La fecha fin acceso es requerida.' }).default(null),
  estado: z.string().min(1, { message: 'Debe seleccionar el estado.' }).default(''),
  //user_code_sap: z.string().min(1, { message: 'El código SAP es requerido.' }).default(''),
  business_unit_id: z.any(),
  grupos: z.preprocess(
    (val) => (Array.isArray(val) ? val : []),
    z.array(z.any()).min(1, { message: 'Debe seleccionar al menos un grupo.' })
  )
});

const route = useRoute();
const router = useRouter();
const toast = useToast();

const loading = ref(true);
const errorLoading = ref(false);
const errorMessage = ref();

const isEditMode = ref(false);
const formRef = ref();
const initialValues = ref({});

const listGrupos = ref<any[]>([]);
const listCliente = ref<any[]>([]);
const listEmpleados = ref<any[]>([]);
const listBusinessUnits = ref<any[]>([]);

const listClientesFiltered = ref<any[]>([]);
const listEmpleadosFiltered = ref<any[]>([]);

// autocomplete
const selectedEmpleado = ref<any>(null);
const selectedCliente = ref<any>(null);

const listTempGrupoIds = ref<number[]>([]);

const estadoOptions = globals.estadoOptions;
const tipoUsuarioOptions = globals.tipoUsuarioOptions;

const model = reactive<UsuarioModel>(new UsuarioModel());
const resolver = zodResolver(modelSchema);

// para saber si cambió el correo
const originalEmail = ref('');

const titleShort = computed(() => (isEditMode.value ? 'Editar' : 'Nuevo'));
const titleFull = computed(() => `${titleShort.value} Usuario`);

onMounted(async () => {
  try {
    await loadBusinessUnit();
    await cargaListadoClientes();
    await cargarListadoEmpleados();
    await cargarListadoGrupos();

    const id = Number(route.params.id);
    if (id) {
      isEditMode.value = true;
      await cargaDatosPorId(id);
    } else {
      await inicializarModel();
    }
  } catch (e) {
    errorLoading.value = true;
    errorMessage.value = e;
    handleError(e, 'Error al cargar datos de inicio');
  } finally {
    loading.value = false;
  }
});

async function loadBusinessUnit() {
  const resp = await businessUnitService.getAll();
  listBusinessUnits.value = resp;
}

async function inicializarModel() {
  model.tipo = tipoUsuarioOptions[0].code;
  model.estado = 'A';
  model.fecha_validez = new Date(new Date().setFullYear(new Date().getFullYear() + 5));
  originalEmail.value = '';

  initialValues.value = toRaw(model);

  await nextTick();
  if (formRef.value?.setFieldValue) {
    formRef.value.setFieldValue('correo', model.correo);
  }
}

const sendingReset = ref(false);
const resetSent = ref(false);

async function onSendResetLink() {
  resetSent.value = false;

  const correo = String(model.correo || '').trim();
  if (!correo) {
    toast.add({
      severity: 'warn',
      summary: 'Correo requerido',
      detail: 'Debe ingresar un correo para enviar el enlace.',
      life: 4000
    });
    return;
  }

  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  if (!emailRegex.test(correo)) {
    toast.add({
      severity: 'warn',
      summary: 'Correo inválido',
      detail: 'El formato del correo no es válido.',
      life: 4000
    });
    return;
  }

  try {
    sendingReset.value = true;
    await requestPasswordReset(correo);
    resetSent.value = true;
    toast.add({
      severity: 'success',
      summary: 'Solicitud enviada',
      detail: 'Si el correo existe, se envió el enlace.',
      life: 3500
    });
  } catch (e: any) {
    resetSent.value = true;
    toast.add({
      severity: 'info',
      summary: 'Solicitud registrada',
      detail: 'Si el correo existe, recibirá el enlace.',
      life: 3500
    });
  } finally {
    sendingReset.value = false;
  }
}

function validate() {
  if (model.tipo === 'sap' && (!model.sap_codigo_empleado || model.sap_codigo_empleado.trim().length < 1)) {
    toast.add({
      severity: 'warn',
      summary: 'Advertencia',
      detail: 'Debe seleccionar un empleado SAP',
      life: 4000
    });
    return false;
  }
  return true;
}

// Duplicado por código SAP (empleado/cliente)
const checkingDup = ref(false);
const duplicateUser = ref<any | null>(null);

// Deshabilita Guardar si está chequeando o si hay duplicado (en creación)
const saveDisabled = computed(() => checkingDup.value || (!!duplicateUser.value && !isEditMode.value));

async function checkDuplicateBySap(showToast = false): Promise<boolean> {
  // Solo valida si el tipo requiere SAP
  if (!(model.tipo === 'empleado' || model.tipo === 'cliente')) {
    duplicateUser.value = null;
    return false;
  }

  const codigo = String(model.sap_codigo_empleado || '').trim();
  if (!codigo) {
    duplicateUser.value = null;
    return false;
  }

  checkingDup.value = true;
  try {
    const excludeId = isEditMode.value ? Number(route.params.id) : undefined;
    const exists = await serviceUsuario.existsBySapCode(codigo, excludeId);

    if (!exists) {
      duplicateUser.value = null;
      return false;
    }

    // Trae detalles opcionalmente (para mostrar username/correo)
    const u = await serviceUsuario.findBySapCode(codigo).catch(() => null);

    // Si es edición y coincide con el mismo id, no es duplicado efectivo
    if (u && excludeId && Number(u.id) === excludeId) {
      duplicateUser.value = null;
      return false;
    }

    duplicateUser.value = u || { sap_codigo_empleado: codigo };

    if (showToast) {
      toast.add({
        severity: 'warn',
        summary: 'Código SAP ya registrado',
        detail: `El código ${codigo} ya pertenece a un usuario existente.`,
        life: 6000
      });
    }
    return true;
  } finally {
    checkingDup.value = false;
  }
}

watch(
  () => model.tipo,
  () => {
    checkDuplicateBySap(false);
  }
);
watch(
  () => model.sap_codigo_empleado,
  () => {
    checkDuplicateBySap(false);
  }
);

async function cargaDatosPorId(id: number) {
  const data = await serviceUsuario.getById(id);
  Object.assign(model, new UsuarioModel(data));

  await cargaDatosGruposPorIdUser(id);
  listTempGrupoIds.value = Array.isArray(model.grupos) ? model.grupos.map((g: any) => g.id) : [];

  originalEmail.value = String(model.correo || '')
    .trim()
    .toLowerCase();

  // cliente
  if (model.tipo === 'cliente' && model.sap_codigo_empleado) {
    const codeFromDb = String(model.sap_codigo_empleado).trim();
    const cli = listCliente.value.find((c: any) => getClienteCode(c) === codeFromDb);
    if (cli) {
      selectedCliente.value = cli;
      model.full_name = getClienteName(cli);
      if (!model.correo) {
        model.correo = cleanText(cli?.mail || cli?.email || '');
      }
    }
  }

  // empleado
  if (model.tipo === 'empleado' && model.sap_codigo_empleado) {
    const emp = listEmpleados.value.find(
      (e: any) => String(e.employee_sap_code || '').trim() === String(model.sap_codigo_empleado || '').trim()
    );
    if (emp) {
      selectedEmpleado.value = emp;
      model.full_name = emp.full_name;
      if (!model.correo) {
        model.correo = cleanText(emp?.mail);
      }
    }
  }

  initialValues.value = toRaw(model);

  await nextTick();
  if (formRef.value?.setFieldValue) {
    formRef.value.setFieldValue('correo', model.correo);
  }
}

async function cargaDatosGruposPorIdUser(id: number) {
  const usuarioGrupos = await serviceUsuarioGrupo.getByIdUser(id);
  const grupoIds = usuarioGrupos.map((a: any) => a.grupo_id);
  model.grupos = listGrupos.value.filter((g: any) => grupoIds.includes(g.id));
}

async function cargaListadoClientes() {
  const response = await customerService.getAll('A');
  listCliente.value = response;
  listClientesFiltered.value = response;
}

async function cargarListadoEmpleados() {
  const empleados = await serviceEmpleado.getAll();
  listEmpleados.value = empleados;
  listEmpleadosFiltered.value = [...empleados];
}

function onTipoUsuarioSelect(event: any) {
  model.tipo = event.value;
  selectedEmpleado.value = null;
  selectedCliente.value = null;
  model.full_name = '';
  model.sap_codigo_empleado = '';
}

async function onEmpleadoSelect(event: any) {
  const emp = event.value;
  if (!emp) return;

  model.sap_codigo_empleado = emp.employee_sap_code;
  model.full_name = emp.full_name;
  model.correo = cleanText(emp?.mail);

  if (formRef.value?.setFieldValue) {
    formRef.value.setFieldValue('correo', model.correo);
  }

  await checkDuplicateBySap(false);
}

function getClienteCode(cli: any) {
  return (
    cli?.customer_sap_code ||
    cli?.sap_codigo_empleado ||
    cli?.employee_sap_code ||
    cli?.customer_code ||
    cli?.card_code ||
    cli?.CardCode ||
    cli?.code ||
    cli?.Code ||
    ''
  );
}

function getClienteName(cli: any) {
  return cli?.full_name || cli?.customer_name || cli?.card_name || cli?.CardName || cli?.name || cli?.Name || '';
}

async function onClienteSelect(event: any) {
  const cli = event.value;
  if (!cli) return;

  const code = getClienteCode(cli);
  const name = getClienteName(cli);

  model.sap_codigo_empleado = code;
  model.full_name = name;

  const posibleCorreo = cleanText(cli?.mail || cli?.email || '');
  if (posibleCorreo) {
    model.correo = posibleCorreo;
    if (formRef.value?.setFieldValue) {
      formRef.value.setFieldValue('correo', model.correo);
    }
  }

  await checkDuplicateBySap(false);
}

async function cargarListadoGrupos() {
  listGrupos.value = await serviceGrupo.getAll();
}

function submitForm() {
  formRef.value?.submit();
}

function onCancel() {
  router.push({ name: 'usuarios-list' });
}

async function searchDropdownEmpleado({ query }: { query: string }) {
  if (!query.trim().length) {
    listEmpleadosFiltered.value = [...listEmpleados.value];
  } else {
    const q = query.toLowerCase();
    listEmpleadosFiltered.value = listEmpleados.value.filter((e: any) => {
      const code = String(e.employee_sap_code || '').toLowerCase();
      const name = String(e.full_name || '').toLowerCase();
      return code.includes(q) || name.includes(q);
    });
  }
}

function onClienteInput(val: any) {
  // Cuando escribe texto libre
  if (typeof val === 'string') {
    // Si está borrando todo
    if (val.trim() === '') {
      selectedCliente.value = null;
      model.sap_codigo_empleado = '';
      model.full_name = '';
      duplicateUser.value = null;
    }
    // No toques el correo aquí; solo se setea al seleccionar.
  }
}

function onClienteCleared() {
  // Botón X del showClear
  selectedCliente.value = null;
  model.sap_codigo_empleado = '';
  model.full_name = '';
  duplicateUser.value = null;
}

function onEmpleadoInput(val: any) {
  if (typeof val === 'string') {
    if (val.trim() === '') {
      selectedEmpleado.value = null;
      model.sap_codigo_empleado = '';
      model.full_name = '';
      duplicateUser.value = null;
    }
  }
}

function onEmpleadoCleared() {
  selectedEmpleado.value = null;
  model.sap_codigo_empleado = '';
  model.full_name = '';
  duplicateUser.value = null;
}

async function searchDropdownCliente({ query }: { query: string }) {
  if (!query.trim().length) {
    listClientesFiltered.value = [...listCliente.value];
  } else {
    const q = query.toLowerCase();
    listClientesFiltered.value = listCliente.value.filter((c: any) => {
      const code = getClienteCode(c).toLowerCase();
      const name = getClienteName(c).toLowerCase();
      return code.includes(q) || name.includes(q);
    });
  }
}

function onFormSubmit({ valid }: { valid: boolean }) {
  if (valid) handleSubmit();
}

const serverErrors = reactive<{ [k: string]: string }>({
  username: '',
  correo: ''
});

function clearServerErrors() {
  Object.keys(serverErrors).forEach((k) => (serverErrors[k] = ''));
}

function showValidationToast(e: any, fallback = 'Validación fallida') {
  const lines = Array.isArray(e.details)
    ? e.details.map((d: any) => {
      const field = (d.field || d.param || d.name || '').toString();
      return field ? `• ${field}: ${d.message}` : `• ${d.message}`;
    })
    : [];

  toast.add({
    severity: e.status === 409 ? 'warn' : 'error',
    summary: 'Revisa los datos',
    detail: lines.length ? lines.join('\n') : e.message || fallback,
    life: 7000
  });
}

function focusFirstErrorField(e: any) {
  const fields = (e.details || []).map((d: any) => String(d.field || '').toLowerCase());
  const first = fields.find((f) => !!f);
  if (!first) return;

  const map: Record<string, string> = {
    username: 'username',
    correo: 'correo',
    email: 'correo',
    business_unit_id: 'business_unit_id'
  };

  const name = map[first] || first;
  requestAnimationFrame(() => {
    document.querySelector(`input[name="${name}"], select[name="${name}"]`)?.focus();
  });
}

/**
 * Usa solo serviceUsuario.getByEmail.
 * 200 → ocupado
 * 404 → libre
 * otro → error real
 */
async function validateEmailUnique(email: string, currentUserId: number | null): Promise<boolean> {
  if (!email) {
    //      console.log('[validateEmailUnique] sin email → true');
    return true;
  }

  //  console.log('[validateEmailUnique] verificando correo:', email, 'currentUserId:', currentUserId);

  try {
    const resp = await serviceUsuario.getByEmail(email);
    //      console.log('[validateEmailUnique] respuesta OK de getByEmail:', resp);

    const candidate = resp?.data ? resp.data : resp;
    if (!candidate) {
      //          console.log('[validateEmailUnique] no vino candidate → true');
      return true;
    }

    const foundId = Number(candidate.id ?? candidate.ID ?? 0);
    //      console.log('[validateEmailUnique] encontrado usuario con id:', foundId);

    if (currentUserId && foundId === currentUserId) {
      //          console.log('[validateEmailUnique] es el mismo usuario que edita → true');
      return true;
    }

    //      console.log('[validateEmailUnique] correo en uso por otro usuario → false');
    return false;
  } catch (e: any) {
    const status = e?.response?.status || e?.status;
    //      console.log('[validateEmailUnique] error en getByEmail:', e, 'status:', status);

    if (status === 404) {
      //          console.log('[validateEmailUnique] 404 → correo libre → true');
      return true;
    }

    toast.add({
      severity: 'error',
      summary: 'Error verificando correo',
      detail: 'No se pudo verificar si el correo está en uso. Intente nuevamente.',
      life: 6000
    });
    return false;
  }
}

async function handleSubmit() {
  if (!validate()) return;
  clearServerErrors();

  console.log('[handleSubmit] iniciando guardado...');

  try {
    const timestamp = new Date().toISOString();
    const raw = toRaw(model);

    console.log('[handleSubmit] model crudo:', raw);

    const correoLimpio = String(raw.correo || '')
      .trim()
      .toLowerCase();
    const isEditing = isEditMode.value;
    const currentId = Number(route.params.id) || null;

    console.log('[handleSubmit] correoLimpio:', correoLimpio, 'isEditing:', isEditing, 'currentId:', currentId);

    const emailOk = await validateEmailUnique(correoLimpio, isEditing ? currentId : null);
    console.log('[handleSubmit] resultado validateEmailUnique:', emailOk);

    if (!emailOk) {
      console.warn('[handleSubmit] correo NO válido (ocupado o error) → detener');
      serverErrors.correo = 'El correo ya está registrado.';
      focusFirstErrorField({ details: [{ field: 'correo' }] });
      return;
    }
    /*         raw.grupos = Array.isArray(raw.grupos)
                ? raw.grupos.map((g: any) => (typeof g === 'object' && g !== null ? g.id : g))
                : []; */
    let requiereSap = raw.grupos.some(g => g === 6 || g === 7);
    if (isEditMode) {
      const newGroupIds = model.grupos.map((g: any) => g.id ?? g);
      if (!arraysIguales(newGroupIds, listTempGrupoIds.value)) {
        requiereSap = newGroupIds.some(g => g === 6 || g === 7);
      } else {
        requiereSap = listTempGrupoIds.value.some(g => g === 6 || g === 7);
      }
    }

    if (requiereSap && (!model.user_code_sap || model.user_code_sap === "" || model.user_code_sap.trim().length === 0)) {
      toast.add({
        severity: 'warn',
        summary: 'Operación no exitosa.',
        detail: 'Roles: Contabilidad o Tesorería requieren ingresar Usuario SAP',
        life: 3500
      });
      return;
    }

    const basePayload: any = {
      ...raw,
      username: String(raw.username || '')
        .trim()
        .toLowerCase(),
      correo: correoLimpio,
      // IMPORTANTE: mapear al nombre que espera el backend
      nombre_completo: model.full_name || raw.full_name || raw.nombre_completo || '',
      ...(isEditing ? { user_updated: 'system', date_updated: timestamp } : { user_created: 'system', date_created: timestamp }),
      ...(model.tipo === 'empleado' || model.tipo === 'cliente'
        ? { sap_codigo_empleado: model.sap_codigo_empleado || null }
        : { sap_codigo_empleado: null })
    };

    // limpiamos campos que no deben ir al backend
    delete basePayload.pass;
    delete basePayload.grupos;
    // borramos full_name para que solo viaje nombre_completo
    delete basePayload.full_name;

    console.log('[handleSubmit] payload que se enviará al backend:', basePayload);

    if (isEditing) {
      const userId = Number(route.params.id);
      console.log('[handleSubmit] editando usuario id=', userId);
      const respUpdate = await serviceUsuario.update(userId, basePayload);
      console.log('[handleSubmit] respuesta update:', respUpdate);

      await guardarUsuarioGrupos(userId);
    } else {
      // En creación, bloquea guardado si existe duplicado por código SAP
      if (!isEditMode.value) {
        console.log('[handleSubmit] validando duplicado por SAP antes de crear, codigo:', model.sap_codigo_empleado);
        const dup = await checkDuplicateBySap(true);
        console.log('[handleSubmit] resultado checkDuplicateBySap en create:', dup);

        if (dup) {
          focusFirstErrorField({
            details: [{ field: 'sap_codigo_empleado', message: 'Código SAP ya registrado' }]
          });
          return;
        }
      }

      console.log('[handleSubmit] creando usuario nuevo con payload:', basePayload);
      const respCreate = await serviceUsuario.create(basePayload);
      console.log('[handleSubmit] respuesta create:', respCreate);

      const newId = respCreate?.id ?? respCreate?.data?.id ?? null;
      console.log('[handleSubmit] newId detectado:', newId);

      if (!newId) {
        console.warn('[handleSubmit] create NO devolvió id, no se puede crear grupos');
      } else {
        await guardarUsuarioGrupos(Number(newId));
      }
    }

    toast.add({
      severity: 'success',
      summary: 'Operación exitosa.',
      detail: 'Los datos se grabaron correctamente.',
      life: 3500
    });
    router.push({ name: 'usuarios-list' });
  } catch (e: any) {
    console.error('[handleSubmit] error al guardar:', e);

    const status = e?.response?.status || e?.status;

    if ([400, 409, 422].includes(status)) {
      showValidationToast(e, 'Revisa los campos del formulario');
      focusFirstErrorField(e);
      return;
    }

    toast.add({
      severity: 'error',
      summary: 'Error al guardar',
      detail: e?.message || e?.response?.data?.message || 'Ocurrió un error inesperado',
      life: 6000
    });
  }
}

async function guardarUsuarioGrupos(usuarioId: number) {
  // console.log('[guardarUsuarioGrupos] para usuarioId=', usuarioId);
  const newGroupIds = model.grupos.map((g: any) => g.id ?? g);
  // console.log('[guardarUsuarioGrupos] grupos a guardar:', newGroupIds);

  if (isEditMode.value) {
    if (!arraysIguales(newGroupIds, listTempGrupoIds.value)) {
      //        console.log('[guardarUsuarioGrupos] cambiaron los grupos, borrando y creando...');
      await serviceUsuarioGrupo.deleteByUserID(usuarioId);
      await creaUsuarioGrupos(usuarioId, newGroupIds);
    } else {
      //        console.log('[guardarUsuarioGrupos] grupos sin cambios, no se hace nada');
    }
  } else {
    //    console.log('[guardarUsuarioGrupos] usuario nuevo, creando grupos...');
    await creaUsuarioGrupos(usuarioId, newGroupIds);
  }
}

async function creaUsuarioGrupos(usuarioId: number, grupoIds: number[]) {
  await Promise.all(
    grupoIds.map((grupoId) => {
      const payload = {
        usuario_id: usuarioId,
        grupo_id: grupoId,
        estado: 'A',
        user_created: 'system',
        date_created: new Date().toISOString()
      };
      return serviceUsuarioGrupo.create(payload);
    })
  );
}

function arraysIguales(a: number[], b: number[]): boolean {
  if (a.length !== b.length) return false;
  return a.every((x) => b.includes(x));
}
</script>
