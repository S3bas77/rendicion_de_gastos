<template>
  <Breadcrumb
    :home="{
      icon: 'pi pi-home',
      route: '/',
    }"
    :model="[{ label: 'Gastos' }, { label: 'Panel de información' }]"
    style="padding-bottom: 1rem; background: transparent"
  />
   <div class="card">
        <div class="col-span-12 xl:col-span-6">

            <IndicadoresWidget />
        </div>

    </div>
</template>

<script setup>
import Card from 'primevue/card'
import IndicadoresWidget from '../components/IndicadoresWidget.vue';

const indicadores = [
  { label: 'Cumplimiento Plazo', valor: '65,00%', comentario: '3 de 5' },
  { label: 'Máx. días de atraso', valor: '15,00', comentario: '1 de 5' },
  { label: 'Porcentaje de Rechazos', valor: '10,50%', comentario: '1 de 5' }
]

const estados = [
  { nombre: 'Pendientes de Aprobación', monto: 600, kpi: '100%', color: 'verde' },
  { nombre: 'Pendientes de Desembolso', monto: 500, kpi: '70%', color: 'verde' },
  { nombre: 'Pendientes de Rendición', monto: 1500, kpi: '50%', color: 'rojo' },
  { nombre: 'Pendientes de Conciliación', monto: 2500, kpi: '90%', color: 'verde' },
  { nombre: 'Pendientes de Reembolso', monto: 500, kpi: '90%', color: 'verde' },
  { nombre: 'Pendientes de Rechazadas', monto: 900, kpi: '40%', color: 'rojo' }
]
</script>

<style scoped>
.kpi-chip {
  padding: 0.2rem 0.6rem;
  border-radius: 0.3rem;
  font-weight: bold;
  font-size: 0.85rem;
}
.verde {
  background-color: #d4edda;
  color: #155724;
}
.rojo {
  background-color: #f8d7da;
  color: #721c24;
}
.grafico {
  background-color: #2b2b2b;
  height: 150px;
  border-radius: 5px;
}
</style>
