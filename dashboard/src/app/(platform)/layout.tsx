"use client";

"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { AuthGuard } from "@/components/auth/AuthGuard";
import { PlatformGuard } from "@/components/platform/PlatformGuard";
import { PlatformSidebar, platformNav } from "@/components/platform/PlatformSidebar";
import { TopBar } from "@/components/layout/TopBar";
import { cn } from "@/lib/utils";

export default function PlatformLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const pathname = usePathname();

  return (
    <AuthGuard>
      <PlatformGuard>
        <div className="flex h-screen overflow-hidden bg-background">
          <PlatformSidebar />
          <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
            <TopBar />
            <nav className="md:hidden flex gap-1 overflow-x-auto border-b border-border px-3 py-2">
              {platformNav.map(({ href, label }) => {
                const active = href === "/platform" ? pathname === "/platform" : pathname.startsWith(href);
                return (
                  <Link
                    key={href}
                    href={href}
                    className={cn(
                      "shrink-0 rounded-md px-2.5 py-1 text-xs",
                      active ? "bg-surface-2 text-foreground" : "text-muted"
                    )}
                  >
                    {label}
                  </Link>
                );
              })}
            </nav>
            <main className="flex-1 overflow-y-auto p-6 md:p-8">{children}</main>
          </div>
        </div>
      </PlatformGuard>
    </AuthGuard>
  );
}
