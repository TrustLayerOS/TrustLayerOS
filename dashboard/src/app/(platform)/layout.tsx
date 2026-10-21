"use client";

import { AuthGuard } from "@/components/auth/AuthGuard";
import { PlatformGuard } from "@/components/platform/PlatformGuard";
import { PlatformSidebar } from "@/components/platform/PlatformSidebar";
import { TopBar } from "@/components/layout/TopBar";

export default function PlatformLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <AuthGuard>
      <PlatformGuard>
        <div className="flex h-screen overflow-hidden bg-background">
          <PlatformSidebar />
          <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
            <TopBar />
            <main className="flex-1 overflow-y-auto px-4 py-6 sm:px-6 md:px-8">{children}</main>
          </div>
        </div>
      </PlatformGuard>
    </AuthGuard>
  );
}
