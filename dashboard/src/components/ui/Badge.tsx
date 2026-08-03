import { cn } from "@/lib/utils";

type Variant = "green" | "yellow" | "red" | "blue" | "gray" | "purple";

const variants: Record<Variant, string> = {
  green:  "bg-emerald-950 text-emerald-400 border-emerald-900",
  yellow: "bg-amber-950   text-amber-400   border-amber-900",
  red:    "bg-red-950     text-red-400     border-red-900",
  blue:   "bg-blue-950    text-blue-400    border-blue-900",
  gray:   "bg-zinc-800    text-zinc-400    border-zinc-700",
  purple: "bg-purple-950  text-purple-400  border-purple-900",
};

interface BadgeProps {
  children: React.ReactNode;
  variant?: Variant;
  className?: string;
}

export function Badge({ children, variant = "gray", className }: BadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border",
        variants[variant],
        className
      )}
    >
      {children}
    </span>
  );
}

export function severityVariant(severity: string): Variant {
  switch (severity) {
    case "critical": return "red";
    case "high":     return "red";
    case "medium":   return "yellow";
    case "low":      return "blue";
    default:         return "gray";
  }
}

export function statusVariant(status: string): Variant {
  switch (status) {
    case "open":          return "red";
    case "investigating": return "yellow";
    case "resolved":      return "green";
    case "completed":     return "green";
    case "active":        return "blue";
    case "production":    return "green";
    case "canary":        return "yellow";
    case "staging":       return "gray";
    default:              return "gray";
  }
}

export function recommendationVariant(rec: string): Variant {
  switch (rec) {
    case "allow":   return "green";
    case "monitor": return "blue";
    case "verify":  return "yellow";
    case "review":  return "yellow";
    case "block":   return "red";
    default:        return "gray";
  }
}
