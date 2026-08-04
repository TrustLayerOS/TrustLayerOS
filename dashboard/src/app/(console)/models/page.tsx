"use client";

import useSWR from "swr";
import { Brain, Activity } from "lucide-react";
import { Badge, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listModels, getModelMetrics } from "@/lib/api";

function MetricBar({ value, max = 1 }: { value: number; max?: number }) {
  const pct = Math.min(100, (value / max) * 100);
  const color =
    pct >= 90 ? "bg-emerald-500" :
    pct >= 75 ? "bg-amber-500" : "bg-red-500";
  return (
    <div className="flex items-center gap-2">
      <div className="flex-1 h-1.5 bg-zinc-800 rounded-full overflow-hidden">
        <div className={`h-full rounded-full transition-all ${color}`} style={{ width: `${pct}%` }} />
      </div>
      <span className="text-xs text-zinc-300 w-10 text-right">{(value * 100).toFixed(1)}%</span>
    </div>
  );
}

export default function ModelsPage() {
  const { data: models, isLoading } = useSWR("models", listModels, { refreshInterval: 30000 });
  const { data: metrics } = useSWR("model-metrics", getModelMetrics, { refreshInterval: 30000 });

  return (
    <div className="space-y-6 max-w-5xl">
      <div>
        <h1 className="text-xl font-semibold text-white">ML Models</h1>
        <p className="text-sm text-zinc-500 mt-0.5">
          Model registry, performance metrics, and canary deployments
        </p>
      </div>

      {/* Summary metrics */}
      {metrics && (
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          {Object.entries(metrics.models as Record<string, Record<string, number>>).map(([name, m]) => (
            <div key={name} className="card p-4">
              <p className="text-xs text-zinc-500 mb-2 capitalize">{name.replace("_", " ")}</p>
              <p className="text-lg font-bold text-white mb-1">
                {m.f1_score != null ? `${(m.f1_score * 100).toFixed(1)}%` : "—"}
              </p>
              <p className="text-[10px] text-zinc-600">F1 Score · {m.version as string}</p>
            </div>
          ))}
        </div>
      )}

      {/* Per-model cards */}
      {isLoading ? (
        Array.from({ length: 3 }).map((_, i) => (
          <div key={i} className="card h-40 animate-pulse" />
        ))
      ) : (models ?? []).length === 0 ? (
        <div className="card">
          <EmptyState icon={Brain} title="No models registered" description="Register ML models to see them here." />
        </div>
      ) : (
        (models ?? []).map((model) => (
          <div key={model.model_name} className="card overflow-hidden">
            <div className="px-5 py-4 border-b border-zinc-800 flex items-center gap-3">
              <div className="p-2 rounded-lg bg-brand-500/10">
                <Brain className="w-4 h-4 text-brand-400" />
              </div>
              <div>
                <h2 className="text-sm font-medium text-white capitalize">
                  {model.model_name.replace(/_/g, " ")}
                </h2>
                <p className="text-xs text-zinc-500">{model.versions.length} version{model.versions.length !== 1 ? "s" : ""}</p>
              </div>
            </div>

            <div className="divide-y divide-zinc-800">
              {model.versions.map((v) => (
                <div key={v.version} className="px-5 py-4">
                  <div className="flex items-start justify-between gap-4 mb-3">
                    <div className="flex items-center gap-2">
                      <span className="text-sm font-mono font-medium text-white">{v.version}</span>
                      <Badge variant={statusVariant(v.status)}>{v.status}</Badge>
                      {v.traffic_weight > 0 && (
                        <span className="text-xs text-zinc-500 flex items-center gap-1">
                          <Activity className="w-3 h-3" />
                          {v.traffic_weight}% traffic
                        </span>
                      )}
                    </div>
                    <span className="text-xs text-zinc-600 shrink-0">
                      {v.deployed_at ? `Deployed ${formatDate(v.deployed_at)}` : `Created ${formatDate(v.created_at)}`}
                    </span>
                  </div>

                  {v.f1_score != null && (
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-x-8 gap-y-3">
                      {[
                        { label: "Precision", value: v.precision_score ?? 0 },
                        { label: "Recall",    value: v.recall_score ?? 0 },
                        { label: "F1 Score",  value: v.f1_score },
                        { label: "AUC-ROC",   value: v.auc_roc ?? 0 },
                      ].map((m) => (
                        <div key={m.label}>
                          <p className="text-[10px] text-zinc-600 mb-1">{m.label}</p>
                          <MetricBar value={m.value} />
                        </div>
                      ))}
                    </div>
                  )}

                  {v.false_pos_rate != null && (
                    <p className="text-[11px] text-zinc-600 mt-2">
                      False positive rate:{" "}
                      <span className={v.false_pos_rate > 0.1 ? "text-amber-400" : "text-emerald-400"}>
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
