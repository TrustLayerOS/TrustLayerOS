"use client";

import { useState } from "react";
import useSWR from "swr";
import Link from "next/link";
import { AlertTriangle, CheckCircle2, Clock } from "lucide-react";
import { Badge, severityVariant, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listAlerts, resolveAlert, type AlertData } from "@/lib/api";

const STATUS_TABS = ["", "open", "investigating", "resolved"] as const;

export default function AlertsPage() {
  const [statusTab, setStatusTab] = useState("open");
  const [resolving, setResolving] = useState<string | null>(null);

  const { data, isLoading, mutate } = useSWR(
    ["alerts", statusTab],
    () => listAlerts({ status: statusTab || undefined, limit: 100 }),
    { refreshInterval: 10000 }
  );

  async function handleResolve(alert: AlertData) {
    setResolving(alert.id);
    try {
      await resolveAlert(alert.id, { notes: "Resolved from dashboard" });
      await mutate();
    } finally {
      setResolving(null);
    }
  }

  const sevIcon = (sev: string) => {
    if (sev === "critical" || sev === "high") return "🔴";
    if (sev === "medium") return "🟡";
    return "🔵";
  };

  return (
    <div className="space-y-5 max-w-7xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Alerts</h1>
        <p className="text-sm text-muted mt-0.5">
          Trust & risk event notifications
        </p>
      </div>

      {/* Tabs */}
      <div className="flex gap-1.5">
        {STATUS_TABS.map((t) => (
          <button
            key={t || "all"}
            onClick={() => setStatusTab(t)}
            className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
              statusTab === t
                ? "bg-brand-500 text-foreground"
                : "bg-surface-2 text-muted-foreground hover:text-foreground"
            }`}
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
              <span className="text-base shrink-0 mt-0.5">{sevIcon(alert.severity)}</span>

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
                    <Link href={`/sessions/${alert.session_id}`} className="font-mono underline">
                      {alert.session_id}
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
