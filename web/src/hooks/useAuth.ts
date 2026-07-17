"use client";

import { useCallback } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";
import {
  clearStoredToken,
  getStoredToken,
  isLikelyJwt,
  normalizeAuthToken,
  setStoredToken,
} from "@/lib/authToken";

export function useAuth() {
  const router = useRouter();

  const login = useCallback(
    async (token: string) => {
      const normalized = normalizeAuthToken(token);
      if (!isLikelyJwt(normalized)) {
        throw new Error("INVALID_JWT_FORMAT");
      }

      clearStoredToken();

      await api.get("/contacts", {
        headers: { Authorization: `Bearer ${normalized}` },
        skipAuthRedirect: true,
        skipStoredAuth: true,
      });
      setStoredToken(normalized);
      router.push("/");
    },
    [router]
  );

  const logout = useCallback(() => {
    clearStoredToken();
    router.push("/login");
  }, [router]);

  const getToken = useCallback((): string | null => getStoredToken(), []);

  const isAuthenticated = useCallback((): boolean => Boolean(getToken()), [getToken]);

  return { login, logout, getToken, isAuthenticated };
}
