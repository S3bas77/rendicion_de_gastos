<template>
  <div class="flex items-center justify-center h-screen">
    <div class="text-center">
      <p class="text-2xl font-black text-surface-700 mb-2">Hola, {{ username }}</p>
      <p class="text-md text-surface-400">Bienvenido al Portal de Operaciones - Moreno Baldivieso</p>
    </div>
  </div>

  <div class="flex flex-col md:flex-row gap-8 px-2 py-4">

    <div class="hidden md:w-8/10 xl:w-8/10 2xl:w-8/10">
      <div class="flex justify-between items-center mb-8">
        <!-- IZQUIERDA: Avatar de usuario + saludo -->
        <div class="flex items-center">
          <div>
            <p class="text-2xl font-black text-surface-700 mb-2">Hola, {{ username }}</p>
            <p class="text-md text-surface-400">Bienvenido al Portal de Operaciones - Moreno Baldivieso</p>
          </div>
        </div>

        <!-- DERECHA: Avatar de calendario + fecha -->
        <div class="hidden flex items-center gap-2">
          <span class="text-md font-bold text-surface-700">
            {{ formattedDate }}
          </span>
          <Avatar icon="pi pi-calendar" size="large" shape="circle" />
        </div>
      </div>

      <!-- ============================================= -->
      <!-- Sección Módulos Principales                   -->
      <!-- ============================================= -->
      <section class="rounded-2xl mb-4">
        <!--<p class="text-surface-600 text-xl font-bold mb-6">Funcionalidades principales del sistema</p>-->

        <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
          <!--
                  <CardModulo
                        title="Gestión de gastos"
                        description="Solicite anticipos y rinda gastos de forma ágil."
                        icon="pi-dollar"
                        route="Requests"
                    />

                    <CardModulo
                        title="Facturación"
                        description="Concilie y emita facturas de forma precisa."
                        icon="pi-file"
                        route="/"
                    />

                    <CardModulo
                        title="Cobranzas"
                        description="Maneje cobros y pagos con seguimiento avanzado."
                        icon="pi-credit-card"
                        route="/"
                    />

                    <CardModulo
                        title="Centro de administración"
                        description="Administre usuarios y parámetros del sistema."
                        icon="pi-cog"
                        route="dashboard-gestion-gastos"
                    /> -->
        </div>
      </section>
    </div>
    <div class="md:w-3/10 xl:w-2/10 2xl:w-2/10 hidden">
      <div class="flex justify-end items-center mb-4 gap-4 py-4">
        <!-- DERECHA: Avatar de calendario + fecha -->
        <span class="text-xl font-bold text-surface-700"> Configuración </span>
        <Avatar icon="pi pi-cog" shape="circle" class="mr-3" />
      </div>
      <div class="flex flex-col gap-4">
        <span class="text-xl font-bold text-surface-700"> Accesos directos </span>

        <CardAccesoDirecto title="Gestión de acceso" icon="pi pi-lock" route="/gestion-acceso"
          gradientClass="bg-gradient-to-r from-red-50 to-blue-100 bg-opacity-30 backdrop-blur-lg" />

        <CardAccesoDirecto title="Gestión de parámetros" icon="pi pi-cog" route="/gestion-parametros"
          gradientClass="bg-gradient-to-r from-green-50 to-teal-100 bg-opacity-30 backdrop-blur-lg" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue';
import Avatar from 'primevue/avatar';
import { useRouter } from 'vue-router';
import CardModulo from '@/views/CardModulo.vue';
import CardAccesoDirecto from '@/views/CardAccesos.vue';

const router = useRouter();

const user = JSON.parse(localStorage.getItem('app-user-info') || 'null');
const username = ref(user?.username || 'Usuario');

// Función para formatear la fecha en "16 mayo, 2025"
function formatDateES(date) {
  const dtf = new Intl.DateTimeFormat('es', {
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  });
  // formatToParts para extraer sólo día, mes y año
  const parts = dtf.formatToParts(date).reduce((acc, p) => {
    if (p.type === 'day') acc.day = p.value;
    if (p.type === 'month') acc.month = p.value;
    if (p.type === 'year') acc.year = p.value;
    return acc;
  }, {});
  // Construir "16 mayo, 2025"
  return `${parts.day} ${parts.month}, ${parts.year}`;
}
function goTo(ruta) {
  router.push({ name: ruta });
}

const formattedDate = computed(() => formatDateES(new Date()));
</script>
