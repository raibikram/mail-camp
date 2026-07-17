import axios from "axios";
import { TOKEN_KEY, clearStoredToken, getStoredToken } from "@/lib/authToken";

declare module "axios" {
  export interface AxiosRequestConfig {
    skipAuthRedirect?: boolean;
    skipStoredAuth?: boolean;
  }
}

export const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8085/api",
  headers: {
    "Content-Type": "application/json",
  },
});

api.interceptors.request.use((config) => {
  if (typeof FormData !== "undefined" && config.data instanceof FormData) {
    // Let the runtime set multipart boundary.
    if (typeof config.headers.set === "function") {
      config.headers.set("Content-Type", undefined as unknown as string);
    } else {
      delete (config.headers as Record<string, unknown>)["Content-Type"];
    }
  }

  if (typeof window !== "undefined" && !config.skipStoredAuth) {
    const headers = config.headers;
    const existing =
      headers.Authorization ??
      (typeof headers.get === "function"
        ? headers.get("Authorization")
        : undefined);
    if (!existing) {
      const token = getStoredToken();
      if (token) {
        headers.Authorization = `Bearer ${token}`;
      }
    }
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const skipRedirect = error?.config?.skipAuthRedirect;
    if (
      error?.response?.status === 401 &&
      typeof window !== "undefined" &&
      !skipRedirect
    ) {
      clearStoredToken();
      window.location.href = "/login";
    }
    return Promise.reject(error);
  },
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

// Re-export for callers that only need the key name.
export { TOKEN_KEY };
