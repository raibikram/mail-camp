"use client";

import { useState } from "react";
import { Mail, Lock, Eye, EyeOff } from "lucide-react";
import { useAuth } from "@/hooks/useAuth";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export default function LoginPage() {
  const { login } = useAuth();
  const [token, setToken] = useState("");
  const [showToken, setShowToken] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = token.trim();
    if (!trimmed) {
      setError("Please enter your API token.");
      return;
    }
    setError("");
    setLoading(true);
    try {
      await login(trimmed);
    } catch (err) {
      if (err instanceof Error && err.message === "INVALID_JWT_FORMAT") {
        setError(
          "Paste the full JWT only (one line). Do not include \"Bearer\" or line breaks. Run: cd backend && go run ./cmd/generate-token"
        );
        setLoading(false);
        return;
      }
      const status =
        typeof err === "object" && err !== null && "response" in err
          ? (err as { response?: { status?: number } }).response?.status
          : undefined;
      setError(
        status === 401
          ? "Token rejected by the API. Generate a fresh one from the backend folder (same JWT_SECRET as the running API)."
          : "Could not reach the server. Is the backend running on port 8085?"
      );
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-background dark flex items-center justify-center p-4">
      {/* Ambient glow */}
      <div className="pointer-events-none fixed inset-0 overflow-hidden">
        <div className="absolute -top-32 left-1/2 -translate-x-1/2 w-[600px] h-[600px] rounded-full bg-primary/10 blur-3xl" />
      </div>

      <div className="w-full max-w-sm relative">
        {/* Logo */}
        <div className="flex flex-col items-center mb-8 gap-3">
          <div className="bg-primary/20 p-3 rounded-2xl border border-primary/30">
            <Mail className="w-8 h-8 text-primary" />
          </div>
          <div className="text-center">
            <h1 className="text-2xl font-bold tracking-tight">Email Camp</h1>
            <p className="text-sm text-muted-foreground mt-1">Admin Dashboard</p>
          </div>
        </div>

        <Card className="border-border/50 shadow-2xl bg-card/80 backdrop-blur-sm">
          <CardHeader className="pb-4">
            <CardTitle className="text-lg">Sign In</CardTitle>
            <CardDescription>
              Enter your JWT token to access the dashboard.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div className="space-y-1.5">
                <label
                  htmlFor="token"
                  className="text-sm font-medium flex items-center gap-1.5"
                >
                  <Lock className="w-3.5 h-3.5 text-muted-foreground" />
                  API Token
                </label>
                <div className="relative">
                  <input
                    id="token"
                    type={showToken ? "text" : "password"}
                    value={token}
                    onChange={(e) => setToken(e.target.value)}
                    onPaste={(e) => {
                      const pasted = e.clipboardData.getData("text");
                      if (/\s/.test(pasted.trim()) && pasted.includes("eyJ")) {
                        e.preventDefault();
                        setToken(pasted.replace(/\s+/g, ""));
                      }
                    }}
                    placeholder="eyJhbGciOiJIUzI1NiIs..."
                    className="w-full rounded-lg border border-input bg-background px-3 py-2 pr-10 text-sm shadow-sm placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring transition-shadow"
                  />
                  <button
                    type="button"
                    onClick={() => setShowToken((v) => !v)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground transition-colors"
                    aria-label="Toggle token visibility"
                  >
                    {showToken ? (
                      <EyeOff className="w-4 h-4" />
                    ) : (
                      <Eye className="w-4 h-4" />
                    )}
                  </button>
                </div>
                {error && (
                  <p className="text-xs text-destructive font-medium">{error}</p>
                )}
              </div>

              <Button
                type="submit"
                className="w-full"
                size="lg"
                disabled={loading}
              >
                {loading ? "Verifying\u2026" : "Access Dashboard"}
              </Button>
            </form>

            <p className="text-xs text-muted-foreground text-center mt-4">
              Generate a token using your{" "}
              <code className="font-mono bg-muted px-1 rounded">JWT_SECRET</code>{" "}
              env variable.
            </p>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
