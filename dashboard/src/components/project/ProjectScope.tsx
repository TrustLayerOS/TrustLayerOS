"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { useAuth } from "@/components/auth/AuthProvider";

interface ProjectScopeValue {
  organizationId: string | null;
  projectId: string | null;
  ready: boolean;
  canSelect: boolean;
  setProjectId: (projectId: string | null) => void;
}

const ProjectScopeContext = createContext<ProjectScopeValue | null>(null);

export function ProjectScopeProvider({ children }: { children: ReactNode }) {
  const { session } = useAuth();
  const organizationId = session?.organization.id ?? null;
  const [loadedOrganizationId, setLoadedOrganizationId] = useState<string | null>(null);
  const [storedProjectId, setStoredProjectId] = useState<string | null>(null);
  const ready = !organizationId || loadedOrganizationId === organizationId;

  useEffect(() => {
    if (!organizationId) {
      setStoredProjectId(null);
      setLoadedOrganizationId(null);
      return;
    }

    setStoredProjectId(
      window.localStorage.getItem(`trustlayer:project-scope:${organizationId}`) || null
    );
    setLoadedOrganizationId(organizationId);
  }, [organizationId]);

  useEffect(() => {
    if (!organizationId || loadedOrganizationId !== organizationId) return;
    const key = `trustlayer:project-scope:${organizationId}`;
    const onStorage = (event: StorageEvent) => {
      if (event.key === key) setStoredProjectId(event.newValue || null);
    };
    window.addEventListener("storage", onStorage);
    return () => window.removeEventListener("storage", onStorage);
  }, [loadedOrganizationId, organizationId]);

  const setProjectId = useCallback(
    (projectId: string | null) => {
      if (!organizationId || loadedOrganizationId !== organizationId) return;
      window.localStorage.setItem(
        `trustlayer:project-scope:${organizationId}`,
        projectId ?? ""
      );
      setStoredProjectId(projectId);
    },
    [loadedOrganizationId, organizationId]
  );

  const value = useMemo(
    () => ({
      organizationId,
      projectId: organizationId ? storedProjectId : null,
      ready,
      canSelect: Boolean(organizationId),
      setProjectId,
    }),
    [organizationId, ready, setProjectId, storedProjectId]
  );

  return (
    <ProjectScopeContext.Provider value={value}>
      {children}
    </ProjectScopeContext.Provider>
  );
}

export function useProjectScope() {
  const context = useContext(ProjectScopeContext);
  if (!context) {
    throw new Error("useProjectScope must be used within ProjectScopeProvider");
  }
  return context;
}
