<template>
  <section class="card">
    <slot />
  </section>
</template>

<style scoped>
.card {
  background: color-mix(in oklab, var(--panel) 92%, transparent);
  border: 1px solid color-mix(in oklab, var(--hairline) 70%, transparent);
  border-radius: 18px;
  padding: 18px;
  box-shadow: 0 18px 60px rgba(0,0,0,0.18);
}
</style>

