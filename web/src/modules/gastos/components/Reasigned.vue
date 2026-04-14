<template>
  <div class="grid grid-cols-12 pb-10 px-6 pt-6 gap-4">
    <div class="col-span-12">
      <label class="flex items-center max-h-[40px] pt-8 text-surface-500 font-semibold pb-4">
        Reasignación de la solicitud de gasto
      </label>
      <hr
        class="!p-2 !m-0 rounded-md border border-b-0 border-l-0 border-r-0 border-surface-200"
      />
    </div>

    <!-- Grupo -->
    <div class="col-span-12 md:col-span-12">
      <div class="grid grid-cols-12 gap-4">
        <label for="group" class="col-span-12 md:col-span-2 flex items-center">
          Grupo de trabajo:
        </label>
        <div class="col-span-12 md:col-span-4">
          <Dropdown
            v-model="selectedGroup"
            :options="listGroup"
            optionLabel="nombre"
            placeholder="Selecciona un grupo"
            class="w-full md:w-14rem"
            disabled
          />
        </div>
      </div>
    </div>

    <!-- Usuario -->
    <div class="col-span-12 md:col-span-12">
      <div class="grid grid-cols-12 gap-4">
        <label for="user" class="col-span-12 md:col-span-2 flex items-center">
          Asignado a:
        </label>
        <div class="col-span-12 md:col-span-4">
          <Dropdown
            v-model="selectedUser"
            :options="listUser"
            optionLabel="username"
            placeholder="Selecciona un usuario"
            @change="onUserSelected"
            class="w-full md:w-14rem"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, defineProps } from 'vue';
import GrupoServices from '@/modules/adm/services/GrupoServices';
import UsuarioServices from '@/modules/adm/services/UsuarioServices';
import SolicitudServices from '../services/SolicitudServices';
import { useToast } from 'primevue/usetoast';

const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');

const selectedGroup = ref<any | null>(null);
const selectedUser = ref<any | null>(null);
const listGroup = ref<any[]>([]);
const listUser = ref<any[]>([]);

const toast = useToast();

const props = defineProps<{
  group: number | null;
  userRequestId: number | null;
  solicitudId: number | null;
}>();

onMounted(async () => {
  await loadGroups();
  selectedGroup.value = listGroup.value.find((g: { id: number }) => g.id === props.group) ?? null;

  await loadUserByGroup();
  selectedUser.value = listUser.value.find((u: { id: number }) => u.id === props.userRequestId) ?? null;
});

const loadGroups = async () => {
  const response = await GrupoServices.getAll();
  listGroup.value = response;
};

const loadUserByGroup = async () => {
  if (!props.group) return;
  const response = await UsuarioServices.usersGroup(props.group, user.business_unit_id);
  listUser.value = response;
};

async function onUserSelected(e: any) {
  const selected = e.value;
  if (!props.solicitudId || !selected?.id) return;

  try {
    const response = await SolicitudServices.reasign(props.solicitudId, {
      usuario_id: selected.id,
      comentario: `Reasignado por el usuario ${user.username}`
    });

    toast.add({
      severity: 'success',
      summary: 'Solicitud',
      detail: typeof response === 'string' ? response : 'Solicitud reasignada correctamente',
      life: 4500
    });
  } catch (error: any) {
    toast.add({
      severity: 'error',
      summary: 'Solicitud',
      detail: error?.message || 'Error al reasignar la solicitud',
      life: 4500
    });
  }
}
</script>

<style>
iframe {
  width: 100%;
  height: 80vh;
}

.preview-wrapper {
  width: 100%;
  height: 100%;
}

/* Asegúrate de que no haya paddings extra en el diálogo */
.vue-files-preview {
  text-align: center;
  align-items: center;
  align-content: center;
}
</style>
