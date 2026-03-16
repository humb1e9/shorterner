<script setup lang="ts">
import { computed, ref, watchEffect } from "vue";
import { useRoute } from "vue-router";
import UiCard from "@/ui/UiCard.vue";
import UiButton from "@/ui/UiButton.vue";
import UiField from "@/ui/UiField.vue";
import CopyButton from "@/ui/CopyButton.vue";
import { api } from "@/api/endpoints";
import { toErrorMessage } from "@/api/http";
import { useToast } from "@/ui/useToast";

const route = useRoute();
const toast = useToast();

const shorturl = ref("");
const longurl = ref<string>("");
const busy = ref(false);

const shortOrigin = import.meta.env.VITE_SHORT_ORIGIN || "http://127.0.0.1:8888";
const shortLink = computed(() => (shorturl.value ? `${shortOrigin}/${shorturl.value}` : ""));

async function resolve() {
  if (!shorturl.value.trim()) return;
  busy.value = true;
  longurl.value = "";
  try {
    const resp = await api.showUrl(shorturl.value.trim());
    longurl.value = resp.longurl || "";
  } catch (e) {
    toast.error("Resolve failed", toErrorMessage(e));
  } finally {
    busy.value = false;
  }
}

function openShort() {
  if (!shortLink.value) return;
  window.open(shortLink.value, "_blank", "noopener,noreferrer");
}

function openLong() {
  if (!longurl.value) return;
  window.open(longurl.value, "_blank", "noopener,noreferrer");
}

watchEffect(() => {
  const p = route.params.shorturl;
  if (typeof p === "string" && p && p !== "demo") shorturl.value = p;
});
</script>

<template>
  <div class="wrap">
    <UiCard class="card">
      <h1 class="title">Resolve</h1>
      <p class="sub">Public API: GET <span class="mono">/showurl/:shorturl</span></p>

      <div class="form">
        <UiField v-model="shorturl" label="Short code" placeholder="e.g. 4fA9" />
        <div class="row">
          <UiButton :loading="busy" @click="resolve">Resolve</UiButton>
          <UiButton kind="ghost" @click="openShort" :disabled="!shorturl">Open short</UiButton>
        </div>
      </div>

      <div v-if="longurl" class="result">
        <div class="line">
          <div class="k">longurl</div>
          <a class="v link" :href="longurl" target="_blank" rel="noopener noreferrer">{{ longurl }}</a>
        </div>
        <div class="row">
          <CopyButton :text="longurl" label="Copy long" />
          <UiButton kind="ghost" @click="openLong">Open long</UiButton>
        </div>
      </div>
    </UiCard>
  </div>
</template>

<style scoped>
.wrap { display: grid; place-items: center; padding: 10px 0 22px; }
.card { width: min(760px, 100%); }
.title { margin: 0; font-size: 26px; letter-spacing: -0.6px; }
.sub { margin: 6px 0 0; color: color-mix(in oklab, var(--text) 65%, transparent); }
.mono { font-family: var(--mono); }
.form { margin-top: 16px; display: grid; gap: 12px; }
.row { display: flex; gap: 10px; flex-wrap: wrap; }
.result { margin-top: 16px; border-top: 1px solid color-mix(in oklab, var(--hairline) 65%, transparent); padding-top: 14px; display: grid; gap: 10px; }
.line { display: grid; gap: 6px; }
.k { color: color-mix(in oklab, var(--text) 55%, transparent); font-size: 12px; }
.v { color: color-mix(in oklab, var(--text) 92%, transparent); }
.link { color: color-mix(in oklab, var(--accent) 70%, white 10%); text-decoration: none; }
.link:hover { text-decoration: underline; }
</style>

