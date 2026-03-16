<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import { session } from "@/state/session";
import { api } from "@/api/endpoints";
import { toErrorMessage } from "@/api/http";
import ToastHost from "@/ui/ToastHost.vue";
import { useToast } from "@/ui/useToast";

const router = useRouter();
const route = useRoute();
const toast = useToast();

const isAuthed = computed(() => Boolean(session.token.value));
const busy = ref(false);
const backendTarget = import.meta.env.VITE_BACKEND_TARGET || "http://127.0.0.1:8888";

const active = computed(() => (route.name ? String(route.name) : ""));

async function onLogout() {
  busy.value = true;
  try {
    await api.logout();
  } catch (e) {
    // Even if server fails, we should clear local session.
    toast.info("Logged out locally", toErrorMessage(e));
  } finally {
    session.clear();
    busy.value = false;
    router.push({ name: "login" });
  }
}

onMounted(() => {
  if (isAuthed.value && (route.name === "login" || route.name === "register")) {
    router.replace({ name: "dashboard" });
  }
});
</script>

<template>
  <ToastHost />
  <div class="bg">
    <div class="orb o1" />
    <div class="orb o2" />
    <div class="orb o3" />
  </div>

  <header class="topbar">
    <div class="brand">
      <div class="logo" aria-hidden="true">s</div>
      <div class="wordmark">
        <div class="name">shorterner</div>
        <div class="tag">URLs, but calmer.</div>
      </div>
    </div>

    <nav class="nav">
      <RouterLink class="navLink" :data-active="active === 'dashboard'" to="/app">Dashboard</RouterLink>
      <RouterLink class="navLink" :data-active="active === 'resolve'" to="/resolve/demo">Resolve</RouterLink>
      <RouterLink v-if="isAuthed" class="navLink" :data-active="active === 'profile'" to="/profile">Profile</RouterLink>
      <RouterLink v-if="!isAuthed" class="navLink" :data-active="active === 'login'" to="/login">Login</RouterLink>
      <RouterLink v-if="!isAuthed" class="navLink" :data-active="active === 'register'" to="/register">Register</RouterLink>
      <button v-if="isAuthed" class="navBtn" type="button" :disabled="busy" @click="onLogout">Logout</button>
    </nav>
  </header>

  <main class="main">
    <RouterView />
  </main>

  <footer class="footer">
    <div class="footInner">
      <div class="footLeft">Backend: {{ backendTarget }}</div>
      <div class="footRight">Auth header: Authorization: Bearer &lt;token&gt;</div>
    </div>
  </footer>
</template>

<style scoped>
.bg {
  position: fixed;
  inset: 0;
  z-index: -1;
  background:
    radial-gradient(1200px 700px at 25% -10%, color-mix(in oklab, var(--accent) 40%, transparent), transparent 55%),
    radial-gradient(900px 600px at 75% 0%, color-mix(in oklab, var(--accent2) 40%, transparent), transparent 60%),
    radial-gradient(900px 600px at 65% 90%, color-mix(in oklab, var(--accent3) 36%, transparent), transparent 55%),
    linear-gradient(180deg, #0b1020, #070915 50%, #050713);
  overflow: hidden;
}
.orb {
  position: absolute;
  width: 44vmin;
  height: 44vmin;
  border-radius: 999px;
  filter: blur(30px);
  opacity: 0.35;
  transform: translate3d(0, 0, 0);
  animation: drift 10s ease-in-out infinite alternate;
  background: radial-gradient(circle at 30% 30%, rgba(255,255,255,0.55), rgba(255,255,255,0) 55%);
}
.o1 { left: -10vmin; top: 10vmin; background-color: color-mix(in oklab, var(--accent) 58%, transparent); }
.o2 { right: -14vmin; top: 22vmin; animation-duration: 12s; background-color: color-mix(in oklab, var(--accent2) 58%, transparent); }
.o3 { left: 36vmin; bottom: -18vmin; animation-duration: 14s; background-color: color-mix(in oklab, var(--accent3) 58%, transparent); }

@keyframes drift {
  from { transform: translate3d(-2vmin, -1vmin, 0) scale(1); }
  to { transform: translate3d(2vmin, 1vmin, 0) scale(1.05); }
}

.topbar {
  position: sticky;
  top: 0;
  z-index: 10;
  padding: 18px 18px 12px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px;
  background: linear-gradient(180deg, rgba(5,7,19,0.9), rgba(5,7,19,0.55) 70%, rgba(5,7,19,0));
  backdrop-filter: blur(10px);
}
.brand { display: flex; gap: 12px; align-items: center; }
.logo {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  display: grid;
  place-items: center;
  font-weight: 800;
  letter-spacing: -0.5px;
  background: linear-gradient(135deg, color-mix(in oklab, var(--accent) 70%, #fff 0%), color-mix(in oklab, var(--accent2) 70%, #fff 0%));
  color: #0b1020;
  box-shadow: 0 12px 30px rgba(0,0,0,0.25);
}
.wordmark .name { font-weight: 760; letter-spacing: -0.2px; font-size: 15px; }
.wordmark .tag { font-size: 12px; color: color-mix(in oklab, var(--text) 66%, transparent); margin-top: 1px; }

.nav { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; justify-content: flex-end; }
.navLink, .navBtn {
  height: 34px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid color-mix(in oklab, var(--hairline) 65%, transparent);
  background: color-mix(in oklab, var(--panel) 84%, transparent);
  color: color-mix(in oklab, var(--text) 92%, transparent);
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  cursor: pointer;
}
.navLink[data-active="true"] {
  border-color: color-mix(in oklab, var(--accent) 50%, var(--hairline));
  background: color-mix(in oklab, var(--panel) 78%, var(--accent) 22%);
}
.navBtn:disabled { opacity: 0.6; cursor: not-allowed; }
.navLink:hover, .navBtn:hover { transform: translateY(-1px); }

.main {
  padding: 14px 18px 28px;
  max-width: 1080px;
  margin: 0 auto;
}
.footer {
  padding: 18px;
  color: color-mix(in oklab, var(--text) 60%, transparent);
  font-size: 12px;
}
.footInner { display: flex; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
</style>
