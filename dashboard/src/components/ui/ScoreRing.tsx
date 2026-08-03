"use client";

import { cn } from "@/lib/utils";

interface ScoreRingProps {
  score: number;
  size?: number;
  strokeWidth?: number;
  label?: string;
  type?: "trust" | "risk";
  className?: string;
}

export function ScoreRing({
  score,
  size = 80,
  strokeWidth = 7,
  label,
  type = "trust",
  className,
}: ScoreRingProps) {
  const r = (size - strokeWidth) / 2;
  const circ = 2 * Math.PI * r;
  // trust: high = good; risk: low = good
  const pct = type === "trust" ? score / 100 : (100 - score) / 100;
  const dash = circ * pct;

  const color =
    type === "trust"
      ? score >= 90
        ? "#34d399"
        : score >= 70
        ? "#4ade80"
        : score >= 40
        ? "#fbbf24"
        : "#f87171"
      : score <= 20
      ? "#34d399"
      : score <= 50
      ? "#fbbf24"
      : score <= 80
      ? "#fb923c"
      : "#f87171";

  return (
    <div
      className={cn("relative inline-flex items-center justify-center", className)}
      style={{ width: size, height: size }}
    >
      <svg
        width={size}
        height={size}
        className="-rotate-90"
        style={{ overflow: "visible" }}
      >
        {/* Track */}
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke="#27272a"
          strokeWidth={strokeWidth}
        />
        {/* Progress */}
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke={color}
          strokeWidth={strokeWidth}
          strokeDasharray={`${dash} ${circ}`}
          strokeLinecap="round"
          style={{ transition: "stroke-dasharray 0.6s ease" }}
        />
      </svg>
      <div className="absolute flex flex-col items-center leading-none">
        <span className="text-lg font-bold text-white">{Math.round(score)}</span>
        {label && (
          <span className="text-[9px] text-zinc-500 uppercase tracking-wider mt-0.5">
            {label}
          </span>
        )}
      </div>
    </div>
  );
}
