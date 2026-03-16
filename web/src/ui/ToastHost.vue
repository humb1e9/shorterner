<script setup lang="ts">
import { useToast } from "@/ui/useToast";

const { toasts, dismiss } = useToast();
</script>

<template>
  <div class="toastHost" aria-live="polite" aria-relevant="additions removals">
    <div v-for="t in toasts" :key="t.id" class="toast" :data-kind="t.kind">
      <div class="toastTop">
        <div class="toastTitle">{{ t.title }}</div>
        <button class="toastX" type="button" @click="dismiss(t.id)" aria-label="Dismiss">×</button>
      </div>
      <div v-if="t.detail" class="toastDetail">{{ t.detail }}</div>
    </div>
  </div>
</template>

<style scoped>
.toastHost {
  position: fixed;
  z-index: 50;
  right: 16px;
  top: 16px;
  width: min(420px, calc(100vw - 32px));
  display: grid;
  gap: 10px;
}
.toast {
  border-radius: 14px;
  padding: 12px 12px 10px 12px;
  background: color-mix(in oklab, var(--panel) 92%, white 8%);
  border: 1px solid color-mix(in oklab, var(--hairline) 65%, transparent);
  box-shadow: 0 18px 50px rgba(0, 0, 0, 0.14);
  backdrop-filter: blur(10px);
  animation: in 220ms ease-out;
}
.toast[data-kind="success"] { border-color: color-mix(in oklab, #16a34a 42%, var(--hairline)); }
.toast[data-kind="error"] { border-color: color-mix(in oklab, #ef4444 42%, var(--hairline)); }
.toast[data-kind="info"] { border-color: color-mix(in oklab, #0ea5e9 42%, var(--hairline)); }

.toastTop {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.toastTitle {
  font-weight: 650;
  letter-spacing: 0.2px;
}
.toastDetail {
  margin-top: 4px;
  color: color-mix(in oklab, var(--text) 70%, transparent);
  font-size: 13px;
  line-height: 1.3;
}
.toastX {
  appearance: none;
  border: 0;
  background: transparent;
  color: color-mix(in oklab, var(--text) 70%, transparent);
  width: 30px;
  height: 30px;
  border-radius: 10px;
  cursor: pointer;
  font-size: 18px;
  line-height: 1;
}
.toastX:hover { background: color-mix(in oklab, var(--panel) 85%, black 15%); }

@keyframes in {
  from { transform: translateY(-6px); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}
</style>

