<template>
  <div class="p-5">
    <h2>Configuraciones</h2>
    <div class="grid">
      <div class="col-12 md:col-4" v-for="item in cards" :key="item.label">
        <div class="p-card text-center p-4 cursor-pointer" @click="() => $router.push(item.to)">
          <i :class="item.icon" style="font-size: 2rem" />
          <div class="mt-2 font-bold">{{ item.label }}</div>
          <div v-if="item.count !== null" class="mt-1 text-500">{{ item.count }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const cards = [
  { label: 'Definiciones', icon: 'pi pi-lock-open', to: '/jbpm/listDoc', count: 8 },

]
</script>

<style scoped>
.p-card {
  background: #fff;
  border: 1px solid #e0e0e0;
  transition: box-shadow 0.2s;
}
.p-card:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}
</style>
