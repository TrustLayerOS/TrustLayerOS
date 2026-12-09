"use client";

import { useEffect, useRef, useState } from "react";
import {
  Bell,
  Building2,
  ChevronDown,
  Lock,
  LogOut,
  Menu,
  Users,
  X,
} from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import { ThemeToggle } from "@/components/theme/ThemeToggle";
import { ProjectScopeSelector } from "@/components/project/ProjectScopeSelector";
import {
  AccountSectionDialog,
  type AccountSection,
} from "@/components/account/AccountSectionDialog";
import { consoleNav } from "@/components/layout/Sidebar";
import { platformNav } from "@/components/platform/PlatformSidebar";
import { cn } from "@/lib/utils";

export function TopBar() {
  const { session, logout, roleLabel } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const isHQ = pathname.startsWith("/platform");
  const [menuOpen, setMenuOpen] = useState(false);
  const [accountMenuOpen, setAccountMenuOpen] = useState(false);
  const [accountSection, setAccountSection] = useState<AccountSection | null>(null);
  const accountMenuRef = useRef<HTMLDivElement>(null);
  const accountButtonRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    setMenuOpen(false);
    setAccountMenuOpen(false);
    setAccountSection(null);
  }, [pathname]);
  useEffect(() => {
    if (!accountMenuOpen) return;

    function handlePointerDown(event: PointerEvent) {
      if (event.target instanceof Node && !accountMenuRef.current?.contains(event.target)) {
        setAccountMenuOpen(false);
      }
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setAccountMenuOpen(false);
        accountButtonRef.current?.focus();
      }
    }

    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [accountMenuOpen]);

  function handleLogout() {
    setAccountMenuOpen(false);
    setAccountSection(null);
    logout();
    router.push("/login");
  }

  function openAccountSection(section: AccountSection) {
    setAccountMenuOpen(false);
    setAccountSection(section);
  }

  function closeAccountSection() {
    setAccountSection(null);
    accountButtonRef.current?.focus();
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
          <div className="relative pl-1" ref={accountMenuRef}>
            <button
              ref={accountButtonRef}
              type="button"
              onClick={() => {
                setMenuOpen(false);
                setAccountMenuOpen((open) => !open);
              }}
              className="inline-flex items-center gap-2 rounded-xl border border-transparent px-2 py-1.5 text-left transition-colors hover:border-border hover:bg-surface-hover"
              aria-label={`Account menu for ${session.user.name}`}
              aria-expanded={accountMenuOpen}
              aria-controls="account-menu"
            >
              <span className="hidden text-right sm:block">
                <span className="block text-xs font-medium leading-tight text-foreground">
                  {session.user.name}
                </span>
                <span className="block text-[10px] text-muted">
                  {roleLabel(session.role)} · {session.organization.name}
                </span>
              </span>
              <span className="flex h-8 w-8 items-center justify-center rounded-xl border border-border bg-surface-2 text-xs font-semibold text-foreground">
                {initial}
              </span>
              <ChevronDown
                className={cn("h-3.5 w-3.5 text-muted transition-transform", accountMenuOpen && "rotate-180")}
                aria-hidden="true"
              />
            </button>
            {accountMenuOpen && (
              <div
                id="account-menu"
                className="absolute right-0 top-full z-50 mt-2 w-64 rounded-xl border border-border bg-surface p-2 shadow-xl"
              >
                <div className="px-3 py-2">
                  <p className="truncate text-sm font-medium text-foreground">{session.user.name}</p>
                  <p className="truncate text-xs text-muted">
                    {roleLabel(session.role)} · {session.organization.name}
                  </p>
                </div>
                {!isHQ && (
                  <>
                    <div className="my-1 border-t border-border" />
                    <button
                      type="button"
                      onClick={() => openAccountSection("team")}
                      className="flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-foreground transition-colors hover:bg-surface-hover"
                    >
                      <Users className="h-4 w-4 text-muted" />
                      Team
                    </button>
                    <button
                      type="button"
                      onClick={() => openAccountSection("compliance")}
                      className="flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-foreground transition-colors hover:bg-surface-hover"
                    >
                      <Lock className="h-4 w-4 text-muted" />
                      Compliance
                    </button>
                  </>
                )}
                <div className="my-1 border-t border-border" />
                <ThemeToggle showLabel />
                <button
                  type="button"
                  onClick={handleLogout}
                  className="flex w-full items-center gap-3 rounded-lg px-3 py-2 text-sm text-foreground transition-colors hover:bg-surface-hover"
                >
                  <LogOut className="h-4 w-4 text-muted" />
                  Sign out
                </button>
              </div>
            )}
          </div>
        ) : (
          <div className="flex items-center gap-2 text-xs text-muted">
            <ThemeToggle />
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
      {accountSection && (
        <AccountSectionDialog
          section={accountSection}
          onClose={closeAccountSection}
        />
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
