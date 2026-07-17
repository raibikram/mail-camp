"use client";

import { useCallback } from "react";
import { useRouter } from "next/navigation";

const TOKEN_KEY = "ec_token";

export function useAuth() {
  const router = useRouter();

  const login = useCallback(
    (token: string) => {
      localStorage.setItem(TOKEN_KEY, token);
      router.push("/");
    },
    [router]
  );

  const logout = useCallback(() => {
    localStorage.removeItem(TOKEN_KEY);
    router.push("/login");
  }, [router]);

  const getToken = useCallback((): string | null => {
    if (typeof window === "undefined") return null;
    return localStorage.getItem(TOKEN_KEY);
  }, []);

  const isAuthenticated = useCallback((): boolean => {
    return Boolean(getToken());
  }, [getToken]);

  return { login, logout, getToken, isAuthenticated };
}
