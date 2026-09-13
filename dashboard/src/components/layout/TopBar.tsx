"use client";

import { Bell, LogOut, Search } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import { ThemeToggle } from "@/components/theme/ThemeToggle";

export function TopBar() {
  const { session, logout, roleLabel } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const isHQ = pathname.startsWith("/platform");

  function handleLogout() {
    logout();
    router.push("/login");
  }

  const initial = (session?.user.name || session?.user.email || "U")
    .charAt(0)
    .toUpperCase();

  return (
    <header className="h-14 shrink-0 flex items-center justify-between gap-4 px-4 sm:px-6 border-b border-border bg-[var(--topbar)]">
      <div className="flex min-w-0 items-center gap-3 text-sm text-muted">
        <div className="flex items-center gap-2 md:hidden">
          <div className="flex h-6 w-6 items-center justify-center rounded-md bg-accent text-accent-foreground">
            <span className="text-[10px] font-bold">{isHQ ? "HQ" : "T"}</span>
          </div>
          <span className="font-semibold text-foreground">
            {isHQ ? "TrustLayer HQ" : "TrustLayer"}
          </span>
        </div>
        <div className="hidden md:flex items-center gap-2 min-w-0">
          <Search className="h-4 w-4 shrink-0" />
          <span className="truncate">
            {isHQ ? "Platform HQ · all tenants" : "Trust Operations Center"}
          </span>
        </div>
      </div>

      <div className="flex items-center gap-2">
        <ThemeToggle />

        {!isHQ && (
          <Link
            href="/alerts"
            className="inline-flex h-8 w-8 items-center justify-center rounded-md border border-border bg-surface text-muted transition-colors hover:bg-surface-hover hover:text-foreground"
          >
            <Bell className="h-3.5 w-3.5" />
          </Link>
        )}

        {session ? (
          <div className="flex items-center gap-2 pl-1">
            <div className="hidden text-right sm:block">
              <p className="text-xs font-medium leading-tight text-foreground">
                {session.user.name}
              </p>
              <p className="text-[10px] text-muted">
                {roleLabel(session.role)} · {session.organization.name}
              </p>
            </div>
            <div className="flex h-7 w-7 items-center justify-center rounded-full border border-border bg-surface-2 text-xs font-medium text-foreground">
              {initial}
            </div>
            <button
              onClick={handleLogout}
              className="inline-flex h-8 w-8 items-center justify-center rounded-md text-muted transition-colors hover:bg-surface-hover hover:text-foreground"
              title="Sign out"
            >
              <LogOut className="h-3.5 w-3.5" />
            </button>
          </div>
        ) : (
          <div className="flex items-center gap-2 text-xs text-muted">
            <span className="badge badge-gray">API key mode</span>
            <Link href="/login" className="btn-ghost px-2 py-1">
              Sign in
            </Link>
          </div>
        )}
      </div>
    </header>
  );
}
