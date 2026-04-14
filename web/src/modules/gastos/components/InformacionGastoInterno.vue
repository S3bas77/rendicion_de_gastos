<template>
    <div class="grid grid-cols-12 gap-4">
        <!-- Título solicitud -->
        <label for="title" class="col-span-12 md:col-span-2 flex items-center">Concepto del gasto</label>
        <div class="col-span-12 md:col-span-10">
            <Textarea
                name="title"
                v-model="model.title"
                class="w-full"
                placeholder="Ingrese el concepto de la solicitud"
                maxlength="160"
                :disabled="props.readonly || (isEditMode && props.statusId != 1)"
            />
            <div class="text-right text-sm mt-1" :class="{
              'text-gray-500': (model.title?.length || 0) < 120,
              'text-yellow-500': (model.title?.length || 0) >= 120 && (model.title?.length || 0) < 140,
              'text-red-500': (model.title?.length || 0) >= 140
            }">
              {{ 160 - (model.title?.length || 0) }} caracteres restantes
            </div>
            <Message v-if="form?.title?.invalid" severity="error" size="small" variant="simple">
                {{ form?.title?.error?.message }}
            </Message>
        </div>

        <!-- Detalle Solicitud -->
 <label for="descripcion" class="col-span-12 md:col-span-2 flex items-center">Detalle del gasto </label>
          <Textarea
              v-model="model.description"
              placeholder="Ingrese el Detalle"
              maxlength="1000"
              fluid
              class="col-span-12 md:col-span-10"
              :disabled="props.readonly || (isEditMode && props.statusId != 1)"
          />
    </div>
</template>

<script setup lang="ts">
import { z } from 'zod';
import { reactive, ref, onMounted, onBeforeUnmount, watch, watchEffect, toRefs, inject } from 'vue';
//import { computed, watch } from 'vue';
import InputText from 'primevue/inputtext';
import Textarea from 'primevue/textarea';
import Message from 'primevue/message';

type Modelo = { client_id?: int; project_id?: number | string | null };
const model = defineModel<Modelo>('model', { local: true });
const props = defineProps<{
    form: any;
    isEditMode?: boolean;
    statusId?: number | null;
    readonly?: boolean;
}>();

const emit = defineEmits<{ (e: 'update:model', v: any): void }>();

const registerSchema = inject<(s: any | null) => void>('formSchema:informacion', () => {});

const localSchema = z.object({
    title: z.string().min(1, 'Debe ingresar un título'),
    description: z.string().min(1, 'Debe ingresar un detalle')
});

// === REGISTRO/UNREGISTER ===
onMounted(() => {
    registerSchema?.(localSchema);
});
onBeforeUnmount(() => {
    registerSchema?.(null);
});

/* Puentes que emiten al padre
const title = computed<string>({
    get: () => model?.title ?? '',
    set: (v) => emit('update:model', { ...model, title: v })
});
const description = computed<string>({
    get: () => model?.description ?? '',
    set: (v) => emit('update:model', { ...model, description: v })
});
*/

const isEditMode = props.isEditMode ?? false;
const statusId = props.statusId ?? model?.request_status_id ?? 1;
const form = props.form;

/* Sufijo con beneficiario (si se elige en General o aquí) */
watch(
    () => model?.beneficiario,
    (b) => {
        if (!b?.name) return;
        const base = (title.value || 'Solicitud de Gasto').split(' - ')[0];
        title.value = `${base} - ${b.name}`; // emite update:model
    },
    { immediate: true }
);
</script>
