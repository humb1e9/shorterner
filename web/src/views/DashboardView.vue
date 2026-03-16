<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import UiCard from "@/ui/UiCard.vue";
import UiField from "@/ui/UiField.vue";
import UiButton from "@/ui/UiButton.vue";
import CopyButton from "@/ui/CopyButton.vue";
import { api } from "@/api/endpoints";
import { toErrorMessage } from "@/api/http";
import { session } from "@/state/session";
import { useToast } from "@/ui/useToast";

const toast = useToast();

const longurl = ref("");
const convertBusy = ref(false);
const refreshBusy = ref(false);

const userInfoBusy = ref(false);
const userInfo = ref<{ username: string; email: string; created_at: string } | null>(null);

const urlmap = ref<Record<string, string>>({});
const urls = computed(() => Object.entries(urlmap.value).map(([shorturl, longurl]) => ({ shorturl, longurl })));

const apiBase = import.meta.env.VITE_API_BASE || "/api";
const shortOrigin = import.meta.env.VITE_SHORT_ORIGIN || "http://127.0.0.1:8888";

const lastShort = ref<string>("");
const shortLink = computed(() => (lastShort.value ? `${shortOrigin}/${lastShort.value}` : ""));
const showLink = computed(() => (lastShort.value ? `${apiBase}/showurl/${encodeURIComponent(lastShort.value)}` : ""));

async function refreshUserInfo() {
  userInfoBusy.value = true;
  try {
    const resp = await api.userInfo();
    userInfo.value = { username: resp.username, email: resp.email, created_at: resp.created_at };
  } catch (e) {
    toast.error("Failed to load user info", toErrorMessage(e));
  } finally {
    userInfoBusy.value = false;
  }
}

async function refreshUrls() {
  refreshBusy.value = true;
  try {
    const resp = await api.userUrl();
    urlmap.value = resp.urlmap || {};
  } catch (e) {
    toast.error("Failed to load URLs", toErrorMessage(e));
  } finally {
    refreshBusy.value = false;
  }
}

async function onConvert() {
  convertBusy.value = true;
  try {
    const resp = await api.convert({ longurl: longurl.value.trim() });
    lastShort.value = resp.shorturl;
    toast.success("Converted", resp.shorturl);
    await refreshUrls();
  } catch (e) {
    toast.error("Convert failed", toErrorMessage(e));
  } finally {
    convertBusy.value = false;
  }
}

function openShort() {
  if (!shortLink.value) return;
  window.open(shortLink.value, "_blank", "noopener,noreferrer");
}

function openShow() {
  if (!showLink.value) return;
  window.open(showLink.value, "_blank", "noopener,noreferrer");
}

onMounted(async () => {
  await Promise.all([refreshUserInfo(), refreshUrls()]);
});
</script>

<template>
  <div class="grid">
    <UiCard>
      <div class="head">
        <div>
          <h1 class="title">Dashboard</h1>
          <p class="sub">
            Signed in as <span class="mono">{{ session.username.value || "user#" + session.userId.value }}</span>
          </p>
        </div>
        <div class="actions">
          <UiButton kind="ghost" :loading="userInfoBusy" @click="refreshUserInfo">Refresh user</UiButton>
          <UiButton kind="ghost" :loading="refreshBusy" @click="refreshUrls">Refresh URLs</UiButton>
        </div>
      </div>

      <div v-if="userInfo" class="info">
        <div class="pill"><span class="k">email</span><span class="v">{{ userInfo.email || "-" }}</span></div>
        <div class="pill"><span class="k">created</span><span class="v">{{ userInfo.created_at || "-" }}</span></div>
      </div>
    </UiCard>

    <UiCard>
      <h2 class="h2">Convert</h2>
      <p class="sub">POST <span class="mono">/convert</span> requires JWT.</p>

      <div class="convert">
        <UiField v-model="longurl" label="Long URL" hint="Must be a valid URL" placeholder="https://example.com/very/long/path?x=1" />
        <UiButton :loading="convertBusy" @click="onConvert">Convert</UiButton>
      </div>

      <div v-if="lastShort" class="result">
        <div class="row">
          <div class="label">Short code</div>
          <div class="mono">{{ lastShort }}</div>
          <CopyButton :text="lastShort" label="Copy code" />
        </div>
        <div class="row">
          <div class="label">Short link</div>
          <a class="mono link" :href="shortLink" target="_blank" rel="noopener noreferrer">{{ shortLink }}</a>
          <CopyButton :text="shortLink" label="Copy link" />
          <UiButton kind="ghost" @click="openShort">Open</UiButton>
        </div>
        <div class="row">
          <div class="label">Show URL API</div>
          <a class="mono link" :href="showLink" target="_blank" rel="noopener noreferrer">{{ showLink }}</a>
          <UiButton kind="ghost" @click="openShow">Open</UiButton>
        </div>
      </div>
    </UiCard>

    <UiCard>
      <div class="head2">
        <h2 class="h2">My URLs</h2>
        <div class="count">{{ urls.length }} items</div>
      </div>
      <div class="table">
        <div class="tr th">
          <div>short</div>
          <div>long</div>
          <div class="right">actions</div>
        </div>
        <div v-for="u in urls" :key="u.shorturl" class="tr">
          <div class="mono">{{ u.shorturl }}</div>
          <div class="longCell">
            <a class="link" :href="u.longurl" target="_blank" rel="noopener noreferrer">{{ u.longurl }}</a>
          </div>
          <div class="right">
            <CopyButton :text="`${shortOrigin}/${u.shorturl}`" label="Copy short" />
          </div>
        </div>
        <div v-if="urls.length === 0" class="empty">No URLs yet. Convert one above.</div>
      </div>
    </UiCard>
  </div>
</template>

<style scoped>
.grid { display: grid; gap: 14px; }
.head { display: flex; justify-content: space-between; align-items: flex-start; gap: 10px; flex-wrap: wrap; }
.title { margin: 0; font-size: 26px; letter-spacing: -0.6px; }
.sub { margin: 6px 0 0; color: color-mix(in oklab, var(--text) 64%, transparent); }
.mono { font-family: var(--mono); }
.actions { display: flex; gap: 10px; flex-wrap: wrap; }
.info { margin-top: 12px; display: flex; gap: 10px; flex-wrap: wrap; }
.pill {
  border: 1px solid color-mix(in oklab, var(--hairline) 70%, transparent);
  background: color-mix(in oklab, var(--panel) 88%, transparent);
  padding: 8px 10px;
  border-radius: 999px;
  display: inline-flex;
  gap: 10px;
  font-size: 12px;
}
.pill .k { color: color-mix(in oklab, var(--text) 55%, transparent); }
.pill .v { color: color-mix(in oklab, var(--text) 90%, transparent); }

.h2 { margin: 0; font-size: 16px; letter-spacing: -0.2px; }
.convert { margin-top: 12px; display: grid; gap: 10px; grid-template-columns: 1fr auto; align-items: end; }
@media (max-width: 680px) { .convert { grid-template-columns: 1fr; } }

.result { margin-top: 14px; display: grid; gap: 10px; }
.row {
  display: grid;
  grid-template-columns: 120px 1fr auto;
  gap: 10px;
  align-items: center;
}
@media (max-width: 820px) { .row { grid-template-columns: 1fr; } }
.label { color: color-mix(in oklab, var(--text) 60%, transparent); font-size: 12px; }
.link { color: color-mix(in oklab, var(--accent) 70%, white 10%); text-decoration: none; }
.link:hover { text-decoration: underline; }

.head2 { display: flex; justify-content: space-between; gap: 10px; align-items: baseline; }
.count { color: color-mix(in oklab, var(--text) 55%, transparent); font-size: 12px; }
.table { margin-top: 12px; border: 1px solid color-mix(in oklab, var(--hairline) 70%, transparent); border-radius: 14px; overflow: hidden; }
.tr { display: grid; grid-template-columns: 160px 1fr 160px; gap: 10px; padding: 10px 12px; align-items: center; }
@media (max-width: 860px) { .tr { grid-template-columns: 1fr; } .right { justify-content: flex-start; } }
.th { background: color-mix(in oklab, var(--panel) 90%, black 10%); color: color-mix(in oklab, var(--text) 70%, transparent); font-size: 12px; text-transform: uppercase; letter-spacing: 0.8px; }
.tr:not(.th) { border-top: 1px solid color-mix(in oklab, var(--hairline) 60%, transparent); }
.right { display: flex; justify-content: flex-end; }
.empty { padding: 12px; color: color-mix(in oklab, var(--text) 60%, transparent); }
.longCell { overflow: hidden; text-overflow: ellipsis; }
</style>

