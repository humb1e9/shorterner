import { http } from "@/api/http";
import type {
  ConvertRequest,
  ConvertResponse,
  LoginRequest,
  LoginResponse,
  LogoutResponse,
  RegisterRequest,
  RegisterResponse,
  ShowUrlResponse,
  UpdateUserRequest,
  UpdateUserResponse,
  UserInfoResponse,
  UserUrlResponse,
} from "@/api/types";

export const api = {
  register: async (req: RegisterRequest) => (await http.post<RegisterResponse>("/register", req)).data,
  login: async (req: LoginRequest) => (await http.post<LoginResponse>("/login", req)).data,

  // auth required
  convert: async (req: ConvertRequest) => (await http.post<ConvertResponse>("/convert", req)).data,
  userInfo: async () => (await http.get<UserInfoResponse>("/user/info")).data,
  userUrl: async () => (await http.get<UserUrlResponse>("/user/url")).data,
  updateUser: async (req: UpdateUserRequest) => (await http.post<UpdateUserResponse>("/user/update", req)).data,
  logout: async () => (await http.get<LogoutResponse>("/logout")).data,

  // public
  showUrl: async (shorturl: string) => (await http.get<ShowUrlResponse>(`/showurl/${encodeURIComponent(shorturl)}`)).data,
};

