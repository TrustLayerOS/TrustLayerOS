import { AuthGuard } from "@/components/auth/AuthGuard";
import { Sidebar } from "@/components/layout/Sidebar";
import { TopBar } from "@/components/layout/TopBar";
import { ProjectScopeProvider } from "@/components/project/ProjectScope";

export default function ConsoleLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <AuthGuard>
      <ProjectScopeProvider>
        <div className="flex h-screen overflow-hidden bg-background">
          <Sidebar />
          <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
            <TopBar />
            <main className="app-main flex-1 overflow-y-auto px-4 py-5 sm:px-6 xl:px-8 2xl:px-10">
              {children}
            </main>
          </div>
        </div>
      </ProjectScopeProvider>
    </AuthGuard>
  );
}
