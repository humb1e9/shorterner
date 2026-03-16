import axios from "axios";
import { session } from "@/state/session";

const baseURL = import.meta.env.VITE_API_BASE || "/api";

export const http = axios.create({
  baseURL,
  timeout: 15_000,
});

http.interceptors.request.use((config) => {
  const token = session.token.value;
  if (token) {
    config.headers = config.headers ?? {};
    config.headers["Authorization"] = `Bearer ${token}`;
  }
  return config;
});

http.interceptors.response.use(
  (resp) => resp,
  (err) => {
    if (axios.isAxiosError(err) && err.response?.status === 401) {
      // Token missing/expired/revoked; reset local session so router guard can bounce to login.
      session.clear();
    }
    return Promise.reject(err);
  }
);

export function toErrorMessage(err: unknown): string {
  if (!err) return "Unknown error";
  if (typeof err === "string") return err;
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as any;
    if (typeof data === "string" && data.trim()) return data;
    if (data && typeof data === "object" && typeof data.message === "string") return data.message;
    if (err.message) return err.message;
  }
  if (err instanceof Error && err.message) return err.message;
  return "Request failed";
}
