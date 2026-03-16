<script setup lang="ts">
import { ref } from "vue";
import UiButton from "@/ui/UiButton.vue";
import { useToast } from "@/ui/useToast";

const props = defineProps<{ text: string; label?: string }>();
const toast = useToast();
const busy = ref(false);

async function copy() {
  busy.value = true;
  try {
    await navigator.clipboard.writeText(props.text);
    toast.success("Copied", props.text);
  } catch (e) {
    toast.error("Copy failed", String(e));
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <UiButton kind="ghost" :loading="busy" @click="copy">{{ label || "Copy" }}</UiButton>
</template>

