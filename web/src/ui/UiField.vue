<script setup lang="ts">
defineProps<{
  label: string;
  hint?: string;
  modelValue: string;
  type?: string;
  placeholder?: string;
  autocomplete?: string;
}>();

defineEmits<{
  (e: "update:modelValue", v: string): void;
}>();
</script>

<template>
  <label class="field">
    <div class="top">
      <div class="label">{{ label }}</div>
      <div v-if="hint" class="hint">{{ hint }}</div>
    </div>
    <input
      class="input"
      :type="type || 'text'"
      :value="modelValue"
      :placeholder="placeholder"
      :autocomplete="autocomplete"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
  </label>
</template>

<style scoped>
.field { display: grid; gap: 8px; }
.top { display: flex; justify-content: space-between; gap: 10px; align-items: baseline; }
.label { font-weight: 650; font-size: 13px; color: color-mix(in oklab, var(--text) 86%, transparent); }
.hint { font-size: 12px; color: color-mix(in oklab, var(--text) 55%, transparent); }
.input {
  height: 42px;
  border-radius: 12px;
  border: 1px solid color-mix(in oklab, var(--hairline) 68%, transparent);
  background: color-mix(in oklab, var(--panel) 90%, transparent);
  color: var(--text);
  padding: 0 12px;
  outline: none;
}
.input:focus { border-color: color-mix(in oklab, var(--accent) 55%, var(--hairline)); box-shadow: 0 0 0 4px rgba(56,189,248,0.10); }
</style>

