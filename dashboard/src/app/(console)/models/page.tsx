"use client";

import useSWR from "swr";
import { Brain, Activity, Circle } from "lucide-react";
import { Badge, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listModels, getModelMetrics } from "@/lib/api";

function MetricBar({ value, max = 1 }: { value: number; max?: number }) {
  const pct = Math.min(100, (value / max) * 100);
  const color =
    pct >= 90 ? "bg-emerald-500" : pct >= 75 ? "bg-amber-500" : "bg-red-500";
  return (
    <div className="flex items-center gap-2">
      <div className="flex-1 h-1.5 bg-surface-2 rounded-full overflow-hidden">
        <div
          className={`h-full rounded-full transition-all ${color}`}
          style={{ width: `${pct}%` }}
        />
      </div>
      <span className="text-xs text-foreground w-10 text-right">
        {(value * 100).toFixed(1)}%
      </span>
    </div>
  );
}

export default function ModelsPage() {
  const { data, error, isLoading } = useSWR("models", listModels, {
    refreshInterval: 30000,
  });
  const { data: metrics } = useSWR("model-metrics", getModelMetrics, {
    refreshInterval: 30000,
  });

  const models = data?.models ?? [];
  const metricEntries = Object.entries(
    (metrics?.models ?? {}) as Record<string, Record<string, unknown>>
  ).filter(([, m]) => typeof m.f1_score === "number");

  return (
    <div className="space-y-6 max-w-5xl">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold text-foreground">ML Models</h1>
          <p className="text-sm text-muted mt-0.5">
            Model registry from Postgres · live inference service status
          </p>
        </div>
        {data && (
          <div
            className={`flex items-center gap-2 text-xs px-3 py-1.5 rounded-md border ${
              data.ml_service_online
                ? "border-border bg-surface-2 text-foreground"
                : "border-border bg-surface-2 text-danger"
            }`}
          >
            <Circle
              className={`w-2 h-2 fill-current ${
                data.ml_service_online ? "text-success" : "text-danger"
              }`}
            />
            ML service {data.ml_service_online ? "online" : "offline"}
          </div>
        )}
      </div>

      {error && (
        <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
          {error instanceof Error ? error.message : "Failed to load models"}
        </p>
      )}

      {metricEntries.length > 0 ? (
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          {metricEntries.map(([name, m]) => (
            <div key={name} className="card p-4">
              <p className="text-xs text-muted mb-2 capitalize">
                {name.replace(/_/g, " ")}
              </p>
              <p className="text-lg font-bold text-foreground mb-1">
                {`${((m.f1_score as number) * 100).toFixed(1)}%`}
              </p>
              <p className="text-[10px] text-muted">
                F1 Score · {String(m.version ?? "—")}
              </p>
            </div>
          ))}
        </div>
      ) : (
        !isLoading && (
          <div className="card px-5 py-3 text-xs text-muted">
            No evaluated metrics yet. Registered models use heuristic scorers in
            the ML service until trained artifacts are promoted.
          </div>
        )
      )}

      {isLoading ? (
        Array.from({ length: 3 }).map((_, i) => (
          <div key={i} className="card h-40 animate-pulse" />
        ))
      ) : models.length === 0 ? (
        <div className="card">
          <EmptyState
            icon={Brain}
            title="No models registered"
            description="The model registry is empty. Restart the API to seed default detectors, or register models via the API."
          />
        </div>
      ) : (
        models.map((model) => (
          <div key={model.model_name} className="card overflow-hidden">
            <div className="px-5 py-4 border-b border-border flex items-center gap-3">
              <div className="p-2 rounded-md border border-border bg-surface-2">
                <Brain className="w-4 h-4 text-foreground" />
              </div>
              <div>
                <h2 className="text-sm font-medium text-foreground capitalize">
                  {model.model_name.replace(/_/g, " ")}
                </h2>
                <p className="text-xs text-muted">
                  {model.versions.length} version
                  {model.versions.length !== 1 ? "s" : ""}
                </p>
              </div>
            </div>

            <div className="divide-y divide-border">
              {model.versions.map((v) => (
                <div key={v.version} className="px-5 py-4">
                  <div className="flex items-start justify-between gap-4 mb-3">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm font-mono font-medium text-foreground">
                        {v.version}
                      </span>
                      <Badge variant={statusVariant(v.status)}>{v.status}</Badge>
                      {v.implementation && (
                        <span className="badge badge-gray">
                          {v.implementation === "heuristic" ||
                          (v.version || "").startsWith("heuristic-")
                            ? "heuristic / research — not production ML"
                            : v.implementation === "forensics"
                              ? "forensics (not a trained CNN)"
                              : v.implementation === "onnx-uncalibrated"
                                ? "uncalibrated OSS ONNX — not production ML"
                                : v.implementation}
                        </span>
                      )}
                      {v.traffic_weight > 0 && (
                        <span className="text-xs text-muted flex items-center gap-1">
                          <Activity className="w-3 h-3" />
                          {v.traffic_weight}% traffic
                        </span>
                      )}
                    </div>
                    <span className="text-xs text-muted shrink-0">
                      {v.deployed_at
                        ? `Deployed ${formatDate(v.deployed_at)}`
                        : `Created ${formatDate(v.created_at)}`}
                    </span>
                  </div>

                  {v.f1_score != null ? (
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-x-8 gap-y-3">
                      {[
                        { label: "Precision", value: v.precision_score ?? 0 },
                        { label: "Recall", value: v.recall_score ?? 0 },
                        { label: "F1 Score", value: v.f1_score },
                        { label: "AUC-ROC", value: v.auc_roc ?? 0 },
                      ].map((m) => (
                        <div key={m.label}>
                          <p className="text-[10px] text-muted mb-1">{m.label}</p>
                          <MetricBar value={m.value} />
                        </div>
                      ))}
                    </div>
                  ) : (
                    <p className="text-xs text-muted">
                      Active in ML service · metrics unavailable until evaluation
                      against a labeled dataset
                      {v.artifact_path ? ` · ${v.artifact_path}` : ""}
                    </p>
                  )}

                  {v.false_pos_rate != null && (
                    <p className="text-[11px] text-muted mt-2">
                      False positive rate:{" "}
                      <span
                        className={
                          v.false_pos_rate > 0.1
                            ? "text-amber-400"
                            : "text-emerald-400"
                        }
                      >
                        {(v.false_pos_rate * 100).toFixed(1)}%
                      </span>
                    </p>
                  )}
                </div>
              ))}
            </div>
          </div>
        ))
      )}
    </div>
  );
}
