"use client";

import { useState } from "react";
import useSWR from "swr";
import Link from "next/link";
import { CheckCircle2, Clock } from "lucide-react";
import { Badge, severityVariant, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listAlerts, listProjects, resolveAlert, type AlertData } from "@/lib/api";
import { useProjectScope } from "@/components/project/ProjectScope";

const STATUS_TABS = ["", "open", "investigating", "resolved"] as const;

export default function AlertsPage() {
  const { organizationId, projectId, ready, canSelect } = useProjectScope();
  const [statusTab, setStatusTab] = useState("open");
  const [resolving, setResolving] = useState<string | null>(null);
  const [operationError, setOperationError] = useState("");
  const { data: projectList } = useSWR(
    organizationId ? ["projects", organizationId] : null,
    listProjects
  );

  const { data, error, isLoading, mutate } = useSWR(
    ready ? ["alerts", organizationId ?? "key-bound", projectId ?? (canSelect ? "all" : "key-bound"), statusTab] : null,
    () => listAlerts({
      status: statusTab || undefined,
      limit: 100,
      project_id: projectId ?? undefined,
    }),
    { refreshInterval: 10000 }
  );

  async function handleResolve(alert: AlertData) {
    setResolving(alert.id);
    setOperationError("");
    try {
      await resolveAlert(alert.id, { notes: "Resolved from dashboard" });
      await mutate();
    } catch (error) {
      setOperationError(error instanceof Error ? error.message : "Unable to resolve alert");
    } finally {
      setResolving(null);
    }
  }

  const sevDot = (sev: string) => {
    if (sev === "critical" || sev === "high") return "bg-danger";
    if (sev === "medium") return "bg-warning";
    return "bg-muted";
  };
  const projectNames = new Map(
    (projectList?.projects ?? []).map((project) => [project.id, project.name])
  );

  return (
    <div className="space-y-5 max-w-7xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Alerts</h1>
        <p className="text-sm text-muted mt-0.5">
          Trust and risk notifications · {projectId ? "selected project" : canSelect ? "all projects" : "API-key project"}
        </p>
      </div>

      {operationError && (
        <p role="alert" className="rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-danger">
          {operationError}
        </p>
      )}
      {error && (
        <p role="alert" className="rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-danger">
          Unable to load alerts: {error instanceof Error ? error.message : "request failed"}
        </p>
      )}

      {/* Tabs */}
      <div className="flex gap-1.5">
        {STATUS_TABS.map((t) => (
          <button
            key={t || "all"}
            onClick={() => setStatusTab(t)}
            className={`chip ${statusTab === t ? "chip-on" : ""}`}
          >
            {t || "All"}
          </button>
        ))}
      </div>

      {/* Alerts list */}
      <div className="space-y-2">
        {isLoading ? (
          Array.from({ length: 5 }).map((_, i) => (
            <div key={i} className="card h-16 animate-pulse" />
          ))
        ) : data?.alerts.length === 0 ? (
          <div className="card">
            <EmptyState
              icon={CheckCircle2}
              title="No alerts"
              description={statusTab === "open" ? "No open alerts — your platform looks healthy." : "No alerts in this category."}
            />
          </div>
        ) : (
          (data?.alerts ?? []).map((alert) => (
            <div
              key={alert.id}
              className="card p-4 flex items-start gap-4 hover:border-border transition-colors"
            >
              <span className={`mt-1.5 h-2 w-2 shrink-0 rounded-full ${sevDot(alert.severity)}`} />

              <div className="flex-1 min-w-0">
                <div className="flex flex-wrap items-center gap-2 mb-1">
                  <Badge variant={severityVariant(alert.severity)}>{alert.severity}</Badge>
                  <Badge variant={statusVariant(alert.status)}>{alert.status}</Badge>
                  <Badge variant="gray">{alert.type}</Badge>
                </div>
                <p className="text-sm text-foreground font-medium">{alert.title}</p>

                <div className="flex flex-wrap gap-4 mt-2 text-xs text-muted">
                  {alert.risk_score != null && (
                    <span>Risk: <span className="text-foreground">{Math.round(alert.risk_score)}</span></span>
                  )}
                  {alert.session_id && (
                    <Link href={`/sessions/${alert.session_id}`} className="max-w-[180px] truncate font-mono underline" title={alert.session_id}>
                      {alert.session_id}
                    </Link>
                  )}
                  {!projectId && alert.project_id && (
                    <Link
                      href={`/projects/${encodeURIComponent(alert.project_id)}`}
                      className="truncate underline"
                      title={alert.project_id}
                    >
                      {projectNames.get(alert.project_id) ?? alert.project_id}
                    </Link>
                  )}
                  {alert.user_id && (
                    <span>User: <span className="text-muted-foreground">{alert.user_id}</span></span>
                  )}
                  <span className="flex items-center gap-1">
                    <Clock className="w-3 h-3" />
                    {formatDate(alert.created_at)}
                  </span>
                </div>

                {alert.signals && alert.signals.length > 0 && (
                  <div className="flex flex-wrap gap-1.5 mt-2">
                    {alert.signals.slice(0, 5).map((sig) => (
                      <span key={sig} className="px-1.5 py-0.5 bg-surface-2 rounded text-[10px] text-muted-foreground">
                        {sig}
                      </span>
                    ))}
                  </div>
                )}
              </div>

              {alert.status === "open" && (
                <button
                  onClick={() => handleResolve(alert)}
                  disabled={resolving === alert.id}
                  className="btn-ghost text-xs shrink-0 flex items-center gap-1.5 disabled:opacity-50"
                >
                  <CheckCircle2 className="w-3.5 h-3.5" />
                  {resolving === alert.id ? "Resolving…" : "Resolve"}
                </button>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  );
}
