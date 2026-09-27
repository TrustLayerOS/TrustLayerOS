"use client";

import { useLayoutEffect, useRef, useState } from "react";

type Bar = {
  label: string;
  value: string;
  width: string;
  tone: string;
};

type Face = {
  id: string;
  name: string;
  dot: string;
  title: string;
  body: string;
  bars: Bar[];
  cues: { text: string; tone: string }[];
};

const FACES: Face[] = [
  {
    id: "session",
    name: "Session",
    dot: "bg-gold",
    title: "What the page returns",
    body: "One recommendation for this session, with the numbers and the reasons behind it.",
    bars: [
      { label: "Human", value: "0.41", width: "41%", tone: "bg-pine" },
      { label: "Deepfake", value: "0.62", width: "62%", tone: "bg-gold" },
      { label: "Bot", value: "0.77", width: "77%", tone: "bg-risk" },
    ],
    cues: [
      { text: "replayed_trajectory", tone: "text-risk" },
      { text: "frozen_photo", tone: "text-ink-soft" },
    ],
  },
  {
    id: "bots",
    name: "Bots",
    dot: "bg-pine",
    title: "Automation on the page",
    body: "Scripted clicks, pasted answers, webdriver, and a mouse path replayed from an earlier session.",
    bars: [
      { label: "Bot", value: "0.77", width: "77%", tone: "bg-risk" },
      { label: "Human", value: "0.41", width: "41%", tone: "bg-pine" },
    ],
    cues: [
      { text: "replayed_trajectory", tone: "text-risk" },
      { text: "webdriver", tone: "text-ink-soft" },
    ],
  },
  {
    id: "deepfake",
    name: "Deepfake",
    dot: "bg-risk",
    title: "A face that is not live",
    body: "A frozen photo, a screen recording, or a virtual camera presented as the person on the call.",
    bars: [
      { label: "Deepfake", value: "0.62", width: "62%", tone: "bg-gold" },
      { label: "Human", value: "0.41", width: "41%", tone: "bg-pine" },
    ],
    cues: [
      { text: "frozen_photo", tone: "text-risk" },
      { text: "screen_replay", tone: "text-ink-soft" },
    ],
  },
  {
    id: "voice",
    name: "Voice",
    dot: "bg-gold",
    title: "A voice that does not hold",
    body: "Clone cues on a short spoken answer. The check uses the clip the page records, then stops.",
    bars: [{ label: "Clip", value: "recorded", width: "55%", tone: "bg-gold" }],
    cues: [
      { text: "short spoken answer", tone: "text-risk" },
      { text: "then the check stops", tone: "text-ink-soft" },
    ],
  },
  {
    id: "agents",
    name: "Agents",
    dot: "bg-ink",
    title: "An agent using the session",
    body: "A declared agent id is not permission. Fast actions, a permission the page did not grant, or a wider scope raise behavior risk. The check returns trust, behavior risk, and whether to monitor, restrict, or block.",
    bars: [
      { label: "Trust", value: "0.33", width: "33%", tone: "bg-pine" },
      { label: "Behavior", value: "0.71", width: "71%", tone: "bg-risk" },
    ],
    cues: [
      { text: "high_velocity_actions", tone: "text-risk" },
      { text: "scope_exceeded", tone: "text-ink-soft" },
    ],
  },
];

const FAN_TOP = 156;

export function SessionDeck() {
  const [order, setOrder] = useState(() => FACES.map((face) => face.id));
  const openRef = useRef<HTMLElement>(null);
  const [openHeight, setOpenHeight] = useState(460);
  const pile = FACES.length - 1;

  useLayoutEffect(() => {
    const el = openRef.current;
    if (!el) return;
    const measure = () => setOpenHeight(el.offsetHeight);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(el);
    return () => observer.disconnect();
  }, [order]);

  function pull(id: string) {
    setOrder((current) => {
      if (current[0] === id) return [...current.slice(1), id];
      return [id, ...current.filter((item) => item !== id)];
    });
  }

  return (
    <div>
      <div className="deck" style={{ height: FAN_TOP + openHeight }}>
        {order.map((id, slot) => {
          const face = FACES.find((item) => item.id === id);
          if (!face) return null;
          const front = slot === 0;
          const spread = slot === 0 ? 0 : slot - 1 - (pile - 1) / 2;
          return (
            <article
              key={face.id}
              ref={front ? openRef : undefined}
              className={`deck-card ${front ? "is-front scan depth-panel" : "is-back"}`}
              style={{
                top: front ? FAN_TOP : 18 + Math.abs(spread) * 8,
                left: front ? 0 : `calc(8% + ${spread * 28}px)`,
                width: front ? "100%" : "74%",
                zIndex: front ? 30 : 12 + slot,
                transform: front ? "none" : `rotate(${spread * 8}deg)`,
              }}
            >
              <button
                type="button"
                className="deck-pull"
                aria-pressed={front}
                aria-label={front ? `Put ${face.name} back in the deck` : `Pull ${face.name} to the front`}
                onClick={() => pull(face.id)}
              >
                <i className={face.dot} />
                <span>{face.name}</span>
                <span className="deck-pull-title">{face.title}</span>
              </button>
              {!front && <p className={`deck-mini ${face.cues[0]?.tone ?? ""}`}>{face.cues[0]?.text}</p>}
              {front && <FaceView face={face} />}
            </article>
          );
        })}
      </div>
      <p className="mt-3 text-xs text-ink-soft">Example session. Click a card in the pile to bring it forward.</p>
    </div>
  );
}

function FaceView({ face }: { face: Face }) {
  return (
    <div className="deck-face">
      <div className="flex justify-end border-b border-line px-5 py-2">
        <p className="flex items-center gap-2 font-mono text-xs uppercase tracking-wide text-gold">
          <span className="pulse-dot h-1.5 w-1.5 rounded-full bg-gold" />
          review
        </p>
      </div>
      <div className="px-5 pb-4 pt-4">
        <h3 className="display text-2xl font-semibold tracking-tight">{face.title}</h3>
        <p className="mt-2 text-sm leading-relaxed text-ink-soft">{face.body}</p>
        <div className="mt-4 space-y-3">
          {face.bars.map((bar, index) => (
            <div key={bar.label} className={face.id === "session" ? "signal-row" : ""} style={{ animationDelay: `${index * -2.6}s` }}>
              <div className="flex items-baseline justify-between text-sm">
                <span className="text-ink-soft">{bar.label}</span>
                <span className="font-mono tabular-nums">{bar.value}</span>
              </div>
              <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-track">
                <div className={`meter-fill h-full rounded-full ${bar.tone}`} style={{ width: bar.width }} />
              </div>
            </div>
          ))}
        </div>
      </div>
      <div className="border-t border-line px-5 py-4">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-ink-soft">Cues</p>
        {face.cues.map((cue) => (
          <p key={cue.text} className={`mt-2 font-mono text-xs ${cue.tone}`}>
            {cue.text}
          </p>
        ))}
      </div>
    </div>
  );
}
