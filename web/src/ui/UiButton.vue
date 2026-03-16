<script setup lang="ts">
withDefaults(
  defineProps<{
    kind?: "primary" | "ghost" | "danger";
    disabled?: boolean;
    loading?: boolean;
    type?: "button" | "submit";
  }>(),
  { kind: "primary", type: "button" }
);
</script>

<template>
  <button class="btn" :data-kind="kind" :disabled="disabled || loading" :type="type">
    <span v-if="loading" class="spinner" aria-hidden="true" />
    <slot />
  </button>
</template>

<style scoped>
.btn {
  height: 40px;
  padding: 0 14px;
  border-radius: 12px;
  border: 1px solid color-mix(in oklab, var(--hairline) 68%, transparent);
  background: linear-gradient(180deg, color-mix(in oklab, var(--panel) 86%, white 14%), var(--panel));
  color: color-mix(in oklab, var(--text) 92%, transparent);
  cursor: pointer;
  font-weight: 650;
  letter-spacing: 0.2px;
  display: inline-flex;
  align-items: center;
  gap: 10px;
}
.btn[data-kind="primary"] {
  background: linear-gradient(135deg, color-mix(in oklab, var(--accent) 72%, white 0%), color-mix(in oklab, var(--accent2) 68%, white 0%));
  color: #0b1020;
  border-color: color-mix(in oklab, var(--accent) 45%, transparent);
}
.btn[data-kind="ghost"] {
  background: transparent;
}
.btn[data-kind="danger"] {
  background: linear-gradient(135deg, #ef4444, #f97316);
  color: #0b1020;
  border-color: color-mix(in oklab, #ef4444 55%, transparent);
}
.btn:disabled { opacity: 0.65; cursor: not-allowed; transform: none; }
.btn:not(:disabled):hover { transform: translateY(-1px); }
.spinner {
  width: 14px;
  height: 14px;
  border-radius: 999px;
  border: 2px solid rgba(11,16,32,0.25);
  border-top-color: rgba(11,16,32,0.85);
  animation: spin 650ms linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>

