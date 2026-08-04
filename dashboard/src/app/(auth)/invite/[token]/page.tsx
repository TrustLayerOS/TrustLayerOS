"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { Shield } from "lucide-react";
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
      .catch((err) =>
        setLoadError(err instanceof Error ? err.message : "Failed to load invite")
      );
  }, [token]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await fetch(`/api/v1/account/invites/${token}/accept`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(needsAccount ? { name, password } : {}),
      });
      const data = await res.json();
      if (!res.ok) {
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
      <div className="card w-full max-w-md space-y-4 p-8 text-center">
        <h1 className="text-lg font-semibold text-foreground">Invitation unavailable</h1>
        <p className="text-sm text-muted">{loadError}</p>
        <Link href="/signup" className="btn-primary inline-flex">
          Create a new organization
        </Link>
      </div>
    );
  }

  if (!info) {
    return <div className="text-sm text-muted">Loading invitation…</div>;
  }

  return (
    <div className="w-full max-w-md animate-fade-up">
      <Link href="/" className="mb-8 flex items-center justify-center gap-2">
        <div className="flex h-8 w-8 items-center justify-center rounded-md bg-accent text-accent-foreground">
          <Shield className="h-4 w-4" />
        </div>
        <span className="font-semibold tracking-tight text-foreground">TrustLayer</span>
      </Link>

      <div className="card space-y-6 p-8">
        <div className="space-y-2 text-center">
          <h1 className="text-xl font-semibold tracking-tight text-foreground">
            Join {info.org_name}
          </h1>
          <p className="text-sm text-muted">
            {info.invited_by || "Someone"} invited{" "}
            <span className="text-foreground">{info.email}</span> as{" "}
            <span className="text-foreground">{roleLabel(info.role)}</span>
          </p>
        </div>

        <div className="flex gap-2 text-xs">
          <button
            type="button"
            onClick={() => setNeedsAccount(true)}
            className={`flex-1 rounded-md border py-2 transition-colors ${
              needsAccount
                ? "border-foreground bg-surface-2 text-foreground"
                : "border-border text-muted"
            }`}
          >
            New account
          </button>
          <button
            type="button"
            onClick={() => setNeedsAccount(false)}
            className={`flex-1 rounded-md border py-2 transition-colors ${
              !needsAccount
                ? "border-foreground bg-surface-2 text-foreground"
                : "border-border text-muted"
            }`}
          >
            Existing account
          </button>
        </div>

        <form onSubmit={onSubmit} className="space-y-4">
          {needsAccount && (
            <>
              <div className="space-y-1.5">
                <label className="text-xs text-muted">Your name</label>
                <input
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  className="input"
                />
              </div>
              <div className="space-y-1.5">
                <label className="text-xs text-muted">Create password</label>
                <input
                  type="password"
                  required
                  minLength={8}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="input"
                />
              </div>
            </>
          )}

          {!needsAccount && (
            <p className="text-xs text-muted">
              If you already have a TrustLayer account with{" "}
              <span className="text-foreground">{info.email}</span>, accept to join
              this organization.
            </p>
          )}

          {error && (
            <p className="rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-danger">
              {error}
            </p>
          )}

          <button type="submit" disabled={loading} className="btn-primary w-full py-2.5">
            {loading ? "Joining…" : "Accept invitation"}
          </button>
        </form>
      </div>
    </div>
  );
}
