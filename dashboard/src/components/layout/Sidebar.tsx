"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  ShieldCheck,
  AlertTriangle,
  BarChart3,
  Settings,
  Zap,
  Webhook,
  FileText,
  Brain,
  Lock,
  Users,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { useAuth } from "@/components/auth/AuthProvider";

const nav = [
  {
    group: "Overview",
    items: [
      { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
      { href: "/sessions", label: "Sessions", icon: Zap },
      { href: "/analytics", label: "Analytics", icon: BarChart3 },
    ],
  },
  {
    group: "Security",
    items: [
      { href: "/alerts", label: "Alerts", icon: AlertTriangle },
      { href: "/policies", label: "Policies", icon: ShieldCheck },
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
    items: [
      { href: "/models", label: "ML Models", icon: Brain },
    ],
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
    <aside className="w-56 shrink-0 flex flex-col h-full bg-[#0d0d0f] border-r border-zinc-800">
      <div className="px-4 py-5 border-b border-zinc-800">
        <Link href="/dashboard" className="flex items-center gap-2">
          <div className="w-7 h-7 rounded-lg bg-brand-500 flex items-center justify-center">
            <ShieldCheck className="w-4 h-4 text-white" />
          </div>
          <div className="min-w-0">
            <span className="font-semibold text-white text-sm block">TrustLayer</span>
            {session?.organization.name && (
              <span className="text-[10px] text-zinc-500 truncate block">
                {session.organization.name}
              </span>
            )}
          </div>
        </Link>
      </div>

      <nav className="flex-1 overflow-y-auto px-2 py-4 space-y-6">
        {nav.map((group) => (
          <div key={group.group}>
            <p className="px-3 mb-1 text-[10px] uppercase tracking-widest font-medium text-zinc-600">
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
                        "flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors",
                        active
                          ? "bg-brand-500/10 text-brand-400"
                          : "text-zinc-500 hover:text-zinc-200 hover:bg-zinc-800/60"
                      )}
                    >
                      <Icon className="w-4 h-4 shrink-0" />
                      {label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </nav>

      <div className="px-4 py-4 border-t border-zinc-800">
        <p className="text-[10px] text-zinc-600">v0.1.0 · Development</p>
      </div>
    </aside>
  );
}
