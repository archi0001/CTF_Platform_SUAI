import type { IUser } from "@/models/response/IUser";
import { makeAutoObservable, action, runInAction } from "mobx";
import AuthService from "@/services/AuthService";
import type { RegisterRequest } from "@/models/request/IRegister";

export default class Store {
  user = {} as IUser;
  isAuth = false;
  isLoading = false;

  registrationForm: RegisterRequest = {
    nickname: "",
    university: "",
    email: "",
    password: "",
  };

  constructor() {
    makeAutoObservable(this, { login: action, register: action, logout: action, checkAuth: action, setAuth: action, setUser: action, setLoading: action, setRegistrationField: action, resetRegistrationForm: action });
  }
  setAuth(bool: boolean) { this.isAuth = bool }
  setUser(user: IUser) { this.user = user }
  setLoading(bool: boolean) { this.isLoading = bool }
  async login(nickname: string, password: string) {
    try {
      this.setLoading(true);
      const response = await AuthService.login(nickname, password);
      runInAction(() => {
        localStorage.setItem("token", response.data.access_token);
        this.setAuth(true);
        if (response.data.user) {
          this.setUser(response.data.user);
        }
        this.setLoading(false);
      });
      return true;
    } catch (e) {
      runInAction(() => {
        this.setLoading(false);
      });
      return false;
    }
  }
  setRegistrationField<K extends keyof RegisterRequest>(field: K, value: RegisterRequest[K]) { this.registrationForm[field] = value }
  resetRegistrationForm() {
    this.registrationForm = { nickname: "", university: "", email: "", password: "" };
  }
  async register(data: RegisterRequest) {
    try {
      this.setLoading(true);
      const response = await AuthService.register(data);
      runInAction(() => {
        localStorage.setItem("token", response.data.access_token);
        this.setAuth(true);
        if (response.data.user) {
          this.setUser(response.data.user);
        }
        this.setLoading(false);
      });
      return true;
    } catch (e) {
      runInAction(() => {
        this.setLoading(false);
      });
      throw e;
    }
  }
  async logout() {
    try { this.setLoading(true); await AuthService.logout() } catch {}
    runInAction(() => { localStorage.removeItem("token"); this.setAuth(false); this.setUser({} as IUser); this.setLoading(false) })
  }
  async checkAuth() {
    this.setLoading(true)
    const token = localStorage.getItem("token")
    if (!token) { runInAction(() => { this.setAuth(false); this.setUser({} as IUser); this.setLoading(false) }); return }
    try {
      const response = await AuthService.fetchProfile()
      runInAction(() => { this.setAuth(true); this.setUser(response.data); this.setLoading(false) })
    } catch {
      runInAction(() => { this.setAuth(false); this.setUser({} as IUser); localStorage.removeItem("token"); this.setLoading(false) })
    }
  }
}
