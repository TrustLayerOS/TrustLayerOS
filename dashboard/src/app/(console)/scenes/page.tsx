"use client";

import { useState } from "react";
import { createSession, evaluate, sendEvent, type EvaluationData } from "@/lib/api";

type Scene = {
  id: string;
  title: string;
  detail: string;
  type: string;
  modules: string[];
  events: Array<{ type: string; data: Record<string, unknown> }>;
};

const SCENES: Scene[] = [
  {
    id: "live",
    title: "Live person",
    detail: "Varied mouse and typing. No automation bits.",
    type: "interview",
    modules: ["interview", "deepfake", "bot"],
    events: [
      { type: "mouse_activity", data: { velocity_variance: 0.32, robotic: false, straight_line_ratio: 0.3 } },
      { type: "typing_pattern", data: { cadence_variance: 0.18, automated: false } },
    ],
  },
  {
    id: "replay",
    title: "Screen replay",
    detail: "Liveness failed, with a frozen temporal feature.",
    type: "interview",
    modules: ["interview", "deepfake", "bot"],
    events: [
      { type: "liveness_challenge_failed", data: { challenge: "blink" } },
      { type: "face_frame", data: { ml_features: emptyTemporal(), virtual_camera: false } },
    ],
  },
  {
    id: "bot",
    title: "Automation bot",
    detail: "WebDriver bit and a straight mouse path.",
    type: "user_verification",
    modules: ["bot"],
    events: [
      { type: "suspicious_activity", data: { automation_framework: true, webdriver: true } },
      { type: "mouse_activity", data: { velocity_variance: 0.01, robotic: true, straight_line_ratio: 0.98 } },
    ],
  },
  {
    id: "voice",
    title: "Voice without the model",
    detail: "Audio features only. The voice head stays heuristic until Wav2Vec2 is on disk.",
    type: "interview",
    modules: ["deepfake", "bot"],
    events: [
      { type: "voice_liveness", data: { ml_features: [0.1, 0.4, 0.8, 0.7, 0.2, 0.1, 0.05, 0.9] } },
    ],
  },
];

function emptyTemporal(): number[] {
  const xs = Array.from({ length: 32 }, () => 0.2);
  xs[26] = 0;
  return xs;
}

export default function ScenesPage() {
  const [busy, setBusy] = useState<string | null>(null);
  const [rows, setRows] = useState<Record<string, EvaluationData | string>>({});

  async function run(scene: Scene) {
    setBusy(scene.id);
    try {
      const session = await createSession({
        type: scene.type,
        modules: scene.modules,
        metadata: { scene: scene.id },
      });
      for (const ev of scene.events) {
        await sendEvent(session.id, ev.type, ev.data);
      }
      const result = await evaluate(session.id, scene.modules);
      setRows((prev) => ({ ...prev, [scene.id]: result }));
    } catch (e) {
      setRows((prev) => ({ ...prev, [scene.id]: e instanceof Error ? e.message : "failed" }));
    } finally {
      setBusy(null);
    }
  }

  return (
    <div className="space-y-6 max-w-5xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Scenes</h1>
        <p className="text-sm text-muted mt-0.5">
          Four outcomes replayed through the API. This page does not call the ML demo.
        </p>
      </div>
      <div className="grid gap-4 md:grid-cols-2">
        {SCENES.map((scene) => {
          const result = rows[scene.id];
          return (
            <div key={scene.id} className="card p-4 space-y-3">
              <div>
                <h2 className="text-sm font-medium text-foreground">{scene.title}</h2>
                <p className="text-xs text-muted mt-1">{scene.detail}</p>
              </div>
              <button
                type="button"
                className="text-xs px-3 py-1.5 rounded-md border border-border"
                disabled={busy !== null}
                onClick={() => run(scene)}
              >
                {busy === scene.id ? "Running" : "Run against API"}
              </button>
              {typeof result === "string" && <p className="text-xs text-red-400">{result}</p>}
              {result && typeof result !== "string" && (
                <pre className="text-[11px] text-muted whitespace-pre-wrap">
                  {JSON.stringify(
                    {
                      recommendation: result.recommendation,
                      human_probability: result.human_probability,
                      deepfake_risk: result.deepfake_risk,
                      bot: result.modules?.bot?.bot_probability,
                      reasons: result.reasons?.slice(0, 4),
                    },
                    null,
                    2
                  )}
                </pre>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
