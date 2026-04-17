import { type IUser } from "./IUser";

export type AuthResponse = {
  access_token: string;
  user?: IUser;
};
