import axios from "axios";
import $api from "@/http";

export type NewsItem = {
  id: number;
  data: {
    title: string;
    text: string;
    image?: string | "";
    created_at: string;
    status: "past" | "upcoming";
  };
};

export type Competition = {
  id: number;
  data: {
    name: string;
    description: string;
    start_at: string;
    end_at: string;
    member_count: number;
    image_path: string;
  };
};

export type EventCredentials = {
  ctf_login: string;
  ctf_password: string;
};

axios.defaults.baseURL = import.meta.env.VITE_API_URL;

export async function getTeam(teamId: number) {
  const response = await axios.get(`/team?team_id=${teamId}`);
  return response.data;
}

export async function getUser(userId: number) {
  const response = await axios.get(`/user?user_id=${userId}`);
  return response.data;
}

export async function newuser(userId: number) {
  const response = await axios.get(`/user/new`);
  return response.data;
}


export async function getNews(): Promise<NewsItem[]> {
  console.log("GET NEWS CALLED");

  const response = await axios.get("/news");

  // Map the flat backend NewsResponse to the nested NewsItem structure
  return response.data.data.map((news: any) => ({
    id: news.id,
    data: {
      title: news.title || "No title",
      text: news.content || "",
      image: news.key || "", // fallback image
      created_at: news.created_at,
      status: "past"
    }
  }));
}

export async function createNews(data: { title: string; content: string; key?: string }): Promise<void> {
  await $api.post('/admin/news', data);
}

export async function deleteNews(id: number): Promise<void> {
  await $api.delete(`/admin/news/${id}`);
}

export async function createCredential(data: {
  event_id: number;
  nickname: string;
  ctf_login: string;
  ctf_password: string;
}): Promise<void> {
  await $api.post('/admin/credentials', data);
}

export async function createEvent(data: {
  title: string;
  description?: string;
  date: string;
  location?: string;
  status?: string;
}): Promise<void> {
  await $api.post('/admin/events', data);
}

export async function updateEvent(id: number, data: any): Promise<void> {
  await $api.put(`/admin/events/${id}`, data);
}

export async function deleteEvent(id: number): Promise<void> {
  await $api.delete(`/admin/events/${id}`);
}

export async function getEventCredentials(eventId: number): Promise<EventCredentials | null> {
  try {
    const response = await $api.get(`/events/${eventId}/credentials`);
    return response.data;
  } catch {
    return null;
  }
}

export async function getCompetitions(): Promise<Competition[]> {
  const response = await axios.get("/events");
  // Map the flat backend EventResponse to the nested Competition structure
  return response.data.data.map((event: any) => ({
    id: event.id,
    data: {
      name: event.title || "No name",
      description: event.description || "",
      date: event.date,
      start_at: event.date,
      end_at: event.date, // Backend doesn't have end_at
      member_count: event.teams ? event.teams.length : 0,
      image_path: ""
    }
  }));
}
