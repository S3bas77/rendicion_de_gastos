<template>
  <div class="about">
    <h1>This is an about page</h1>
    <p v-if="secondsLeft > 0">Contador: {{ secondsLeft }} segundos</p>
    <p v-else>El contador ha terminado.</p>
  </div>
</template>

<script>
export default {
  data() {
    return {
      secondsLeft: 20, // Tiempo inicial del contador
      intervalId: null,
    };
  },
  mounted() {
    // Recuperar el valor del contador desde localStorage si existe
    const savedTime = localStorage.getItem("secondsLeft");
    if (savedTime) {
      this.secondsLeft = parseInt(savedTime);
    }

    // Iniciar el contador
    this.startCountdown();
  },
  beforeUnmount() {
    // Limpiar el intervalo cuando el componente sea destruido
    clearInterval(this.intervalId);
  },
  methods: {
    startCountdown() {
      // Cada segundo, disminuir el contador
      this.intervalId = setInterval(() => {
        if (this.secondsLeft > 0) {
          this.secondsLeft -= 1;
          // Guardar el tiempo restante en localStorage
          localStorage.setItem("secondsLeft", this.secondsLeft);
        } else {
          clearInterval(this.intervalId); // Detener el contador cuando llegue a 0
          localStorage.removeItem("secondsLeft"); // Limpiar el valor del contador en localStorage
        }
      }, 1000);
    },
  },
};
</script>

<style>
@media (min-width: 1024px) {
  .about {
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
  }
}
</style>
