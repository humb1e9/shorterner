import { createRouter, createWebHashHistory, type RouteRecordRaw } from "vue-router";
import { session } from "@/state/session";

const routes: RouteRecordRaw[] = [
  { path: "/", redirect: "/app" },
  {
    path: "/login",
    name: "login",
    component: () => import("@/views/LoginView.vue"),
    meta: { public: true },
  },
  {
    path: "/register",
    name: "register",
    component: () => import("@/views/RegisterView.vue"),
    meta: { public: true },
  },
  {
    path: "/resolve/:shorturl",
    name: "resolve",
    component: () => import("@/views/ResolveView.vue"),
    meta: { public: true },
  },
  {
    path: "/app",
    name: "dashboard",
    component: () => import("@/views/DashboardView.vue"),
  },
  {
    path: "/profile",
    name: "profile",
    component: () => import("@/views/ProfileView.vue"),
  },
  {
    path: "/:pathMatch(.*)*",
    name: "not-found",
    component: () => import("@/views/NotFoundView.vue"),
    meta: { public: true },
  },
];

export const router = createRouter({
  history: createWebHashHistory(),
  routes,
});

router.beforeEach((to) => {
  const isPublic = Boolean(to.meta.public);
  if (isPublic) return true;
  if (session.token.value) return true;
  return { name: "login", query: { next: to.fullPath } };
});

