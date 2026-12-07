"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import useSWR from "swr";
import { Zap, RefreshCw } from "lucide-react";
import { ScoreRing } from "@/components/ui/ScoreRing";
import { Badge, recommendationVariant, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listProjects, listSessions } from "@/lib/api";
import { useProjectScope } from "@/components/project/ProjectScope";

const STATUS_FILTERS = ["", "active", "completed", "created", "expired"] as const;

export default function SessionsPage() {
  const router = useRouter();
  const { organizationId, projectId, ready, canSelect } = useProjectScope();
  const [statusFilter, setStatusFilter] = useState("");
  const [page, setPage] = useState(0);
  const PAGE_SIZE = 25;

  useEffect(() => setPage(0), [organizationId, projectId]);
  const { data: projectList } = useSWR(
    organizationId ? ["projects", organizationId] : null,
    listProjects
  );
  const showProjectColumn = canSelect && !projectId;
  const columns = [
    "Session",
    ...(showProjectColumn ? ["Project"] : []),
    "User",
    "Type",
    "Status",
    "Decision",
    "Top reason",
    "Trust",
    "Risk",
    "Created",
  ];
  const projectNames = new Map(
    (projectList?.projects ?? []).map((project) => [project.id, project.name])
  );
  const scopeLabel = projectId ? "selected project" : canSelect ? "all projects" : "API-key project";

  const { data, error, isLoading, mutate } = useSWR(
    ready ? ["sessions", organizationId ?? "key-bound", projectId ?? (canSelect ? "all" : "key-bound"), statusFilter, page] : null,
    () => listSessions({
      status: statusFilter || undefined,
      project_id: projectId ?? undefined,
      limit: PAGE_SIZE,
      offset: page * PAGE_SIZE,
    }),
    { refreshInterval: 8000 }
  );

  return (
    <div className="space-y-5 max-w-7xl">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-foreground">Sessions</h1>
          <p className="text-sm text-muted mt-0.5">
            {data?.count ?? "—"} sessions · {scopeLabel}
          </p>
        </div>
        <button onClick={() => mutate()} className="btn-ghost flex items-center gap-1.5">
          <RefreshCw className="w-3.5 h-3.5" />
          Refresh
        </button>
      </div>

      {error && (
        <p role="alert" className="rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-danger">
          Unable to load sessions: {error instanceof Error ? error.message : "request failed"}
        </p>
      )}

      {/* Filters */}
      <div className="flex gap-1.5 flex-wrap">
        {STATUS_FILTERS.map((s) => (
          <button
            key={s || "all"}
            onClick={() => { setStatusFilter(s); setPage(0); }}
            className={`chip ${statusFilter === s ? "chip-on" : ""}`}
          >
            {s || "All"}
          </button>
        ))}
      </div>

      {/* Table */}
      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="data-table">
            <thead>
              <tr className="border-b border-border text-left">
                {columns.map((h) => (
                  <th key={h} className={h === "User" ? "hidden xl:table-cell" : undefined}>
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {isLoading ? (
                Array.from({ length: 8 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: columns.length }).map((_, j) => (
                      <td key={j} className="px-4 py-3">
                        <div className="h-3 bg-surface-2 rounded animate-pulse w-20" />
                      </td>
                    ))}
                  </tr>
                ))
              ) : data?.sessions.length === 0 ? (
                <tr>
                  <td colSpan={columns.length}>
                    <EmptyState
                      icon={Zap}
                      title="No sessions found"
                      description="Sessions show up here after an app calls the TrustLayer API with your key."
                    />
                  </td>
                </tr>
              ) : (
                (data?.sessions ?? []).map((s) => (
                  <tr
                    key={s.id}
                    className="cursor-pointer"
                    onClick={() => router.push(`/sessions/${encodeURIComponent(s.id)}`)}
                  >
                    <td className="font-mono text-xs text-foreground">
                      <Link href={`/sessions/${encodeURIComponent(s.id)}`} className="block max-w-[180px] truncate hover:underline" title={s.id}>
                        {s.id}
                      </Link>
                    </td>
                    {showProjectColumn && (
                      <td className="px-4 py-3 text-xs text-muted">
                        {s.project_id
                          ? projectNames.get(s.project_id) ?? s.project_id
                          : "Unassigned"}
                      </td>
                    )}
                    <td className="hidden text-xs text-muted-foreground xl:table-cell">{s.user_id ?? "—"}</td>
                    <td className="px-4 py-3">
                      <Badge variant="gray">{s.type}</Badge>
                    </td>
                    <td className="px-4 py-3">
                      <Badge variant={statusVariant(s.status)}>{s.status}</Badge>
                    </td>
                    <td className="px-4 py-3">
                      {s.recommendation ? (
                        <Badge variant={recommendationVariant(s.recommendation)}>{s.recommendation}</Badge>
                      ) : (
                        <span className="text-muted text-xs">—</span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-xs text-muted-foreground max-w-[180px] truncate" title={s.top_reason}>
                      {s.top_reason || "—"}
                    </td>
                    <td className="px-4 py-3">
                      {s.trust_score != null ? (
                        <div className="flex items-center gap-2">
                          <ScoreRing score={s.trust_score} size={28} strokeWidth={3} type="trust" />
                          <span className="text-xs text-foreground">{Math.round(s.trust_score)}</span>
                        </div>
                      ) : (
                        <span className="text-muted text-xs">—</span>
                      )}
                    </td>
                    <td className="px-4 py-3">
                      {s.risk_score != null ? (
                        <div className="flex items-center gap-2">
                          <ScoreRing score={s.risk_score} size={28} strokeWidth={3} type="risk" />
                          <span className="text-xs text-foreground">{Math.round(s.risk_score)}</span>
                        </div>
                      ) : (
                        <span className="text-muted text-xs">—</span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-xs text-muted whitespace-nowrap">
                      {formatDate(s.created_at)}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        {(data?.count ?? 0) > PAGE_SIZE && (
          <div className="flex items-center justify-between px-4 py-3 border-t border-border">
            <span className="text-xs text-muted">
              {page * PAGE_SIZE + 1}–{Math.min((page + 1) * PAGE_SIZE, data?.count ?? 0)} of {data?.count}
            </span>
            <div className="flex gap-2">
              <button onClick={() => setPage(p => Math.max(0, p - 1))} disabled={page === 0} className="btn-ghost text-xs disabled:opacity-40">
                ← Prev
              </button>
              <button
                onClick={() => setPage(p => p + 1)}
                disabled={(page + 1) * PAGE_SIZE >= (data?.count ?? 0)}
                className="btn-ghost text-xs disabled:opacity-40"
              >
                Next →
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
