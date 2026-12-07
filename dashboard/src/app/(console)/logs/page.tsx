"use client";

import { useEffect, useState } from "react";
import useSWR from "swr";
import { Activity, RefreshCw, ScrollText } from "lucide-react";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listOperationalLogs, listProjects } from "@/lib/api";
import { useProjectScope } from "@/components/project/ProjectScope";

function statusClass(status: number) {
  if (status >= 500) return "text-danger";
  if (status >= 400) return "text-warning";
  return "text-success";
}

export default function LogsPage() {
  const { organizationId, projectId, ready, canSelect } = useProjectScope();
  const [page, setPage] = useState(0);
  const PAGE_SIZE = 50;
  useEffect(() => setPage(0), [organizationId, projectId]);
  const { data: projectList } = useSWR(
    ready && organizationId ? ["projects", organizationId] : null,
    listProjects
  );
  const { data, error, isLoading, mutate } = useSWR(
    ready ? ["oplogs", organizationId ?? "key-bound", projectId ?? "all", page] : null,
    () => listOperationalLogs({
      limit: PAGE_SIZE,
      offset: page * PAGE_SIZE,
      project_id: projectId ?? undefined,
    }),
    { refreshInterval: 15000 }
  );
  const projectNames = new Map(
    (projectList?.projects ?? []).map((project) => [project.id, project.name])
  );
  const showProjectColumn = canSelect && !projectId;
  const columnCount = showProjectColumn ? 5 : 4;
  const scopeName = projectId
    ? projectNames.get(projectId) ?? "Selected project"
    : canSelect ? "All projects" : "API-key project";

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <div className="page-heading-icon">
            <ScrollText className="h-5 w-5" />
          </div>
          <div>
            <h1 className="console-page-title">HTTP request logs</h1>
            <p className="text-sm text-muted mt-1">
              {scopeName} · inspect API activity, response health, and request outcomes.
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3">
          <span className="badge badge-gray">
            <Activity className="h-3.5 w-3.5" />
            {(data?.count ?? 0).toLocaleString()} requests
          </span>
          <button
            type="button"
            onClick={() => mutate()}
            aria-label="Refresh request logs"
            className="btn-secondary"
          >
          <RefreshCw className={`h-4 w-4 ${isLoading ? "animate-spin" : ""}`} />
          Refresh
          </button>
        </div>
      </div>

      {error && (
        <p role="alert" className="rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-danger">
          Unable to load request logs: {error instanceof Error ? error.message : "request failed"}
        </p>
      )}
      {projectId && (
        <p className="text-xs text-muted">
          Older organization-level logs without project attribution are available under All projects.
        </p>
      )}

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="data-table">
            <thead>
              <tr className="border-b border-border">
                {["Time", ...(showProjectColumn ? ["Project"] : []), "Route", "Status", "Reason"].map((h) => (
                  <th key={h} className="px-4 py-3 text-left text-xs font-medium text-muted uppercase tracking-wider">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {isLoading ? (
                Array.from({ length: 8 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: columnCount }).map((_, j) => (
                      <td key={j} className="px-4 py-3">
                        <div className="h-3 bg-surface-2 rounded animate-pulse" />
                      </td>
                    ))}
                  </tr>
                ))
              ) : (data?.logs.length ?? 0) === 0 ? (
                <tr>
                  <td colSpan={columnCount}>
                    <EmptyState
                      icon={ScrollText}
                      title="No request logs"
                      description={projectId
                        ? "Project API requests appear here after project attribution is enabled. Older unscoped logs remain under All projects."
                        : "Ingest and evaluate calls show up here with the status and a short reason."}
                    />
                  </td>
                </tr>
              ) : (
                data?.logs.map((entry) => (
                  <tr key={entry.id} className="hover:bg-surface-2/20 transition-colors">
                    <td className="px-4 py-3 text-xs text-muted whitespace-nowrap">{formatDate(entry.created_at)}</td>
                    {showProjectColumn && (
                      <td className="px-4 py-3 text-xs text-muted">
                        {entry.project_id
                          ? projectNames.get(entry.project_id) ?? entry.project_id
                          : "Organization"}
                      </td>
                    )}
                    <td className="px-4 py-3 font-mono text-xs">
                      {entry.method} {entry.route}
                    </td>
                    <td className={`px-4 py-3 font-mono text-xs ${statusClass(entry.status)}`}>{entry.status}</td>
                    <td className="px-4 py-3 text-xs">{entry.reason}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        {(data?.count ?? 0) > PAGE_SIZE && (
          <div className="flex items-center justify-between px-4 py-3 border-t border-border">
            <span className="text-xs text-muted">
              Showing {page * PAGE_SIZE + 1}–{Math.min((page + 1) * PAGE_SIZE, data?.count ?? 0)} of {data?.count}
            </span>
            <div className="flex gap-2">
              <button onClick={() => setPage((p) => Math.max(0, p - 1))} disabled={page === 0} className="btn-ghost text-xs disabled:opacity-40">
                Prev
              </button>
              <button
                onClick={() => setPage((p) => p + 1)}
                disabled={(page + 1) * PAGE_SIZE >= (data?.count ?? 0)}
                className="btn-ghost text-xs disabled:opacity-40"
              >
                Next
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
