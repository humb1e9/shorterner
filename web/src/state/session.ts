import { computed, ref } from "vue";

const TOKEN_KEY = "shorterner.token";
const USER_ID_KEY = "shorterner.user_id";
const USERNAME_KEY = "shorterner.username";

const tokenRef = ref<string>(localStorage.getItem(TOKEN_KEY) || "");
const userIdRef = ref<number>(Number(localStorage.getItem(USER_ID_KEY) || "0"));
const usernameRef = ref<string>(localStorage.getItem(USERNAME_KEY) || "");

function setToken(token: string) {
  tokenRef.value = token;
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

function setUser(userId: number, username?: string) {
  userIdRef.value = userId;
  localStorage.setItem(USER_ID_KEY, String(userId));

  if (typeof username === "string") {
    usernameRef.value = username;
    localStorage.setItem(USERNAME_KEY, username);
  }
}

function clear() {
  setToken("");
  userIdRef.value = 0;
  usernameRef.value = "";
  localStorage.removeItem(USER_ID_KEY);
  localStorage.removeItem(USERNAME_KEY);
}

export const session = {
  token: computed(() => tokenRef.value),
  userId: computed(() => userIdRef.value),
  username: computed(() => usernameRef.value),
  setToken,
  setUser,
  clear,
};

