<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api } from "@/api/endpoints";
import { toErrorMessage } from "@/api/http";
import { session } from "@/state/session";
import UiCard from "@/ui/UiCard.vue";
import UiField from "@/ui/UiField.vue";
import UiButton from "@/ui/UiButton.vue";
import { useToast } from "@/ui/useToast";

const router = useRouter();
const route = useRoute();
const toast = useToast();

const username = ref("");
const password = ref("");
const busy = ref(false);

async function onSubmit() {
  busy.value = true;
  try {
    const resp = await api.login({ username: username.value.trim(), password: password.value });
    session.setToken(resp.token);
    session.setUser(resp.user_id, username.value.trim());
    toast.success("Logged in", resp.message || "");
    const next = typeof route.query.next === "string" ? route.query.next : "/app";
    router.replace(next);
  } catch (e) {
    toast.error("Login failed", toErrorMessage(e));
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="wrap">
    <UiCard class="card">
      <h1 class="title">Login</h1>
      <p class="sub">Use your account to create short links.</p>

      <form class="form" @submit.prevent="onSubmit">
        <UiField v-model="username" label="Username" autocomplete="username" placeholder="alice" />
        <UiField v-model="password" label="Password" type="password" autocomplete="current-password" placeholder="••••••••" />
        <div class="row">
          <UiButton :loading="busy" type="submit">Sign in</UiButton>
          <UiButton kind="ghost" type="button" @click="$router.push('/register')">Create account</UiButton>
        </div>
      </form>
    </UiCard>
  </div>
</template>

<style scoped>
.wrap { display: grid; place-items: center; padding: 26px 0 10px; }
.card { width: min(520px, 100%); }
.title { margin: 0; font-size: 28px; letter-spacing: -0.6px; }
.sub { margin: 6px 0 0; color: color-mix(in oklab, var(--text) 65%, transparent); }
.form { margin-top: 16px; display: grid; gap: 12px; }
.row { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 4px; }
</style>

