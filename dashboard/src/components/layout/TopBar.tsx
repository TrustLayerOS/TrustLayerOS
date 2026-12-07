"use client";

import { useEffect, useState } from "react";
import { Bell, Building2, LogOut, Menu, X } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import { ThemeToggle } from "@/components/theme/ThemeToggle";
import { ProjectScopeSelector } from "@/components/project/ProjectScopeSelector";
import { consoleNav } from "@/components/layout/Sidebar";
import { platformNav } from "@/components/platform/PlatformSidebar";
import { cn } from "@/lib/utils";

export function TopBar() {
  const { session, logout, roleLabel } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const isHQ = pathname.startsWith("/platform");
  const [menuOpen, setMenuOpen] = useState(false);
  useEffect(() => setMenuOpen(false), [pathname]);

  function handleLogout() {
    logout();
    router.push("/login");
  }

  const initial = (session?.user.name || session?.user.email || "U")
    .charAt(0)
    .toUpperCase();

  const place = pageLabel(pathname, isHQ);
  const currentItem = isHQ
    ? platformNav.find((item) =>
        item.href === "/platform" ? pathname === item.href : pathname.startsWith(item.href)
      )
    : consoleNav
        .flatMap((group) => group.items)
        .find((item) =>
          item.href === "/dashboard" ? pathname === item.href : pathname.startsWith(item.href)
        );
  const PageIcon = currentItem?.icon;

  return (
    <header className="app-topbar relative z-20 h-16 shrink-0 flex items-center justify-between gap-4 px-4 sm:px-6 border-b">
      <div className="flex min-w-0 items-center gap-3 text-sm text-muted">
        <button
          type="button"
          className="md:hidden inline-flex h-9 w-9 items-center justify-center rounded-xl border border-border bg-surface text-foreground transition-colors hover:bg-surface-hover"
          aria-label={menuOpen ? "Close navigation" : "Open navigation"}
          aria-expanded={menuOpen}
          aria-controls="mobile-navigation"
          onClick={() => setMenuOpen((v) => !v)}
        >
          {menuOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
        </button>
        <div className="flex items-center gap-2 md:hidden">
          <div className="sidebar-logo flex h-7 w-7 items-center justify-center rounded-lg">
            <span className="text-[10px] font-bold">{isHQ ? "HQ" : "T"}</span>
          </div>
          <span className="font-semibold text-foreground">
            {isHQ ? "TrustLayer HQ" : "TrustLayer"}
          </span>
        </div>
        <div className="hidden md:flex items-center gap-3 min-w-0 text-sm">
          <span className="text-muted">{isHQ ? "Platform HQ" : "Workspace"}</span>
          <span className="text-border-strong">/</span>
          {PageIcon && (
            <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-surface-2 text-accent">
              <PageIcon className="h-4 w-4" />
            </span>
          )}
          <span className="truncate font-semibold text-foreground">{place}</span>
        </div>
      </div>

      <div className="flex items-center gap-2">
        {!isHQ && session && (
          <ProjectScopeSelector className="hidden sm:block" />
        )}
        <ThemeToggle />

        {!isHQ && (
          <Link
            href="/alerts"
            aria-label="View alerts"
            title="View alerts"
            className="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-border bg-surface text-muted transition-colors hover:bg-surface-hover hover:text-foreground"
          >
            <Bell className="h-4 w-4" />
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
            <div className="flex h-8 w-8 items-center justify-center rounded-xl border border-border bg-surface-2 text-xs font-semibold text-foreground">
              {initial}
            </div>
            <button
              onClick={handleLogout}
              className="inline-flex h-9 w-9 items-center justify-center rounded-xl text-muted transition-colors hover:bg-surface-hover hover:text-foreground"
              title="Sign out"
              aria-label="Sign out"
            >
              <LogOut className="h-4 w-4" />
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
      {menuOpen && (
        <>
          <button
            type="button"
            aria-label="Close navigation"
            className="fixed inset-0 z-10 bg-slate-950/30 backdrop-blur-[2px] md:hidden"
            onClick={() => setMenuOpen(false)}
          />
          <nav
            id="mobile-navigation"
            aria-label="Mobile navigation"
            className="absolute left-3 right-3 top-[calc(100%-2px)] z-30 max-h-[75vh] overflow-y-auto rounded-2xl border border-border bg-surface p-3 shadow-2xl md:hidden"
          >
            <div className="space-y-4">
              {!isHQ && session && (
                <div className="space-y-1 px-2">
                  <label className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted">
                    Activity scope
                  </label>
                  <ProjectScopeSelector className="!w-full" />
                </div>
              )}
              {isHQ ? (
            <>
              <div className="space-y-1">
                <p className="px-3 text-[10px] font-semibold uppercase tracking-[0.16em] text-muted">
                  Platform
                </p>
                {platformNav.map((item) => {
                  const active =
                    item.href === "/platform" ? pathname === item.href : pathname.startsWith(item.href);
                  const Icon = item.icon;
                  return (
                    <Link
                      key={item.href}
                      href={item.href}
                      aria-current={active ? "page" : undefined}
                      className={cn("nav-link", active && "nav-link-active")}
                      onClick={() => setMenuOpen(false)}
                    >
                      <Icon className="h-4 w-4" />
                      {item.label}
                    </Link>
                  );
                })}
                <Link
                  href="/dashboard"
                  className="nav-link text-muted"
                  onClick={() => setMenuOpen(false)}
                >
                  <Building2 className="h-4 w-4" />
                  Customer console
                </Link>
              </div>
            </>
          ) : (
            <>
              {consoleNav.map((group) => (
                <div key={group.group} className="space-y-1">
                  <p className="px-3 text-[10px] font-semibold uppercase tracking-[0.16em] text-muted">
                    {group.group}
                  </p>
                  {group.items.map((item) => {
                    const active =
                      item.href === "/dashboard" ? pathname === item.href : pathname.startsWith(item.href);
                    const Icon = item.icon;
                    return (
                      <Link
                        key={item.href}
                        href={item.href}
                        aria-current={active ? "page" : undefined}
                        className={cn("nav-link", active && "nav-link-active")}
                        onClick={() => setMenuOpen(false)}
                      >
                        <Icon className="h-4 w-4" />
                        {item.label}
                      </Link>
                    );
                  })}
                </div>
              ))}
              {session?.platform_admin && (
                <Link
                  href="/platform"
                  className="nav-link"
                  onClick={() => setMenuOpen(false)}
                >
                  <Building2 className="h-4 w-4" />
                  Platform HQ
                </Link>
              )}
            </>
          )}
            </div>
          </nav>
        </>
      )}
    </header>
  );
}

function pageLabel(pathname: string, isHQ: boolean): string {
  if (!isHQ) {
    const hit = consoleNav
      .flatMap((group) => group.items)
      .find((item) =>
        item.href === "/dashboard" ? pathname === "/dashboard" : pathname.startsWith(item.href)
      );
    return hit?.label ?? "Overview";
  }
  const hit = platformNav.find((item) =>
    item.href === "/platform" ? pathname === "/platform" : pathname.startsWith(item.href)
  );
  return hit?.label ?? "Overview";
}
