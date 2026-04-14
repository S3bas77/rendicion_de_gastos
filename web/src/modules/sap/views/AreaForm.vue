<template>
  <Breadcrumb class="p-1 !bg-transparent" :home="{ icon: 'pi pi-home', route: '/' }" :model="[
    { label: 'Maestros' },
    { label: 'Áreas', to: '/masters/practical-areas' },
    { label: isEdit ? 'Editar Área' : 'Nueva Área' }
  ]" />

  <!-- Form (PrimeVue Forms) -->
  <Form :key="formKey" v-slot="$form" class="w-full" :initialValues="initialValues" :resolver="resolver"
    :validateOnValueUpdate="false" :validateOnBlur="true" @submit="onFormSubmit">
    <Card class="flex flex-col md:w-full xl:w-8/10 2xl:w-6/10">
      <template #title>
        <div class="fixed-buttons-form">
          <Toolbar class="!p-2 !rounded-2xl" style="background: transparent">
            <template #start>
              <span class="inline-block md:hidden ml-1">
                {{ isEdit ? 'Editar' : 'Nueva' }}
              </span>
              <span class="hidden md:inline-block ml-1">
                {{ isEdit ? 'Editar Área Práctica' : 'Nueva Área Práctica' }}
              </span>
            </template>

            <template #end>
              <div class="flex gap-2">
                <Button type="submit" class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                  label="Guardar" icon="pi pi-save" severity="success" :loading="saving" />
                <Button type="button" class="[&_.p-button-label]:hidden sm:[&_.p-button-label]:inline-block"
                  label="Cancelar" icon="pi pi-times" severity="danger" :disabled="saving" @click="cancel" />
              </div>
            </template>
          </Toolbar>
        </div>
      </template>

      <template #content>
        <!-- ===== Formulario de Áreas ===== -->
        <div class="grid grid-cols-6 gap-2 mt-4" novalidate>
          <!-- area_code (REQUERIDO) -->
          <label for="area_code" class="flex items-center col-span-12 md:col-span-2"> Código </label>
          <div class="col-span-12 md:col-span-4">
            <InputText id="area_code" name="area_code" maxlength="50" placeholder="Código de área" class="w-full"
              :class="{ 'p-invalid': $form.area_code?.invalid }" />

            <template v-if="$form.area_code?.invalid">
              <Message v-for="(err, idx) of ($form.area_code?.errors ?? [])" :key="idx" severity="error" size="small"
                variant="simple">
                {{ err.message }}
              </Message>
            </template>
          </div>

          <!-- area_name (REQUERIDO) -->
          <label for="area_name" class="flex items-center col-span-12 md:col-span-2"> Nombre </label>
          <div class="col-span-12 md:col-span-4">
            <InputText id="area_name" name="area_name" maxlength="50" placeholder="Nombre de área" class="w-full"
              :class="{ 'p-invalid': $form.area_name?.invalid }" />

            <template v-if="$form.area_name?.invalid">
              <Message v-for="(err, idx) of ($form.area_name?.errors ?? [])" :key="idx" severity="error" size="small"
                variant="simple">
                {{ err.message }}
              </Message>
            </template>
          </div>

          <!-- status -->
          <label for="status" class="flex items-center col-span-12 md:col-span-2"> Estado </label>
          <div class="col-span-12 md:col-span-4">
            <Dropdown id="status" name="status" :options="statusOptions" optionLabel="label" optionValue="value"
              placeholder="Seleccione estado" class="w-full" />
          </div>
        </div>

        <!-- ===== Subáreas debajo ===== -->
        <div class="mt-6">
          <div class="flex items-center justify-between mb-2">
            <div class="font-semibold text-surface-700">Subáreas</div>

            <Button type="button" icon="pi pi-plus" variant="text" severity="secondary" size="small"
              v-tooltip="'Agregar subárea'" @click="addSubareaRow" />
          </div>

          <DataTable :value="subareas" dataKey="rowKey" size="small" stripedRows class="p-datatable-sm"
            tableStyle="table-layout:auto; width:100%;">
            <Column header="ID subárea TM" class="min-w-40">
              <template #body="{ data }">
                <InputText v-model="data.id_subarea_tm" maxlength="10" placeholder="TM" class="w-full" />
              </template>
            </Column>

            <Column header="ID subárea SAP" class="min-w-40">
              <template #body="{ data }">
                <InputText v-model="data.id_subarea_sap" maxlength="50" placeholder="SAP" class="w-full" />
              </template>
            </Column>

            <Column header="Sub Área" class="min-w-60">
              <template #body="{ data }">
                <InputText v-model="data.subarea_name" maxlength="50" placeholder="Nombre de subárea" class="w-full" />
              </template>
            </Column>

            <Column header="" headerStyle="width:3rem" bodyStyle="text-align:right">
              <template #body="{ data }">
                <Button type="button" icon="pi pi-trash" variant="text" severity="danger" size="small"
                  v-tooltip="'Eliminar'" @click="removeSubareaRow(data)" />
              </template>
            </Column>
          </DataTable>

          <Message v-if="subareasError" severity="error" size="small" variant="simple" class="mt-2">
            {{ subareasError }}
          </Message>
        </div>
      </template>
    </Card>
  </Form>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useToast } from 'primevue/usetoast';

import Breadcrumb from 'primevue/breadcrumb';
import Card from 'primevue/card';
import Toolbar from 'primevue/toolbar';
import InputText from 'primevue/inputtext';
import Dropdown from 'primevue/dropdown';
import Button from 'primevue/button';
import Message from 'primevue/message';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';

import { Form } from '@primevue/forms';

import { z } from 'zod';
import { zodResolver } from '@primevue/forms/resolvers/zod';

import serviceAreas from '@/modules/sap/services/PracticalAreaService';
import subAreasService from '@/modules/sap/services/SubAreaService';

type ApiResponse<T> = {
  success: boolean;
  status: number;
  message: string;
  data: T;
};

interface PracticalSubareaApi {
  id?: number;
  id_area?: number;
  id_subarea_sap: string;
  id_subarea_tm: string;
  subarea_name: string;
  estado: 'A' | 'I' | string;
  user_created?: string;
  date_created?: string;
  user_updated?: string | null;
  date_updated?: string;
}

interface PracticalAreaApi {
  id: number;
  business_unit_id: number;
  area_code: string;
  area_name: string;
  status: 'A' | 'I' | string;
  subareas: PracticalSubareaApi[];
  user_created?: string;
  date_created?: string;
  user_updated?: string | null;
  date_updated?: string;
}

/** Guardado de área (AHORA incluye subareas para persistir) */
interface PracticalAreaSavePayload {
  id?: number;
  business_unit_id?: number;
  area_code: string;
  area_name: string;
  status: string;
  subareas?: PracticalSubareaApi[];
}

interface SubareaRow {
  rowKey: string; // clave estable UI
  id?: number;
  id_area?: number;
  id_subarea_sap?: string;
  id_subarea_tm?: string;
  subarea_name?: string;
  estado?: string; // backend usa "estado"
}

type PrimeFormSubmitEvent = {
  valid: boolean;
  values?: Record<string, unknown>;
  states?: Record<string, { value: unknown }>;
};

const router = useRouter();
const route = useRoute();
const toast = useToast();

const isEdit = ref(false);
const saving = ref(false);
const formKey = ref(0);

const initialValues = ref<PracticalAreaSavePayload>({
  area_code: '',
  area_name: '',
  status: 'A',
  subareas: []
});

const statusOptions = [
  { label: 'Activo', value: 'A' },
  { label: 'Inactivo', value: 'I' }
];

const subareas = ref<SubareaRow[]>([]);
const subareasError = ref<string>('');

const schema = z.object({
  area_code: z.string().trim().min(1, 'El código es requerido.').max(50, 'Máximo 50 caracteres.'),
  area_name: z.string().trim().min(1, 'El nombre es requerido.').max(50, 'Máximo 50 caracteres.'),
  status: z.string().optional()
});
const resolver = zodResolver(schema);

function unwrap<T>(resp: unknown): T {
  const r = resp as any;
  if (r && typeof r === 'object' && 'data' in r && 'success' in r) return (r as ApiResponse<T>).data;
  return resp as T;
}

function newRowKey(existingId?: number): string {
  if (existingId && Number.isFinite(existingId)) return `id_${existingId}`;
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) return (crypto as any).randomUUID();
  return `${Date.now()}_${Math.random().toString(16).slice(2)}`;
}

function addSubareaRow(): void {
  subareasError.value = '';
  subareas.value = [
    ...subareas.value,
    { rowKey: newRowKey(), id_subarea_tm: '', id_subarea_sap: '', subarea_name: '', estado: 'A' }
  ];
}

async function removeSubareaRow(row: SubareaRow): Promise<void> {
  subareasError.value = '';
  subareas.value = subareas.value.filter(r => r.rowKey !== row.rowKey);
  try {
    await subAreasService.deleteFinal(row.id ?? 0);

    toast.add({ severity: 'success', summary: 'Eliminado', detail: 'Subarea eliminada', life: 3000 });
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Error', detail: err || 'No se pudo eliminar.', life: 3000 });
  }

}

function validateAndNormalizeSubareas(): PracticalSubareaApi[] | null {
  subareasError.value = '';

  // quita filas totalmente vacías
  const cleaned = subareas.value.filter(r => {
    const tm = (r.id_subarea_tm ?? '').trim();
    const sap = (r.id_subarea_sap ?? '').trim();
    const name = (r.subarea_name ?? '').trim();
    return tm || sap || name;
  });

  // si hay fila con contenido, nombre requerido
  for (const r of cleaned) {
    if (!(r.subarea_name ?? '').trim()) {
      subareasError.value = 'La Sub Área es requerida en cada fila.';
      return null;
    }
  }

  // normaliza trims y construye payload del backend
  const payload: PracticalSubareaApi[] = cleaned.map(r => ({
    id: r.id,
    id_area: r.id_area, // se setea al guardar (ver onFormSubmit)
    id_subarea_sap: (r.id_subarea_sap ?? '').trim(),
    id_subarea_tm: (r.id_subarea_tm ?? '').trim(),
    subarea_name: (r.subarea_name ?? '').trim(),
    estado: (r.estado ?? 'A').toString()
  }));

  // actualiza UI (limpia espacios)
  subareas.value = cleaned.map(r => ({
    ...r,
    id_subarea_tm: (r.id_subarea_tm ?? '').trim(),
    id_subarea_sap: (r.id_subarea_sap ?? '').trim(),
    subarea_name: (r.subarea_name ?? '').trim()
  }));

  return payload;
}

onMounted(async () => {
  const idParam = route.params.id;
  if (!idParam) return;

  isEdit.value = true;

  try {
    const resp = await serviceAreas.getById(Number(idParam));
    const areaData = unwrap<PracticalAreaApi>(resp);

    initialValues.value = {
      ...initialValues.value,
      id: areaData.id,
      business_unit_id: areaData.business_unit_id,
      area_code: (areaData.area_code ?? '').toString(),
      area_name: (areaData.area_name ?? '').toString(),
      status: (areaData.status ?? 'A').toString(),
      subareas: areaData.subareas ?? []
    };

    subareas.value = Array.isArray(areaData.subareas)
      ? areaData.subareas.map(s => ({
        rowKey: newRowKey(s.id),
        id: s.id,
        id_area: s.id_area,
        id_subarea_sap: (s.id_subarea_sap ?? '').toString(),
        id_subarea_tm: (s.id_subarea_tm ?? '').toString(),
        subarea_name: (s.subarea_name ?? '').toString(),
        estado: (s.estado ?? 'A').toString()
      }))
      : [];

    formKey.value += 1;
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Error', detail: 'No se pudo cargar el área.', life: 3000 });
    router.push({ name: 'configuracion-maestros-area' });
  }
});

function getSubmitValues(e: PrimeFormSubmitEvent): Record<string, unknown> {
  if (e.values) return e.values;
  if (!e.states) return {};
  return Object.fromEntries(Object.entries(e.states).map(([k, st]) => [k, st.value]));
}

async function onFormSubmit(e: PrimeFormSubmitEvent) {
  if (!e.valid) {
    toast.add({ severity: 'warn', summary: 'Validación', detail: 'Completa los campos requeridos.', life: 3000 });
    return;
  }

  const subareasPayload = validateAndNormalizeSubareas();
  if (!subareasPayload) {
    toast.add({ severity: 'warn', summary: 'Validación', detail: subareasError.value, life: 3000 });
    return;
  }

  const values = getSubmitValues(e);

  const basePayload: PracticalAreaSavePayload = {
    ...initialValues.value,
    ...values,
    area_code: String(values.area_code ?? '').trim(),
    area_name: String(values.area_name ?? '').trim(),
    status: String(values.status ?? initialValues.value.status ?? 'A')
  };

  try {
    saving.value = true;

    const idParam = route.params.id;

    if (isEdit.value && idParam) {
      const areaId = Number(idParam);

      // setea id_area en cada subarea antes de mandar
      const payload: PracticalAreaSavePayload = {
        ...basePayload,
        id: areaId,
        subareas: subareasPayload.map(s => ({ ...s, id_area: areaId }))
      };

      await serviceAreas.update(areaId, payload);

      toast.add({ severity: 'success', summary: 'Actualizado', detail: 'Área y subáreas guardadas.', life: 3000 });
      router.push({ name: 'configuracion-maestros-area' });
      return;
    }

    // NUEVO
    const createResp = await serviceAreas.create({
      ...basePayload,
      subareas: subareasPayload // en create no tenemos id_area todavía (backend debería asignar)
    });

    // fallback: si create NO guardó subareas, hacemos update después con el id retornado
    const created = unwrap<PracticalAreaApi>(createResp);
    const createdId = (created as any)?.id;

    const returnedSubareasCount = Array.isArray((created as any)?.subareas) ? (created as any).subareas.length : 0;
    const wantCount = subareasPayload.length;

    if (createdId && wantCount > 0 && returnedSubareasCount !== wantCount) {
      const payloadAfterCreate: PracticalAreaSavePayload = {
        ...basePayload,
        id: createdId,
        business_unit_id: created.business_unit_id ?? basePayload.business_unit_id,
        subareas: subareasPayload.map(s => ({ ...s, id_area: createdId }))
      };

      await serviceAreas.update(createdId, payloadAfterCreate);
    }

    toast.add({ severity: 'success', summary: 'Creado', detail: 'Área y subáreas guardadas.', life: 3000 });
    router.push({ name: 'configuracion-maestros-area' });
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Error', detail: err || 'No se pudo guardar.', life: 3000 });
  } finally {
    saving.value = false;
  }
}

function cancel() {
  router.back();
}
</script>
