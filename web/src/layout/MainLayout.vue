<template>
  <header>
    <!-- Tu logo, tu nav, etc. -->
    <img alt="Vue logo" class="logo" src="@/assets/logo.svg" width="125" height="125" />

    <nav>
      <RouterLink to="/">Home</RouterLink>
      <RouterLink to="/about">About</RouterLink>
      <!-- ... -->
    </nav>
  </header>

  <!-- Aquí se inyecta la vista concreta (Home, About, etc.) -->
  <main>
    <router-view />
  </main>
</template>

<script setup>
import { RouterLink, RouterView } from 'vue-router'
</script>

<style scoped>
/* Tus estilos para el layout principal */
</style>
