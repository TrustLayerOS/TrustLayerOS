"use client";

import { useEffect, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import { getApiKey } from "@/lib/auth";

export function AuthGuard({ children }: { children: ReactNode }) {
  const { session, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (loading) return;
    // Allow API-key-only access for local/dev, but prefer full login.
    if (!session && !getApiKey()) {
      router.replace("/login");
    }
  }, [session, loading, router]);

  if (loading) {
    return (
      <div className="flex h-screen items-center justify-center bg-[#0a0a0b] text-zinc-500 text-sm">
        Loading…
      </div>
    );
  }

  if (!session && !getApiKey()) {
    return null;
  }

  return <>{children}</>;
}
