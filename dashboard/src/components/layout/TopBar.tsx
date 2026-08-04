"use client";

import { Bell, LogOut, Search } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";

export function TopBar() {
  const { session, logout, roleLabel } = useAuth();
  const router = useRouter();

  function handleLogout() {
    logout();
    router.push("/login");
  }

  const initial = (session?.user.name || session?.user.email || "U")
    .charAt(0)
    .toUpperCase();

  return (
    <header className="h-14 shrink-0 flex items-center justify-between px-6 border-b border-zinc-800 bg-[#0d0d0f]">
      <div className="flex items-center gap-2 text-zinc-500 text-sm">
        <Search className="w-4 h-4" />
        <span>Trust Operations Center</span>
      </div>

      <div className="flex items-center gap-3">
        <Link
          href="/alerts"
          className="relative p-2 rounded-lg hover:bg-zinc-800 text-zinc-400 hover:text-white transition-colors"
        >
          <Bell className="w-4 h-4" />
        </Link>

        {session ? (
          <div className="flex items-center gap-2">
            <div className="text-right hidden sm:block">
              <p className="text-xs text-zinc-200 leading-tight">{session.user.name}</p>
              <p className="text-[10px] text-zinc-500">
                {roleLabel(session.role)} · {session.organization.name}
              </p>
            </div>
            <div className="w-7 h-7 rounded-full bg-brand-600 flex items-center justify-center text-xs font-medium text-white">
              {initial}
            </div>
            <button
              onClick={handleLogout}
              className="p-2 rounded-lg text-zinc-500 hover:text-white hover:bg-zinc-800"
              title="Sign out"
            >
              <LogOut className="w-3.5 h-3.5" />
            </button>
          </div>
        ) : (
          <div className="flex items-center gap-2 text-xs text-zinc-500">
            <span className="badge badge-yellow">API key mode</span>
            <Link href="/login" className="text-brand-400 hover:text-brand-300">
              Sign in
            </Link>
          </div>
        )}
      </div>
    </header>
  );
}
