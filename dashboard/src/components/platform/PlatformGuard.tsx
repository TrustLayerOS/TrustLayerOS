"use client";

import { useEffect, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";

export function PlatformGuard({ children }: { children: ReactNode }) {
  const { session, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (loading) return;
    if (!session?.platform_admin) {
      router.replace("/dashboard");
    }
  }, [session, loading, router]);

  if (loading || !session?.platform_admin) {
    return (
      <div className="flex h-screen items-center justify-center bg-background text-sm text-muted">
        Checking operator access…
      </div>
    );
  }

  return <>{children}</>;
}
