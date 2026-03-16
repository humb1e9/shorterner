<script setup lang="ts">
import { onMounted, ref } from "vue";
import UiCard from "@/ui/UiCard.vue";
import UiField from "@/ui/UiField.vue";
import UiButton from "@/ui/UiButton.vue";
import { api } from "@/api/endpoints";
import { toErrorMessage } from "@/api/http";
import { useToast } from "@/ui/useToast";
import { session } from "@/state/session";

const toast = useToast();

const username = ref("");
const email = ref("");
const password = ref("");

const busy = ref(false);
const infoBusy = ref(false);

async function load() {
  infoBusy.value = true;
  try {
    const resp = await api.userInfo();
    username.value = resp.username || "";
    email.value = resp.email || "";
  } catch (e) {
    toast.error("Failed to load profile", toErrorMessage(e));
  } finally {
    infoBusy.value = false;
  }
}

async function onSave() {
  busy.value = true;
  try {
    const req: { username?: string; email?: string; password?: string } = {};
    if (username.value.trim()) req.username = username.value.trim();
    if (email.value.trim()) req.email = email.value.trim();
    if (password.value) req.password = password.value;

    const resp = await api.updateUser(req);
    if (resp.success) {
      session.setUser(session.userId.value, username.value.trim() || session.username.value);
      toast.success("Updated", resp.message || "Profile updated");
      password.value = "";
      await load();
    } else {
      toast.error("Update failed", resp.message || "Unknown error");
    }
  } catch (e) {
    toast.error("Update failed", toErrorMessage(e));
  } finally {
    busy.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="wrap">
    <UiCard class="card">
      <div class="head">
        <div>
          <h1 class="title">Profile</h1>
          <p class="sub">Update username, email, or password.</p>
        </div>
        <UiButton kind="ghost" :loading="infoBusy" @click="load">Reload</UiButton>
      </div>

      <div class="form">
        <UiField v-model="username" label="Username" autocomplete="username" />
        <UiField v-model="email" label="Email" autocomplete="email" />
        <UiField v-model="password" label="Password" type="password" autocomplete="new-password" hint="Leave empty to keep unchanged" />
        <div class="row">
          <UiButton :loading="busy" @click="onSave">Save</UiButton>
          <UiButton kind="ghost" @click="$router.push('/app')">Back</UiButton>
        </div>
      </div>
    </UiCard>
  </div>
</template>

<style scoped>
.wrap { display: grid; place-items: center; padding: 10px 0 22px; }
.card { width: min(720px, 100%); }
.head { display: flex; justify-content: space-between; gap: 10px; align-items: flex-start; flex-wrap: wrap; }
.title { margin: 0; font-size: 26px; letter-spacing: -0.6px; }
.sub { margin: 6px 0 0; color: color-mix(in oklab, var(--text) 65%, transparent); }
.form { margin-top: 16px; display: grid; gap: 12px; }
.row { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 6px; }
</style>

