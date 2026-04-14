<script setup>
import { ProductService } from '@/service/ProductService'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { obtenerTodos } from '../services/Operaciones'

const router = useRouter()
const products = ref(null)
const processDefinitions = ref([])
const layout = ref('grid')

onMounted(async () => {
  ProductService.getProductsSmall().then((data) => (products.value = data))
  processDefinitions.value = await obtenerTodos()
})
const onRowClick = (event) => {
  const containerId = event.containerId
  console.log(containerId)

  router.push({
    name: 'Requests',
    state: { containerId: containerId },
  })
}
</script>

<template>
  <div class="flex flex-col">
    <div class="card">
      <DataView :value="processDefinitions" :layout="layout">
        <template #grid="slotProps">
          <div class="grid grid-cols-12 gap-2">
            <div
              v-for="(item, index) in slotProps.items"
              :key="index"
              class="col-span-12 sm:col-span-6 lg:col-span-3 p-2"
            >
              <div
                class="p-6 border border-surface-200 dark:border-surface-700 bg-surface-0 dark:bg-surface-900 rounded flex flex-col operacion-card"
                @click="onRowClick(item)"
              >
                <div class="flex justify-center rounded p-4">
                  <div class="relative mx-auto">
                    <i :class="item.icon" style="font-size: 2rem"></i>
                  </div>
                </div>
                <div class="pt-6">
                  <div class="flex flex-row justify-between items-start gap-2">
                    <div>
                      <span class="font-medium text-surface-500 dark:text-surface-400 text-sm">{{
                        item.title
                      }}</span>
                      <div class="text-lg font-medium mt-1">{{ item.description }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
      </DataView>
    </div>
  </div>
    <div class="flex flex-col">
    <div class="card">
      <DataView :value="processDefinitions" :layout="layout">
        <template #grid="slotProps">
          <div class="grid grid-cols-12 gap-2">
            <div
              v-for="(item, index) in slotProps.items"
              :key="index"
              class="col-span-12 sm:col-span-6 lg:col-span-3 p-2"
            >
              <div
                class="p-6 border border-surface-200 dark:border-surface-700 bg-surface-0 dark:bg-surface-900 rounded flex flex-col operacion-card"
                @click="onRowClick(item)"
              >
                <div class="flex justify-center rounded p-4">
                  <div class="relative mx-auto">
                    <i :class="item.icon" style="font-size: 2rem"></i>
                  </div>
                </div>
                <div class="pt-6">
                  <div class="flex flex-row justify-between items-start gap-2">
                    <div>
                      <span class="font-medium text-surface-500 dark:text-surface-400 text-sm">{{
                        item.titulo
                      }}</span>
                      <div class="text-lg font-medium mt-1">{{ item.descripcion }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
      </DataView>
    </div>
  </div>
</template>
<style scoped>
.operacion-card {
  transition: all 0.3s ease;
  border: 1px solid #ccc;
  padding: 1rem;
  border-radius: 8px;
  background-color: white;
  cursor: pointer;
}

/* Efecto al pasar el mouse */
.operacion-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  background-color: #f9f9f9;
}

/* Efecto al hacer clic (active) */
.operacion-card:active {
  transform: scale(0.98);
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
}

/* Opcional: si usas focus (ej. navegando con teclado) */
.operacion-card:focus {
  outline: 2px solid #2196f3;
  outline-offset: 2px;
}
</style>
