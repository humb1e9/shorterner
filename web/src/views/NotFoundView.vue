<script setup lang="ts">
import UiCard from "@/ui/UiCard.vue";
import UiButton from "@/ui/UiButton.vue";
</script>

<template>
  <div class="wrap">
    <UiCard class="card">
      <h1 class="title">404</h1>
      <p class="sub">This page does not exist.</p>
      <div class="row">
        <UiButton @click="$router.push('/app')">Go dashboard</UiButton>
        <UiButton kind="ghost" @click="$router.push('/login')">Login</UiButton>
      </div>
    </UiCard>
  </div>
</template>

<style scoped>
.wrap { display: grid; place-items: center; padding: 26px 0 10px; }
.card { width: min(560px, 100%); }
.title { margin: 0; font-size: 30px; letter-spacing: -0.8px; }
.sub { margin: 8px 0 0; color: color-mix(in oklab, var(--text) 65%, transparent); }
.row { margin-top: 16px; display: flex; gap: 10px; flex-wrap: wrap; }
</style>

