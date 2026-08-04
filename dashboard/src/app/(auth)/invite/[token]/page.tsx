"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { useAuth } from "@/components/auth/AuthProvider";
import type { AuthResponse } from "@/lib/auth";
import { roleLabel } from "@/lib/auth";

interface InviteInfo {
  email: string;
  role: string;
  org_name: string;
  invited_by: string;
  expires_at: string;
}

export default function AcceptInvitePage() {
  const params = useParams();
  const token = String(params.token ?? "");
  const router = useRouter();
  const { applyAuth } = useAuth();

  const [info, setInfo] = useState<InviteInfo | null>(null);
  const [loadError, setLoadError] = useState("");
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [needsAccount, setNeedsAccount] = useState(true);

  useEffect(() => {
    if (!token) return;
    fetch(`/api/v1/account/invites/${token}`)
      .then(async (res) => {
        const data = await res.json();
        if (!res.ok) throw new Error(data.message || "Invalid invitation");
        setInfo(data);
      })
      .catch((err) => setLoadError(err instanceof Error ? err.message : "Failed to load invite"));
  }, [token]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await fetch(`/api/v1/account/invites/${token}/accept`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(
          needsAccount ? { name, password } : {}
        ),
      });
      const data = await res.json();
      if (!res.ok) {
        // If user already exists, retry without password by flipping mode
        if (data.error === "weak_password" || (data.message || "").includes("password")) {
          setNeedsAccount(true);
        }
        throw new Error(data.message || "Could not accept invitation");
      }
      await applyAuth(data as AuthResponse);
      router.push("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Accept failed");
    } finally {
      setLoading(false);
    }
  }

  if (loadError) {
    return (
      <div className="w-full max-w-md card p-8 text-center space-y-4">
        <h1 className="text-lg font-semibold text-white">Invitation unavailable</h1>
        <p className="text-sm text-zinc-400">{loadError}</p>
        <Link href="/signup" className="btn-primary inline-block">
          Create a new organization
        </Link>
      </div>
    );
  }

  if (!info) {
    return (
      <div className="text-sm text-zinc-500">Loading invitation…</div>
    );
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
        <div className="space-y-2 text-center">
          <h1 className="text-xl font-semibold text-white">Join {info.org_name}</h1>
          <p className="text-sm text-zinc-500">
            {info.invited_by || "Someone"} invited{" "}
            <span className="text-zinc-300">{info.email}</span> as{" "}
            <span className="text-brand-400">{roleLabel(info.role)}</span>
          </p>
        </div>

        <div className="flex gap-2 text-xs">
          <button
            type="button"
            onClick={() => setNeedsAccount(true)}
            className={`flex-1 py-2 rounded-lg border transition-colors ${
              needsAccount
                ? "border-brand-500 text-brand-400 bg-brand-500/10"
                : "border-zinc-700 text-zinc-500"
            }`}
          >
            New account
          </button>
          <button
            type="button"
            onClick={() => setNeedsAccount(false)}
            className={`flex-1 py-2 rounded-lg border transition-colors ${
              !needsAccount
                ? "border-brand-500 text-brand-400 bg-brand-500/10"
                : "border-zinc-700 text-zinc-500"
            }`}
          >
            Existing account
          </button>
        </div>

        <form onSubmit={onSubmit} className="space-y-4">
          {needsAccount && (
            <>
              <div className="space-y-1.5">
                <label className="text-xs text-zinc-400">Your name</label>
                <input
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  className="w-full bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-2.5 text-sm text-zinc-100 focus:outline-none focus:border-brand-500"
                />
              </div>
              <div className="space-y-1.5">
                <label className="text-xs text-zinc-400">Create password</label>
                <input
                  type="password"
                  required
                  minLength={8}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-2.5 text-sm text-zinc-100 focus:outline-none focus:border-brand-500"
                />
              </div>
            </>
          )}

          {!needsAccount && (
            <p className="text-xs text-zinc-500">
              If you already have a TrustLayer account with{" "}
              <span className="text-zinc-300">{info.email}</span>, accept to join
              this organization. You can sign in afterward with your existing password.
            </p>
          )}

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
            {loading ? "Joining…" : "Accept invitation"}
          </button>
        </form>
      </div>
    </div>
  );
}
