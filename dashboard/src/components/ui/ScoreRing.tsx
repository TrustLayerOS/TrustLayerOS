"use client";

import { cn } from "@/lib/utils";
import { useChartTheme } from "@/lib/chartTheme";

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
  const theme = useChartTheme();
  const r = (size - strokeWidth) / 2;
  const circ = 2 * Math.PI * r;
  const pct = type === "trust" ? score / 100 : (100 - score) / 100;
  const dash = circ * pct;

  const color =
    type === "trust"
      ? score >= 70
        ? theme.primary
        : score >= 40
          ? "#a3a3a3"
          : "#737373"
      : score <= 30
        ? theme.primary
        : score <= 60
          ? "#a3a3a3"
          : "#525252";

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
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          fill="none"
          stroke={theme.track}
          strokeWidth={strokeWidth}
        />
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
        <span className="text-lg font-semibold text-foreground">
          {Math.round(score)}
        </span>
        {label && (
          <span className="mt-0.5 text-[9px] uppercase tracking-wider text-muted">
            {label}
          </span>
        )}
      </div>
    </div>
  );
}
