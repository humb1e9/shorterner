import { readonly, ref } from "vue";

export type Toast = {
  id: string;
  kind: "success" | "error" | "info";
  title: string;
  detail?: string;
  at: number;
};

const items = ref<Toast[]>([]);

function push(kind: Toast["kind"], title: string, detail?: string) {
  const id = `${Date.now()}-${Math.random().toString(16).slice(2)}`;
  items.value = [{ id, kind, title, detail, at: Date.now() }, ...items.value].slice(0, 4);
  window.setTimeout(() => dismiss(id), 4200);
}

function dismiss(id: string) {
  items.value = items.value.filter((t) => t.id !== id);
}

export function useToast() {
  return {
    toasts: readonly(items),
    success: (title: string, detail?: string) => push("success", title, detail),
    error: (title: string, detail?: string) => push("error", title, detail),
    info: (title: string, detail?: string) => push("info", title, detail),
    dismiss,
  };
}

