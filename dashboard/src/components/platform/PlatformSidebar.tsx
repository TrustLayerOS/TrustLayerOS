"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Building2,
  LayoutDashboard,
  Users,
  Activity,
  ScrollText,
  ArrowLeft,
  Zap,
  Shield,
} from "lucide-react";
import { cn } from "@/lib/utils";

const nav = [
  { href: "/platform", label: "Overview", icon: LayoutDashboard },
  { href: "/platform/tenants", label: "Tenants", icon: Building2 },
  { href: "/platform/sessions", label: "Sessions", icon: Zap },
  { href: "/platform/users", label: "Console users", icon: Users },
  { href: "/platform/events", label: "Events", icon: Activity },
  { href: "/platform/logs", label: "Audit logs", icon: ScrollText },
];

export { nav as platformNav };

export function PlatformSidebar() {
  const pathname = usePathname();

  return (
    <aside className="hidden md:flex w-[240px] shrink-0 flex-col h-full border-r border-border bg-[var(--sidebar)]">
      <div className="px-4 py-5 border-b border-border">
        <Link href="/platform" className="flex items-center gap-2.5 min-w-0">
          <div className="flex h-7 w-7 items-center justify-center rounded-md bg-accent text-accent-foreground">
            <Shield className="h-3.5 w-3.5" />
          </div>
          <div className="min-w-0">
            <span className="block text-sm font-semibold tracking-tight text-foreground">TrustLayer HQ</span>
            <span className="block truncate text-[11px] text-muted">All tenants</span>
          </div>
        </Link>
      </div>
      <nav className="flex-1 overflow-y-auto px-2 py-4">
        <ul className="space-y-0.5">
          {nav.map(({ href, label, icon: Icon }) => {
            const active = href === "/platform" ? pathname === "/platform" : pathname.startsWith(href);
            return (
              <li key={href}>
                <Link href={href} className={cn("nav-link", active && "nav-link-active")}>
                  <Icon className="h-4 w-4 shrink-0 opacity-70" />
                  {label}
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
      <div className="px-4 py-4 border-t border-border">
        <Link href="/dashboard" className="nav-link text-xs">
          <ArrowLeft className="h-3.5 w-3.5" />
          Customer console
        </Link>
      </div>
    </aside>
  );
}
