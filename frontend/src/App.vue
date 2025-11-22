<template>
  <div class="container">
    <RouterView />
    <footer style="margin:0; padding: 40px 0; color:#333; font-size:13px; text-align:center; display:flex; align-items:center; justify-content:center; gap:8px; background: transparent;">
      <span>Made with</span>
      <span style="color: var(--primary); font-size:16px; animation: heartbeat 1.5s ease-in-out infinite;">💖</span>
      <span>© {{ new Date().getFullYear() }} Andreia</span>
    </footer>
  </div>
</template>

<script setup>
import { RouterLink, RouterView } from 'vue-router'
</script>

<style scoped>
@keyframes heartbeat {
  0%, 100% { transform: scale(1); }
  25% { transform: scale(1.2); }
  50% { transform: scale(1); }
}

.nav {
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
}
</style>

