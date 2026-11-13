"use client";

import { useState } from "react";
import useSWR from "swr";
import { Brain, Activity, Circle } from "lucide-react";
import { Badge, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { useVisiblePoll } from "@/lib/live";
import {
  listModels,
  getModelMetrics,
  getModelRuntime,
  shadowModelVersion,
  rollbackModelVersion,
  type ModelVersion,
} from "@/lib/api";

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

function displayStatus(name: string, v: ModelVersion, reviewReady: boolean): string {
  // Hard UI rule: never show production without a calibration note + samples.
  if (
    v.status === "production" &&
    (!v.calibration_note || !v.n_samples || v.n_samples < 50)
  ) {
    return "staging";
  }
  if (
    (name === "bot_detector" || name === "fraud_detector") &&
    v.status === "production" &&
    !reviewReady
  ) {
    return "staging";
  }
  return v.status;
}

function implLabel(v: ModelVersion): string {
  const impl = v.implementation || "";
  if (impl === "heuristic" || (v.version || "").startsWith("heuristic-")) {
    return "heuristic / research — not production ML";
  }
  if (impl === "forensics") return "forensics (not a trained CNN)";
  if (impl === "onnx-uncalibrated" || impl === "onnx") {
    return "uncalibrated OSS ONNX — not production ML";
  }
  if (impl === "calibrated_tabular") {
    return "supervised v0 / calibrated tabular";
  }
  return impl;
}

function isUncalibrated(v: ModelVersion): boolean {
  const impl = v.implementation || "";
  if (impl === "onnx-uncalibrated" || impl === "onnx" || impl === "heuristic") {
    return true;
  }
  return !v.calibration_note || !v.calibrated_on;
}

function runtimeBadge(
  name: string,
  runtime:
    | {
        ml: string;
        voice: string;
        models: {
          face: boolean;
          deepfake: boolean;
          liveness: boolean;
          voice: boolean;
          face_embed?: boolean;
          speaker?: boolean;
        };
      }
    | undefined
) {
  if (!runtime || runtime.ml !== "up") return "ML down";
  const key = name.includes("voice")
    ? runtime.voice === "loaded"
    : name.includes("liveness")
      ? runtime.models.liveness
      : name.includes("face")
        ? runtime.models.face
        : name.includes("deepfake")
          ? runtime.models.deepfake
          : false;
  if (name.includes("voice")) return runtime.voice === "loaded" ? "Loaded" : "Degraded";
  return key ? "Loaded" : "Degraded";
}

export default function ModelsPage() {
  const refresh = useVisiblePoll(5000);
  const { data, error, isLoading, mutate } = useSWR("models", listModels, {
    refreshInterval: 30000,
  });
  const { data: runtime } = useSWR("models-runtime", getModelRuntime, {
    refreshInterval: refresh,
  });
  const { data: metrics } = useSWR("model-metrics", getModelMetrics, {
    refreshInterval: 30000,
  });
  const [busy, setBusy] = useState<string | null>(null);
  const [actionErr, setActionErr] = useState<string | null>(null);

  const models = data?.models ?? [];
  const thresholds = data?.thresholds;
  const humanMap = data?.human_map;
  const metricEntries = Object.entries(
    (metrics?.models ?? {}) as Record<string, Record<string, unknown>>
  ).filter(([, m]) => typeof m.f1_score === "number");

  async function onShadow(name: string, version: string) {
    setBusy(`${name}:${version}:shadow`);
    setActionErr(null);
    try {
      await shadowModelVersion(name, version);
      await mutate();
    } catch (e) {
      setActionErr(e instanceof Error ? e.message : "Shadow failed");
    } finally {
      setBusy(null);
    }
  }

  async function onRollback(name: string, version: string) {
    setBusy(`${name}:${version}:rollback`);
    setActionErr(null);
    try {
      await rollbackModelVersion(name, version);
      await mutate();
    } catch (e) {
      setActionErr(e instanceof Error ? e.message : "Rollback failed");
    } finally {
      setBusy(null);
    }
  }

  return (
    <div className="space-y-6 max-w-5xl">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold text-foreground">ML Models</h1>
          <p className="text-sm text-muted mt-0.5">
            Weights load from the ML service directory (compose mounts ./ml/models). Restart the ML service to pick up a new file. A loaded file is not a production model.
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

      {runtime && (
        <div className="card px-5 py-3 text-xs text-muted space-y-1">
          <p className="text-foreground font-medium">Identity heads (optional)</p>
          <p>
            face_embed {runtime.models.face_embed ? "loaded" : "absent → crop-grid fallback"} · speaker{" "}
            {runtime.models.speaker ? "loaded" : "absent → spectral-speaker fallback"}
          </p>
          <p>
            Loaded ONNX media is still uncalibrated OSS until real labeled clips calibrate thresholds.
            F1 bars below may be synthetic fixture hold-out — not production ROC.
          </p>
        </div>
      )}

      {thresholds && (
        <div className="card px-5 py-4 space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <p className="text-sm font-medium text-foreground">
              Threshold table {thresholds.version}
            </p>
            {thresholds.calibrated &&
            thresholds.n_samples >= thresholds.min_samples_for_production ? (
              <Badge variant="green">
                calibrated on {thresholds.n_samples} labeled sessions (
                {thresholds.calibrated_on})
              </Badge>
            ) : (
              <Badge variant="yellow">uncalibrated</Badge>
            )}
          </div>
          <p className="text-xs text-muted">{thresholds.note}</p>
          <p className="text-xs text-muted">
            Label source {thresholds.label_source ?? "synthetic_fixtures"}. Real clips are scored
            by ml/eval/fit_real_thresholds.py only after each class has 50 files. That set is empty
            until someone adds private clips under ml/data/real.
          </p>
          <p className="text-xs text-muted">
            Bot and fraud stay off the production badge until an analyst records one confirmed
            decision and one false positive ({data?.review_gate?.confirmed ?? 0} confirmed,{" "}
            {data?.review_gate?.false_positive ?? 0} false positive).
          </p>
          {humanMap && (
            <p className="text-xs text-muted">
              human_probability map {humanMap.version}: fitted on {humanMap.n_samples}{" "}
              {humanMap.label_source ?? "synthetic_fixtures"} sessions ({humanMap.calibrated_on}),
              hold-out {humanMap.n_holdout} · accuracy {(humanMap.holdout_accuracy * 100).toFixed(0)}
              %. Not proof of personhood. A real refit runs only after ml/data/human has 50 live and
              50 not-live sessions.
            </p>
          )}
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
            <div>
              <p className="text-muted">human allow / verify</p>
              <p className="font-mono text-foreground">
                ≥{thresholds.human_allow} / &lt;{thresholds.human_verify_below}
              </p>
            </div>
            <div>
              <p className="text-muted">deepfake block</p>
              <p className="font-mono text-foreground">
                ≥{thresholds.deepfake_block}
              </p>
            </div>
            <div>
              <p className="text-muted">bot / fraud</p>
              <p className="font-mono text-foreground">
                ≥{thresholds.bot_is_bot} / ≥{thresholds.fraud_block}
              </p>
            </div>
            <div>
              <p className="text-muted">anomaly flag</p>
              <p className="font-mono text-foreground">
                ≥{thresholds.anomaly_flag}
              </p>
            </div>
          </div>
        </div>
      )}

      {error && (
        <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
          {error instanceof Error ? error.message : "Failed to load models"}
        </p>
      )}
      {actionErr && (
        <p className="text-sm text-amber-400 bg-amber-950/30 border border-amber-900/40 rounded-lg px-3 py-2">
          {actionErr}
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
                F1 · {String(m.version ?? "—")}
                {typeof m.calibrated_on === "string"
                  ? ` · ${m.calibrated_on}`
                  : ""}
              </p>
              {typeof m.calibration_note === "string" && m.calibration_note && (
                <p className="text-[10px] text-muted mt-1 line-clamp-2">
                  {m.calibration_note}
                </p>
              )}
            </div>
          ))}
        </div>
      ) : (
        !isLoading && (
          <div className="card px-5 py-3 text-xs text-muted">
            No production metrics yet. Models without a calibration note cannot
            show as production.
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
              {model.versions.map((v) => {
                const status = displayStatus(model.model_name, v, Boolean(data?.review_gate?.bot_fraud_ready));
                const uncal = isUncalibrated(v);
                return (
                  <div key={v.version} className="px-5 py-4">
                    <div className="flex items-start justify-between gap-4 mb-3">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-sm font-mono font-medium text-foreground">
                          {v.version}
                        </span>
                        <Badge variant={statusVariant(status)}>{status}</Badge>
                        <Badge variant="gray">{runtimeBadge(model.model_name, runtime)}</Badge>
                        {uncal && (
                          <Badge variant="yellow">uncalibrated</Badge>
                        )}
                        {!uncal && v.n_samples != null && v.calibrated_on && (
                          <Badge variant="green">
                            calibrated on {v.n_samples} labeled sessions (
                            {v.calibrated_on})
                          </Badge>
                        )}
                        {v.implementation && (
                          <span className="badge badge-gray">
                            {implLabel(v)}
                          </span>
                        )}
                        {v.traffic_weight > 0 && status === "production" && (
                          <span className="text-xs text-muted flex items-center gap-1">
                            <Activity className="w-3 h-3" />
                            {v.traffic_weight}% traffic
                          </span>
                        )}
                        {v.shadow_of && (
                          <span className="text-xs text-muted">
                            shadow of {v.shadow_of}
                          </span>
                        )}
                      </div>
                      <span className="text-xs text-muted shrink-0">
                        {v.deployed_at
                          ? `Deployed ${formatDate(v.deployed_at)}`
                          : `Created ${formatDate(v.created_at)}`}
                      </span>
                    </div>

                    {v.calibration_note && (
                      <p className="text-xs text-muted mb-3">
                        {v.calibration_note}
                      </p>
                    )}

                    {v.f1_score != null ? (
                      <div className="grid grid-cols-2 sm:grid-cols-4 gap-x-8 gap-y-3">
                        {[
                          { label: "Precision", value: v.precision_score ?? 0 },
                          { label: "Recall", value: v.recall_score ?? 0 },
                          { label: "F1 Score", value: v.f1_score },
                          { label: "AUC-ROC", value: v.auc_roc ?? 0 },
                        ].map((m) => (
                          <div key={m.label}>
                            <p className="text-[10px] text-muted mb-1">
                              {m.label}
                            </p>
                            <MetricBar value={m.value} />
                          </div>
                        ))}
                      </div>
                    ) : (
                      <p className="text-xs text-muted">
                        Metrics unavailable until evaluation against a labeled
                        dataset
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

                    <div className="mt-3 flex flex-wrap gap-2">
                      {status !== "shadow" && status !== "production" && (
                        <button
                          type="button"
                          className="btn-ghost text-xs px-2 py-1"
                          disabled={busy !== null}
                          onClick={() => onShadow(model.model_name, v.version)}
                        >
                          {busy === `${model.model_name}:${v.version}:shadow`
                            ? "…"
                            : "Enable shadow"}
                        </button>
                      )}
                      {status !== "production" &&
                        v.calibration_note &&
                        (v.n_samples ?? 0) >= 50 && (
                          <button
                            type="button"
                            className="btn-ghost text-xs px-2 py-1"
                            disabled={busy !== null}
                            onClick={() =>
                              onRollback(model.model_name, v.version)
                            }
                          >
                            {busy ===
                            `${model.model_name}:${v.version}:rollback`
                              ? "…"
                              : "Rollback / promote"}
                          </button>
                        )}
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        ))
      )}
    </div>
  );
}
