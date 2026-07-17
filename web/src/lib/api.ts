import axios from "axios";

export const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8085/api",
  headers: {
    "Content-Type": "application/json",
  },
});

// Automatically attach JWT from localStorage on every request
api.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    const token = localStorage.getItem("ec_token");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
  }
  return config;
});

// Redirect to /login on 401
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error?.response?.status === 401 && typeof window !== "undefined") {
      localStorage.removeItem("ec_token");
      window.location.href = "/login";
    }
    return Promise.reject(error);
  }
);

export interface Contact {
  id: number;
  name: string;
  email: string;
  created_at: string;
}



export const campaignService = {
  triggerCampaign: async (): Promise<void> => {
    await api.post("/campaigns/send");
  },
};
