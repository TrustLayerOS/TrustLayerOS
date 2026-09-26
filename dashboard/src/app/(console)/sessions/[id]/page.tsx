"use client";

import { useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import useSWR from "swr";
import { ArrowLeft, ShieldCheck } from "lucide-react";
import { Badge, recommendationVariant, statusVariant } from "@/components/ui/Badge";
import { ScoreRing } from "@/components/ui/ScoreRing";
import { formatDate } from "@/lib/utils";
import { evaluate, getSession, reviewSession } from "@/lib/api";

export default function SessionDetailPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);

  const { data: session } = useSWR(["session", id], () => getSession(id));
  const modules = modulesForSession(session?.type, session?.modules);
  const { data: ev, isLoading, error } = useSWR(
    ["evaluate", id, modules.join(",")],
    () => evaluate(id, modules),
    { refreshInterval: 4000 }
  );

  const humanPct = Math.round((ev?.human_probability ?? 0) * 100);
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
          <h1 className="text-xl font-semibold text-foreground font-mono">{id}</h1>
          <div className="mt-3 flex flex-wrap items-center gap-2">
            <button type="button" className="text-xs px-3 py-1.5 rounded-md border border-border" onClick={() => label("confirmed")}>
              Confirm decision
            </button>
            <button type="button" className="text-xs px-3 py-1.5 rounded-md border border-border" onClick={() => label("false_positive")}>
              False positive
            </button>
            {reviewNote && <span className="text-xs text-muted">{reviewNote}</span>}
          </div>
          <p className="text-sm text-muted mt-0.5">
            {session ? (
              <>
                {session.type} · {session.status}
                {session.created_at ? ` · ${formatDate(session.created_at)}` : null}
              </>
            ) : (
              "Human presence check"
            )}
          </p>
        </div>
        {ev && (
          <Badge variant={recommendationVariant(ev.recommendation)}>
            {ev.recommendation}
          </Badge>
        )}
      </div>

      {error && (
        <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
          {error instanceof Error ? error.message : "Evaluate failed"}
        </p>
      )}

      {isLoading && !ev ? (
        <div className="card h-48 animate-pulse" />
      ) : ev ? (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="card p-5 flex items-center gap-4">
              <ScoreRing score={humanPct} size={72} type="trust" label="human" />
              <div>
                <p className="text-xs text-muted uppercase tracking-wider">Human probability</p>
                <p className="text-2xl font-semibold text-foreground">{humanPct}%</p>
                <p className="text-[11px] text-muted mt-1">
                  confidence {Math.round((ev.confidence ?? 0) * 100)}%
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
              </p>
            </div>
            <div className="card p-5">
              <p className="text-xs text-muted uppercase tracking-wider mb-1">Integrity</p>
              <p className="text-2xl font-semibold text-foreground">
                {Math.round(ev.integrity_score ?? 0)}
              </p>
              <p className="text-[11px] text-muted mt-1">
                {ev.modules?.interview?.recommendation ?? "—"}
              </p>
            </div>
          </div>

          <div className="card p-5">
            <div className="flex items-center gap-2 mb-3">
              <ShieldCheck className="w-4 h-4 text-foreground" />
              <h2 className="text-sm font-medium text-foreground">Reasons</h2>
            </div>
            {(ev.reasons ?? []).length === 0 ? (
              <p className="text-xs text-muted">No module reasons yet. Send liveness / frame events from the SDK.</p>
            ) : (
              <ul className="flex flex-wrap gap-1.5">
                {(ev.reasons ?? []).map((r) => (
                  <li key={r}>
                    <Badge variant="gray">{r}</Badge>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            {moduleCards(ev.modules).map((card) => (
              <ModuleCard key={card.title} title={card.title} lines={card.lines} />
            ))}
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

function moduleCards(modules: EvaluationModules | undefined): { title: string; lines: string[] }[] {
  if (!modules) return [];
  const cards: { title: string; lines: string[] }[] = [];
  if (modules.interview) {
    cards.push({
      title: "Interview",
      lines: [
        `integrity ${modules.interview.integrity_score ?? "—"}`,
        `identity ${modules.interview.identity_consistency ?? "—"}`,
        `AI assist ${modules.interview.ai_assistance_probability ?? "—"}`,
      ],
    });
  }
  if (modules.deepfake) {
    cards.push({
      title: "Deepfake",
      lines: [
        `p(deepfake) ${modules.deepfake.deepfake_probability ?? "—"}`,
        `replay ${modules.deepfake.replay_risk ?? "—"}`,
        `temporal ${modules.deepfake.temporal_risk ?? "—"}`,
        `lip-sync heuristic ${modules.deepfake.lip_sync_risk ?? "—"}`,
        `av sync ${modules.deepfake.av_sync_risk ?? "—"}`,
        `voice clone ${modules.deepfake.voice_clone_risk ?? "—"}`,
      ],
    });
  }
  if (modules.bot) {
    cards.push({
      title: "Bot",
      lines: [
        `p(human) ${modules.bot.human_probability ?? "—"}`,
        `p(bot) ${modules.bot.bot_probability ?? "—"}`,
        modules.bot.is_bot ? "classified bot" : "not classified bot",
      ],
    });
  }
  if (modules.fraud) {
    cards.push({
      title: "Fraud",
      lines: [
        `p(fraud) ${modules.fraud.fraud_probability ?? "—"}`,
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
        `p(spam) ${modules.spam.spam_probability ?? "—"}`,
        `action ${modules.spam.action ?? "—"}`,
        modules.spam.is_spam ? "classified spam" : "not classified spam",
      ],
    });
  }
  if (modules.agent) {
    cards.push({
      title: "Agent",
      lines: [
        `trust ${modules.agent.trust_score ?? "—"}`,
        `behavior risk ${modules.agent.behavior_risk ?? "—"}`,
        modules.agent.recommendation ?? "—",
      ],
    });
  }
  return cards;
}

type EvaluationModules = NonNullable<import("@/lib/api").EvaluationData["modules"]>;

function ModuleCard({ title, lines }: { title: string; lines: string[] }) {
  return (
    <div className="card p-4">
      <h3 className="text-sm font-medium text-foreground mb-2">{title}</h3>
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
