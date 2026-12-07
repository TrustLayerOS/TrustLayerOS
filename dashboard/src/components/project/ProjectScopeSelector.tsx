"use client";

import useSWR from "swr";
import { listProjects } from "@/lib/api";
import { cn } from "@/lib/utils";
import { useProjectScope } from "@/components/project/ProjectScope";

export function ProjectScopeSelector({ className }: { className?: string }) {
  const { organizationId, projectId, ready, setProjectId } = useProjectScope();
  const { data, error, isLoading } = useSWR(
    organizationId ? ["projects", organizationId] : null,
    listProjects,
    {
    refreshInterval: 60000,
    }
  );

  return (
    <select
      aria-label="Activity scope"
      title={
        error
          ? "Project list could not be refreshed. Existing scope remains applied."
          : "Scope activity by project; settings remain organization-wide."
      }
      value={projectId ?? ""}
      disabled={!ready || isLoading}
      onChange={(event) => setProjectId(event.target.value || null)}
      className={cn(
        "input !w-[190px] !py-2 text-xs disabled:cursor-wait disabled:opacity-70",
        className
      )}
    >
      <option value="">All projects</option>
      {projectId && !data?.projects.some((project) => project.id === projectId) && (
        <option value={projectId}>Selected project</option>
      )}
      {(data?.projects ?? []).map((project) => (
        <option key={project.id} value={project.id}>
          {project.name}{project.archived_at ? " (archived)" : ""}
        </option>
      ))}
    </select>
  );
}
