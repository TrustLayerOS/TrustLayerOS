"use client";

import { useState } from "react";
import Link from "next/link";
import { createSession, evaluate, sendEvent, type EvaluationData } from "@/lib/api";

type Scene = {
  id: string;
  title: string;
  detail: string;
  type: string;
  modules: string[];
  events: Array<{ type: string; data: Record<string, unknown> }>;
};

const TINY_JPEG =
  "/9j/4AAQSkZJRgABAQAAAQABAAD/2wCEAAkGBxISEhUQEhIVFhUVFRUVFRUVFRUVFRUWFxUVFRUYHSggGBolGxUVITEhJSkrLi4uFx8zODMtNygtLisBCgoKDg0OGhAQGy0lHyUtLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLf/AABEIAQABAAMBIgACEQEDEQH/xAAbAAACAgMBAAAAAAAAAAAAAAADBAECBQYAB//EAB0QAAIBAwQBAAAAAAAAAAAAAAECAAMEEQUGEiH/xAAVAQEBAAAAAAAAAAAAAAAAAAAAAf/EABQRAQAAAAAAAAAAAAAAAAAAAAD/2gAMAwEAAhEDEQA/AJVqVSlUrDdf5z7n/9k=";

function tone(sampleRate: number, seconds = 0.25): { pcm: number[]; energy: number } {
  const n = Math.floor(sampleRate * seconds);
  const pcm = new Array<number>(n);
  let sum = 0;
  for (let i = 0; i < n; i++) {
    const sample = Math.sin((2 * Math.PI * 220 * i) / sampleRate) * 0.2;
    pcm[i] = sample;
    sum += sample * sample;
  }
  return { pcm, energy: Math.sqrt(sum / n) };
}

function frameFeatures(motion: number): number[] {
  const xs = Array.from({ length: 32 }, () => 0.15);
  xs[26] = motion;
  return xs;
}

function scenes(): Scene[] {
  const voice = tone(16000);
  return [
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
      id: "agent",
      title: "Agent permission break",
      detail: "Declared agent plus a permission violation. Authorization stays false.",
      type: "agent",
      modules: ["agent", "bot", "spam"],
      events: [
        { type: "custom", data: { agent_id: "agt_demo", action: "export", page: "/admin" } },
        {
          type: "suspicious_activity",
          data: { permission_violation: "export_users", scope_exceeded: true },
        },
      ],
    },
    {
      id: "voice",
      title: "Voice window",
      detail: "PCM at 16 kHz with sample rate and energy. The ML service scores it when the voice file is loaded.",
      type: "interview",
      modules: ["deepfake", "bot"],
      events: [
        {
          type: "voice_liveness",
          data: {
            consent: true,
            audio_pcm: voice.pcm,
            sample_rate: 16000,
            audio_energy: voice.energy,
          },
        },
      ],
    },
    {
      id: "image",
      title: "Still image",
      detail: "One face frame from a built-in JPEG. No private clip required.",
      type: "interview",
      modules: ["deepfake", "bot"],
      events: [
        {
          type: "face_frame",
          data: { consent: true, image_b64: TINY_JPEG, ml_features: frameFeatures(0.05) },
        },
      ],
    },
    {
      id: "video",
      title: "Short video",
      detail: "Four face frames with changing motion, using the same fixture image.",
      type: "interview",
      modules: ["deepfake", "bot"],
      events: [0.2, 0.45, 0.7, 0.15].map((motion) => ({
        type: "face_frame",
        data: { consent: true, image_b64: TINY_JPEG, ml_features: frameFeatures(motion) },
      })),
    },
  ];
}

export default function ScenesPage() {
  const catalog = scenes();
  const [busy, setBusy] = useState<string | null>(null);
  const [rows, setRows] = useState<Record<string, { result: EvaluationData; sessionId: string } | string>>({});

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
      setRows((prev) => ({ ...prev, [scene.id]: { result, sessionId: session.id } }));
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
          Bot, agent, voice, image, and video runs against this organization. Each result links to the session.
        </p>
      </div>
      <div className="grid gap-4 md:grid-cols-2">
        {catalog.map((scene) => {
          const row = rows[scene.id];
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
              {typeof row === "string" && <p className="text-xs text-red-400">{row}</p>}
              {row && typeof row !== "string" && (
                <div className="space-y-2">
                  <Link href={`/sessions/${row.sessionId}`} className="text-xs font-mono text-foreground underline">
                    Open session {row.sessionId}
                  </Link>
                  <pre className="text-[11px] text-muted whitespace-pre-wrap">
                    {JSON.stringify(
                      {
                        recommendation: row.result.recommendation,
                        human_probability: row.result.human_probability,
                        deepfake_risk: row.result.deepfake_risk,
                        voice_clone: row.result.modules?.deepfake?.voice_clone_risk,
                        bot: row.result.modules?.bot?.bot_probability,
                        agent_authorized: row.result.modules?.agent?.is_authorized,
                        reasons: row.result.reasons?.slice(0, 4),
                      },
                      null,
                      2
                    )}
                  </pre>
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
