import { clsx, type ClassValue } from "clsx";

export function cn(...inputs: ClassValue[]) {
  return clsx(inputs);
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleString("en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function formatScore(score: number | undefined | null): string {
  if (score == null) return "—";
  return score.toFixed(0);
}

export function trustColor(score: number): string {
  if (score >= 90) return "text-emerald-400";
  if (score >= 70) return "text-green-400";
  if (score >= 40) return "text-amber-400";
  return "text-red-400";
}

export function riskColor(score: number): string {
  if (score <= 20) return "text-emerald-400";
  if (score <= 50) return "text-amber-400";
  if (score <= 80) return "text-orange-400";
  return "text-red-400";
}

export function severityBadgeClass(severity: string): string {
  switch (severity) {
    case "critical": return "badge badge-red";
    case "high":     return "badge badge-red";
    case "medium":   return "badge badge-yellow";
    default:         return "badge badge-gray";
  }
}

export function statusBadgeClass(status: string): string {
  switch (status) {
    case "open":          return "badge badge-red";
    case "investigating": return "badge badge-yellow";
    case "resolved":      return "badge badge-green";
    case "completed":     return "badge badge-green";
    case "active":        return "badge badge-blue";
    default:              return "badge badge-gray";
  }
}

export function recommendationBadgeClass(rec: string): string {
  switch (rec) {
    case "allow":   return "badge badge-green";
    case "monitor": return "badge badge-blue";
    case "verify":  return "badge badge-yellow";
    case "review":  return "badge badge-yellow";
    case "block":   return "badge badge-red";
    default:        return "badge badge-gray";
  }
}
