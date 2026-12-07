"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  Shield,
  AlertTriangle,
  BarChart3,
  Settings,
  Zap,
  Crosshair,
  Webhook,
  FileText,
  ScrollText,
  Activity,
  Brain,
  Lock,
  Users,
  Building2,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { useAuth } from "@/components/auth/AuthProvider";

export const consoleNav = [
  {
    group: "Overview",
    items: [
      { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
      { href: "/projects", label: "Projects", icon: Building2 },
    ],
  },
  {
    group: "Project activity",
    items: [
      { href: "/sessions", label: "Sessions", icon: Zap },
      { href: "/scenes", label: "Scenes", icon: Crosshair },
      { href: "/analytics", label: "Analytics", icon: BarChart3 },
      { href: "/alerts", label: "Alerts", icon: AlertTriangle },
      { href: "/logs", label: "HTTP logs", icon: ScrollText },
      { href: "/signals", label: "Signals", icon: Activity },
    ],
  },
  {
    group: "Security",
    items: [
      { href: "/policies", label: "Policies", icon: Shield },
    ],
  },
  {
    group: "Integrations",
    items: [
      { href: "/webhooks", label: "Webhooks", icon: Webhook },
      { href: "/audit", label: "Audit Logs", icon: FileText },
    ],
  },
  {
    group: "AI",
    items: [{ href: "/models", label: "ML Models", icon: Brain }],
  },
  {
    group: "Organization",
    items: [
      { href: "/team", label: "Team", icon: Users },
      { href: "/compliance", label: "Compliance", icon: Lock },
      { href: "/settings", label: "Settings", icon: Settings },
    ],
  },
];

export function Sidebar() {
  const pathname = usePathname();
  const { session } = useAuth();

  return (
    <aside className="app-sidebar hidden md:flex w-[248px] shrink-0 flex-col h-full border-r">
      <div className="sidebar-brand px-4 py-5 border-b">
        <Link href="/dashboard" className="flex items-center gap-2.5 min-w-0">
          <div className="sidebar-logo flex h-8 w-8 items-center justify-center rounded-xl">
            <Shield className="h-3.5 w-3.5" />
          </div>
          <div className="min-w-0">
            <span className="block text-sm font-semibold tracking-tight text-foreground">
              TrustLayer
            </span>
            {session?.organization.name && (
              <span className="block truncate text-[11px] text-muted">
                {session.organization.name}
              </span>
            )}
          </div>
        </Link>
      </div>

      <nav className="flex-1 overflow-y-auto px-2.5 py-5 space-y-6">
        {consoleNav.map((group) => (
          <div key={group.group}>
            <p className="sidebar-group-label px-3 mb-2 text-[10px] font-semibold uppercase tracking-[0.16em]">
              {group.group}
            </p>
            <ul className="space-y-0.5">
              {group.items.map(({ href, label, icon: Icon }) => {
                const active =
                  href === "/dashboard"
                    ? pathname === "/dashboard"
                    : pathname.startsWith(href);
                return (
                  <li key={href}>
                    <Link
                      href={href}
                      className={cn(
                        "nav-link",
                        active && "nav-link-active"
                      )}
                    >
                      <Icon className="h-4 w-4 shrink-0 opacity-70" />
                      {label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </nav>

      <div className="sidebar-footer px-4 py-4 border-t space-y-2">
        {session?.platform_admin && (
          <Link href="/platform" className="nav-link text-xs">
            <Building2 className="h-3.5 w-3.5" />
            Platform HQ
          </Link>
        )}
        <p className="text-[10px] text-muted">Trust Ops · v0.1.0</p>
      </div>
    </aside>
  );
}
