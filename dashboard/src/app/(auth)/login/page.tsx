"use client";

import Link from "next/link";
import { FormEvent, useState } from "react";
import { useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { useAuth } from "@/components/auth/AuthProvider";
import type { AuthResponse } from "@/lib/auth";

export default function LoginPage() {
  const router = useRouter();
  const { applyAuth } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await fetch("/api/v1/account/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });
      const text = await res.text();
      let data: AuthResponse & { message?: string; error?: string };
      try {
        data = JSON.parse(text);
      } catch {
        throw new Error(
          res.ok
            ? "Invalid response from server"
            : `Login failed (${res.status}). Is the TrustLayer API running with account routes?`
        );
      }
      if (!res.ok) {
        throw new Error(data.message || "Login failed");
      }
      await applyAuth(data as AuthResponse);
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="w-full max-w-md">
      <Link href="/" className="flex items-center gap-2 justify-center mb-8">
        <div className="w-8 h-8 rounded-lg bg-brand-500 flex items-center justify-center">
          <ShieldCheck className="w-4 h-4 text-white" />
        </div>
        <span className="font-semibold text-white">TrustLayer</span>
      </Link>

      <div className="card p-8 space-y-6">
        <div className="space-y-1 text-center">
          <h1 className="text-xl font-semibold text-white">Welcome back</h1>
          <p className="text-sm text-zinc-500">Sign in to your Trust Ops console</p>
        </div>

        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <label className="text-xs text-zinc-400">Email</label>
            <input
              type="email"
              required
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-2.5 text-sm text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-brand-500"
              placeholder="you@company.com"
            />
          </div>
          <div className="space-y-1.5">
            <label className="text-xs text-zinc-400">Password</label>
            <input
              type="password"
              required
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-2.5 text-sm text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-brand-500"
              placeholder="••••••••"
            />
          </div>

          {error && (
            <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
              {error}
            </p>
          )}

          <button
            type="submit"
            disabled={loading}
            className="btn-primary w-full py-2.5 disabled:opacity-50"
          >
            {loading ? "Signing in…" : "Sign in"}
          </button>
        </form>

        <p className="text-center text-sm text-zinc-500">
          No account?{" "}
          <Link href="/signup" className="text-brand-400 hover:text-brand-300">
            Create organization
          </Link>
        </p>

        <p className="text-center text-[11px] text-zinc-600">
          Google sign-in coming soon
        </p>
      </div>
    </div>
  );
}
