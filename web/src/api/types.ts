export type RegisterRequest = {
  username: string;
  password: string;
  email: string;
};

export type RegisterResponse = {
  user_id: number;
  username: string;
  message: string;
};

export type LoginRequest = {
  username: string;
  password: string;
};

export type LoginResponse = {
  user_id: number;
  token: string;
  message: string;
};

export type ConvertRequest = {
  longurl: string;
};

export type ConvertResponse = {
  shorturl: string;
};

export type UserInfoResponse = {
  created_at: string;
  username: string;
  email: string;
  message: string;
};

export type UserUrlResponse = {
  urlmap: Record<string, string>;
};

export type UpdateUserRequest = {
  username?: string;
  email?: string;
  password?: string;
};

export type UpdateUserResponse = {
  success: boolean;
  message: string;
};

export type LogoutResponse = {
  user_id: number;
  username: string;
  success: boolean;
  message: string;
};

export type ShowUrlResponse = {
  longurl: string;
};

