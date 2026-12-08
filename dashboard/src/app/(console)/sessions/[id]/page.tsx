"use client";

import { useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import useSWR from "swr";
import { ArrowLeft, ShieldCheck } from "lucide-react";
import { Badge, recommendationVariant, statusVariant } from "@/components/ui/Badge";
import { ScoreRing } from "@/components/ui/ScoreRing";
import { formatDate } from "@/lib/utils";
import {
  evaluate,
  getModelRuntime,
  getSession,
  listSessionEvents,
  reviewSession,
  type EvaluationData,
  type SignalEvent,
} from "@/lib/api";
import { useProjectScope } from "@/components/project/ProjectScope";

export default function SessionDetailPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);
  const { organizationId } = useProjectScope();
  const scopeKey = organizationId ?? "key-bound";

  const { data: session } = useSWR(["session", scopeKey, id], () => getSession(id));
  const modules = modulesForSession(session?.type, session?.modules);
  const live = session?.status === "active";
  const { data: ev, isLoading, error } = useSWR(
    ["evaluate", scopeKey, id, modules.join(",")],
    () => evaluate(id, modules),
    { refreshInterval: live ? 4000 : 0 }
  );
  const { data: timeline } = useSWR(
    ["session-events", scopeKey, id],
    () => listSessionEvents(id),
    { refreshInterval: live ? 4000 : 0 }
  );
  const { data: runtime } = useSWR("session-ml-runtime", getModelRuntime, {
    refreshInterval: live ? 8000 : 30000,
  });

  const humanPct = Math.round((ev?.human_probability ?? 0) * 100);
  const deepfakeImpl = ev?.modules?.deepfake?.implementation;
  const mlDown = runtime?.ml !== "up";
  const heuristicFallback =
    deepfakeImpl === "heuristic_fallback" ||
    (ev?.field_provenance ?? []).some(
      (p) =>
        (p.field === "deepfake_risk" || p.field === "modules.deepfake") &&
        p.source === "heuristic_fallback"
    );
  const mixedMedia = deepfakeImpl === "mixed";
  const onboardRisk = mapOnboardRisk(ev?.recommendation);
  const [reviewNote, setReviewNote] = useState<string | null>(null);

  async function label(next: "false_positive" | "confirmed") {
    setReviewNote(null);
    try {
      await reviewSession(id, next);
      setReviewNote(next === "confirmed" ? "Marked confirmed." : "Marked false positive.");
    } catch (e) {
      setReviewNote(e instanceof Error ? e.message : "Review failed");
    }
  }

  return (
    <div className="space-y-6 max-w-5xl">
      <div className="flex items-center justify-between gap-4">
        <div>
          <Link href="/sessions" className="text-xs text-muted hover:text-foreground inline-flex items-center gap-1 mb-2">
            <ArrowLeft className="w-3 h-3" /> Sessions
          </Link>
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="page-title">
              {ev ? decisionTitle(ev.recommendation) : "Session"}
            </h1>
            {ev && (
              <Badge variant={recommendationVariant(ev.recommendation)}>
                {ev.recommendation}
              </Badge>
            )}
            {ev && onboardRisk && (
              <Badge variant={onboardRisk === "high" ? "red" : onboardRisk === "medium" ? "yellow" : "green"}>
                onboard risk {onboardRisk}
              </Badge>
            )}
          </div>
          <p className="page-subtitle font-mono truncate" title={id}>{id}</p>
          <p className="text-sm text-muted mt-1">
            {session ? (
              <>
                {session.type} · {session.status}
                {session.created_at ? ` · ${formatDate(session.created_at)}` : null}
                {ev ? ` · session signal ${humanPct}%` : null}
                {ev ? ` · ${actionHint(ev.recommendation)}` : null}
              </>
            ) : (
              "Session signals and policy outcome"
            )}
          </p>
          <div className="mt-3 flex flex-wrap items-center gap-2">
            <button type="button" className="btn-secondary text-xs" onClick={() => label("confirmed")}>
              Confirm decision
            </button>
            <button type="button" className="btn-secondary text-xs" onClick={() => label("false_positive")}>
              False positive
            </button>
            <button
              type="button"
              className="btn-ghost text-xs"
              onClick={() => downloadReport(id, session, ev, timeline?.events ?? [])}
            >
              Download case report
            </button>
            {reviewNote && <span className="text-xs text-muted">{reviewNote}</span>}
          </div>
        </div>
      </div>

      {error && (
        <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
          {error instanceof Error ? error.message : "Evaluate failed"}
        </p>
      )}

      {(mlDown || heuristicFallback || mixedMedia) && (
        <div
          className={`text-sm rounded-lg px-3 py-2 border ${
            mlDown || heuristicFallback
              ? "text-red-300 bg-red-950/40 border-red-900/50"
              : "text-amber-200 bg-amber-950/30 border-amber-900/40"
          }`}
        >
          {mlDown
            ? "ML service is down or unreachable. Media scores may be missing or heuristic — do not demo as production detection."
            : null}
          {!mlDown && heuristicFallback
            ? "Deepfake implementation is heuristic_fallback — ONNX did not score this session’s media. Fix models / ML before a partner demo."
            : null}
          {!mlDown && !heuristicFallback && mixedMedia
            ? "Deepfake implementation is mixed (ONNX plus heuristic cues). Treat confidence accordingly."
            : null}
          {deepfakeImpl ? (
            <span className="block mt-1 font-mono text-xs opacity-80">
              modules.deepfake.implementation = {deepfakeImpl}
            </span>
          ) : null}
        </div>
      )}

      {isLoading && !ev ? (
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="card h-28 animate-pulse" />
          ))}
        </div>
      ) : ev ? (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="card p-5 flex items-center gap-4">
              <ScoreRing score={humanPct} size={72} type="trust" label="signal" />
              <div>
                <p className="text-xs text-muted uppercase tracking-wider">Session signal</p>
                <p className="text-2xl font-semibold text-foreground">{humanPct}%</p>
                <p className="text-[11px] text-muted mt-1">
                  confidence indicator {Math.round((ev.confidence ?? 0) * 100)}%
                </p>
              </div>
            </div>
            <div className="card p-5">
              <p className="text-xs text-muted uppercase tracking-wider mb-1">Deepfake risk</p>
              <p className="text-2xl font-semibold text-foreground">
                {Math.round((ev.deepfake_risk ?? 0) * 100)}%
              </p>
              <p className="text-[11px] text-muted mt-1">
                {ev.modules?.deepfake?.status ?? "—"}
                {deepfakeImpl ? ` · ${deepfakeImpl}` : ""}
              </p>
            </div>
            <div className="card p-5">
              <p className="text-xs text-muted uppercase tracking-wider mb-1">
                {session?.type === "agent"
                  ? "Agent behavior risk"
                  : session?.type === "user_verification" || session?.type === "transaction"
                    ? "Bot signal"
                    : "Integrity"}
              </p>
              <p className="text-2xl font-semibold text-foreground">
                {session?.type === "agent"
                  ? Math.round(ev.modules?.agent?.behavior_risk ?? 0)
                  : session?.type === "user_verification" || session?.type === "transaction"
                    ? `${Math.round((ev.modules?.bot?.bot_probability ?? 0) * 100)}%`
                    : Math.round(ev.integrity_score ?? 0)}
              </p>
            </div>
          </div>

          <p role="note" className="text-xs text-muted">
            Scores reflect available signals and model or rule outputs. Percentages are not calibrated
            probabilities unless validated for your use case, and do not prove identity or personhood.
          </p>

          <div className="card p-5">
            <div className="flex items-center gap-2 mb-3">
              <ShieldCheck className="w-4 h-4 text-foreground" />
              <h2 className="text-sm font-medium text-foreground">Reasons</h2>
            </div>
            {(ev.reasons ?? []).length === 0 ? (
              <p className="text-xs text-muted">No findings yet. They appear after the API evaluates this session.</p>
            ) : (
              <>
                <ul className="space-y-1">
                  {plainReasons(ev.reasons ?? []).map((line) => (
                    <li key={line} className="text-sm text-foreground">{line}</li>
                  ))}
                </ul>
                <ul className="mt-3 flex flex-wrap gap-1.5">
                  {(ev.reasons ?? []).map((r) => (
                    <li key={r}>
                      <Badge variant="gray">{r}</Badge>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            {moduleCards(ev.modules, timeline?.events ?? [], session?.type).map((card) => (
              <ModuleCard key={card.title} title={card.title} lines={card.lines} warn={card.warn} />
            ))}
          </div>

          {(ev.field_provenance ?? []).length > 0 && (
            <div className="card p-5">
              <h2 className="text-sm font-medium text-foreground mb-3">Score provenance</h2>
              <ul className="space-y-2">
                {(ev.field_provenance ?? []).map((p) => (
                  <li key={`${p.field}-${p.source}`} className="text-xs text-muted">
                    <span className="font-mono text-foreground">{p.field}</span>
                    {" · "}
                    <Badge
                      variant={
                        p.source === "heuristic_fallback" || p.source === "heuristic"
                          ? "yellow"
                          : "gray"
                      }
                    >
                      {p.source}
                    </Badge>
                    {p.note ? <span className="block mt-0.5">{p.note}</span> : null}
                  </li>
                ))}
              </ul>
            </div>
          )}

          {(ev.explanation ?? []).length > 0 && (
            <div className="card p-5">
              <h2 className="text-sm font-medium text-foreground mb-3">Explanation</h2>
              <ul className="space-y-1">
                {(ev.explanation ?? []).slice(0, 8).map((line) => (
                  <li key={line} className="text-sm text-muted">
                    {line}
                  </li>
                ))}
              </ul>
            </div>
          )}

          <div className="card p-5">
            <h2 className="text-sm font-medium text-foreground mb-3">Timeline</h2>
            {(timeline?.events ?? []).length === 0 ? (
              <p className="text-xs text-muted">No events stored for this session yet.</p>
            ) : (
              <ul className="space-y-2">
                {(timeline?.events ?? []).map((item) => (
                  <li key={item.id} className="text-xs text-muted flex gap-3">
                    <span className="shrink-0">{formatDate(item.timestamp)}</span>
                    <span className="font-mono text-foreground">{item.type}</span>
                    <span>{item.summary}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div className="card p-5">
              <p className="text-xs text-muted mb-2">Trust (secondary)</p>
              <div className="flex items-center gap-3">
                <ScoreRing score={ev.trust_score.trust_score} size={48} type="trust" />
                <Badge variant={statusVariant(ev.trust_score.status)}>{ev.trust_score.status}</Badge>
              </div>
            </div>
            <div className="card p-5">
              <p className="text-xs text-muted mb-2">Risk (secondary)</p>
              <div className="flex items-center gap-3">
                <ScoreRing score={ev.risk_score.risk_score} size={48} type="risk" />
                <Badge variant={statusVariant(ev.risk_score.level)}>{ev.risk_score.level}</Badge>
              </div>
            </div>
          </div>
        </>
      ) : null}
    </div>
  );
}

const REASON_COPY: Record<string, string> = {
  agent_swarm: "Several agents hit the same flow in a short window.",
  agent_page_action: "The page was used without a person moving.",
  no_interaction_signals: "No mouse or typing events were available.",
  scripted_login: "The login looked scripted.",
  insufficient_signals: "There were not enough events to be sure.",
  low_signal_volume: "Only a few events were recorded.",
  no_face_verification: "The face was not verified.",
  heuristic_media_estimate: "The media score used a fallback estimate.",
  ml_unavailable_or_unscored: "ONNX did not score this session’s media.",
  ml_deepfake_unavailable: "Deepfake ML head failed for this window.",
  ml_voice_unavailable: "Voice ML head failed for this window.",
  ml_liveness_unavailable: "Liveness ML head failed for this window.",
  calibrated_tabular_v0: "Behavior used a supervised v0 tabular model; performance is not validated for every use case.",
  automation_environment: "The browser looked automated.",
  automation_framework_detected: "An automation framework was present.",
  straight_line_path: "The pointer moved in a straight line.",
  watcher_error: "The live watcher hit an error — not a deepfake decision.",
};

function decisionTitle(recommendation: string): string {
  switch (recommendation) {
    case "block":
      return "Blocked";
    case "review":
      return "Needs review";
    case "verify":
      return "Needs a closer look";
    case "restrict":
      return "Restricted";
    case "allow":
      return "Allowed";
    case "monitor":
      return "Monitoring";
    default:
      return "Session";
  }
}

function mapOnboardRisk(recommendation?: string): "low" | "medium" | "high" | null {
  if (!recommendation) return null;
  switch (recommendation) {
    case "allow":
    case "monitor":
      return "low";
    case "verify":
    case "review":
      return "medium";
    case "restrict":
    case "block":
      return "high";
    default:
      return "medium";
  }
}

function actionHint(recommendation: string): string {
  switch (recommendation) {
    case "allow":
    case "monitor":
      return "continue onboard";
    case "verify":
    case "review":
      return "escalate / secondary check";
    case "restrict":
    case "block":
      return "stop or escalate";
    default:
      return "review manually";
  }
}

function plainReasons(reasons: string[]): string[] {
  const lines: string[] = [];
  for (const reason of reasons) {
    const known = REASON_COPY[reason];
    const violation = reason.startsWith("permission_violation")
      ? "A permission was exceeded."
      : known;
    if (violation && !lines.includes(violation)) lines.push(violation);
  }
  if (lines.length === 0 && reasons.length > 0) {
    lines.push("The check raised a finding. The codes are below.");
  }
  return lines;
}

const DEFAULT_MODULES = ["interview", "deepfake", "bot"];

function modulesForSession(type?: string, modules?: string[]): string[] {
  if (modules && modules.length > 0) return modules;
  switch (type) {
    case "transaction":
      return ["fraud", "bot", "anomaly"];
    case "agent":
      return ["agent", "bot", "spam"];
    case "authentication":
      return ["interview", "bot", "deepfake"];
    default:
      return DEFAULT_MODULES;
  }
}

function moduleCards(
  modules: EvaluationModules | undefined,
  events: SignalEvent[],
  sessionType?: string
): { title: string; lines: string[]; warn?: boolean }[] {
  if (!modules) return [];
  const cards: { title: string; lines: string[]; warn?: boolean }[] = [];
  // Keep interview visible for user_verification (Dossiers Onboard video step).
  const hideInterview = sessionType === "transaction" || sessionType === "agent";
  if (modules.interview && !hideInterview) {
    cards.push({
      title: "Interview",
      lines: [
        `integrity ${modules.interview.integrity_score ?? "—"}`,
        `identity ${modules.interview.identity_consistency ?? "—"}`,
        `AI assist ${modules.interview.ai_assistance_probability ?? "—"}`,
      ],
    });
  }
  const faceFrames = events.filter((e) => e.type === "face_frame").length;
  const voiceWindows = events.filter((e) => e.type === "voice_liveness" || e.type === "voice_clone_risk").length;
  if (modules.deepfake) {
    const impl = modules.deepfake.implementation ?? "—";
    cards.push({
      title: "Deepfake",
      warn: impl === "heuristic_fallback" || impl === "mixed",
      lines: [
        `implementation ${impl}`,
        `deepfake score ${modules.deepfake.deepfake_probability ?? "—"}`,
        `voice clone ${modules.deepfake.voice_clone_risk ?? "—"}`,
        `liveness ${modules.deepfake.liveness_passed == null ? "—" : modules.deepfake.liveness_passed ? "passed" : "failed"}`,
        `face match ${modules.deepfake.face_match ?? "—"}`,
        `face frames scored ${faceFrames}`,
        `voice windows scored ${voiceWindows}`,
        `replay ${modules.deepfake.replay_risk ?? "—"}`,
        `temporal ${modules.deepfake.temporal_risk ?? "—"}`,
        `lip sync ${modules.deepfake.lip_sync_risk ?? "—"}`,
        `av sync ${modules.deepfake.av_sync_risk ?? "—"}`,
      ],
    });
  }
  if (modules.bot) {
    cards.push({
      title: "Bot",
      lines: [
        `bot score ${modules.bot.bot_probability ?? "—"}`,
        modules.bot.is_bot ? "classified bot" : "not classified bot",
        (modules.bot.signals ?? []).slice(0, 4).join(", ") || "no signals",
      ],
    });
  }
  if (modules.fraud) {
    cards.push({
      title: "Fraud",
      lines: [
        `fraud score ${modules.fraud.fraud_probability ?? "—"}`,
        `risk ${modules.fraud.risk_score ?? "—"}`,
        (modules.fraud.factors ?? []).slice(0, 3).join(", ") || "no factors",
      ],
    });
  }
  if (modules.anomaly) {
    cards.push({
      title: "Anomaly",
      lines: [
        `score ${modules.anomaly.anomaly_score ?? "—"}`,
        modules.anomaly.is_anomaly ? "anomaly" : "within baseline",
        (modules.anomaly.deviations ?? []).slice(0, 3).join(", ") || "no deviations",
      ],
    });
  }
  if (modules.spam) {
    cards.push({
      title: "Spam",
      lines: [
        `spam score ${modules.spam.spam_probability ?? "—"}`,
        `action ${modules.spam.action ?? "—"}`,
        modules.spam.is_spam ? "classified spam" : "not classified spam",
      ],
    });
  }
  if (modules.agent) {
    cards.push({
      title: "Agent",
      warn: modules.agent.implementation === "heuristic",
      lines: [
        `implementation ${modules.agent.implementation ?? "heuristic"}`,
        modules.agent.is_authorized ? "authorized" : "not authorized",
        `behavior risk ${modules.agent.behavior_risk ?? "—"}`,
        (modules.agent.permission_violations ?? []).join(", ") || "no permission violations",
        (modules.agent.signals ?? []).slice(0, 4).join(", ") || "no signals",
      ],
    });
  }
  return cards;
}

type EvaluationModules = NonNullable<import("@/lib/api").EvaluationData["modules"]>;

function downloadReport(
  id: string,
  session: { type?: string; metadata?: Record<string, unknown> } | undefined,
  ev: EvaluationData | undefined,
  events: SignalEvent[]
) {
  const counts: Record<string, number> = {};
  for (const item of events) counts[item.type] = (counts[item.type] ?? 0) + 1;
  const voice = events.filter((e) => e.type === "voice_liveness" || e.type === "voice_clone_risk");
  const report = {
    session_id: id,
    type: session?.type,
    recommendation: ev?.recommendation,
    onboard_risk: mapOnboardRisk(ev?.recommendation),
    reasons: ev?.reasons ?? [],
    explanation: ev?.explanation ?? [],
    field_provenance: ev?.field_provenance ?? [],
    modules: ev?.modules ?? {},
    deepfake_implementation: ev?.modules?.deepfake?.implementation ?? null,
    event_counts: counts,
    voice_windows: voice.length,
    max_voice_clone: ev?.modules?.deepfake?.voice_clone_risk ?? null,
    face_frames: events.filter((e) => e.type === "face_frame").length,
    review_label: session?.metadata?.review_label ?? null,
  };
  const blob = new Blob([JSON.stringify(report, null, 2)], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `${id}-case-report.json`;
  a.click();
  URL.revokeObjectURL(url);
}

function ModuleCard({
  title,
  lines,
  warn,
}: {
  title: string;
  lines: string[];
  warn?: boolean;
}) {
  return (
    <div className={`card p-4 ${warn ? "border-amber-800/60" : ""}`}>
      <h3 className="text-sm font-medium text-foreground mb-2 flex items-center gap-2">
        {title}
        {warn ? <Badge variant="yellow">check impl</Badge> : null}
      </h3>
      <ul className="space-y-1">
        {lines.map((l) => (
          <li key={l} className="text-xs text-muted font-mono">
            {l}
          </li>
        ))}
      </ul>
    </div>
  );
}
