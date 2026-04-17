import $api from "../http";
import type { AxiosResponse } from "axios";
import type { AuthResponse } from "../models/response/AuthResponse";
import type { RegisterRequest } from "../models/request/IRegister";

export default class AuthService {
  static async login(nickname: string, password: string): Promise<AxiosResponse<AuthResponse>> {
    return $api.post<AuthResponse>("/user/login", { nickname, password });
  }
  static async register(data: RegisterRequest): Promise<AxiosResponse<AuthResponse>> {
    return $api.post<AuthResponse>("/user/new", data);
  }
  static async logout(): Promise<void> {
    return $api.post("/logout");
  }
  static async fetchProfile() {
    return $api.get("/profile");
  }
}
