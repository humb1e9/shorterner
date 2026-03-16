<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { api } from "@/api/endpoints";
import { toErrorMessage } from "@/api/http";
import UiCard from "@/ui/UiCard.vue";
import UiField from "@/ui/UiField.vue";
import UiButton from "@/ui/UiButton.vue";
import { useToast } from "@/ui/useToast";

const router = useRouter();
const toast = useToast();

const username = ref("");
const email = ref("");
const password = ref("");
const busy = ref(false);

async function onSubmit() {
  busy.value = true;
  try {
    const resp = await api.register({
      username: username.value.trim(),
      email: email.value.trim(),
      password: password.value,
    });
    toast.success("Registered", resp.message || `User ${resp.username} created`);
    router.replace({ name: "login" });
  } catch (e) {
    toast.error("Register failed", toErrorMessage(e));
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="wrap">
    <UiCard class="card">
      <h1 class="title">Register</h1>
      <p class="sub">Create an account. Then login to convert URLs.</p>

      <form class="form" @submit.prevent="onSubmit">
        <UiField v-model="username" label="Username" autocomplete="username" placeholder="alice" />
        <UiField v-model="email" label="Email" autocomplete="email" placeholder="alice@example.com" />
        <UiField v-model="password" label="Password" type="password" autocomplete="new-password" placeholder="••••••••" />
        <div class="row">
          <UiButton :loading="busy" type="submit">Create</UiButton>
          <UiButton kind="ghost" type="button" @click="$router.push('/login')">Back to login</UiButton>
        </div>
      </form>
    </UiCard>
  </div>
</template>

<style scoped>
.wrap { display: grid; place-items: center; padding: 26px 0 10px; }
.card { width: min(560px, 100%); }
.title { margin: 0; font-size: 28px; letter-spacing: -0.6px; }
.sub { margin: 6px 0 0; color: color-mix(in oklab, var(--text) 65%, transparent); }
.form { margin-top: 16px; display: grid; gap: 12px; }
.row { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 4px; }
</style>

