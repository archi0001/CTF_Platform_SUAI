export type IUser = {
  id: number;
  nickname: string;
  email: string;
  university: string;
  status: string;
  role: string;
  created_at: string;
  team_id?: number;
  team?: unknown;
};
