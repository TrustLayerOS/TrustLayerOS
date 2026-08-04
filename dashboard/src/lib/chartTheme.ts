"use client";

import { useEffect, useState } from "react";

export interface ChartTheme {
  grid: string;
  axis: string;
  tooltipBg: string;
  tooltipBorder: string;
  tooltipLabel: string;
  tooltipItem: string;
  primary: string;
  secondary: string;
  track: string;
}

function readVar(name: string, fallback: string) {
  if (typeof window === "undefined") return fallback;
  const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  return v || fallback;
}

export function getChartTheme(): ChartTheme {
  return {
    grid: readVar("--chart-grid", "#262626"),
    axis: readVar("--muted", "#737373"),
    tooltipBg: readVar("--surface", "#111111"),
    tooltipBorder: readVar("--border", "#262626"),
    tooltipLabel: readVar("--muted", "#737373"),
    tooltipItem: readVar("--foreground", "#fafafa"),
    primary: readVar("--chart-1", "#fafafa"),
    secondary: readVar("--chart-2", "#a3a3a3"),
    track: readVar("--border", "#262626"),
  };
}

export function useChartTheme(): ChartTheme {
  const [theme, setTheme] = useState<ChartTheme>(getChartTheme);

  useEffect(() => {
    const update = () => setTheme(getChartTheme());
    update();
    const obs = new MutationObserver(update);
    obs.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["class"],
    });
    return () => obs.disconnect();
  }, []);

  return theme;
}

export function chartTooltip(theme: ChartTheme) {
  return {
    contentStyle: {
      background: theme.tooltipBg,
      border: `1px solid ${theme.tooltipBorder}`,
      borderRadius: 8,
      boxShadow: "none",
    },
    labelStyle: { color: theme.tooltipLabel },
    itemStyle: { color: theme.tooltipItem },
  };
}
