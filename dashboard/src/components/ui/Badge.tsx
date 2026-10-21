import { cn } from "@/lib/utils";

type Variant = "green" | "yellow" | "red" | "blue" | "gray" | "purple";

const variants: Record<Variant, string> = {
  green: "badge badge-green",
  yellow: "badge badge-yellow",
  red: "badge badge-red",
  blue: "badge badge-blue",
  gray: "badge badge-gray",
  purple: "badge badge-gray",
};

interface BadgeProps {
  children: React.ReactNode;
  variant?: Variant;
  className?: string;
}

export function Badge({ children, variant = "gray", className }: BadgeProps) {
  return <span className={cn(variants[variant], className)}>{children}</span>;
}

export function severityVariant(severity: string): Variant {
  switch (severity) {
    case "critical":
      return "red";
    case "high":
      return "red";
    case "medium":
      return "yellow";
    case "low":
      return "blue";
    default:
      return "gray";
  }
}

export function statusVariant(status: string): Variant {
  switch (status) {
    case "open":
      return "red";
    case "investigating":
      return "yellow";
    case "resolved":
      return "green";
    case "completed":
      return "green";
    case "active":
      return "blue";
    case "production":
      return "green";
    case "research":
      return "yellow";
    case "heuristic":
      return "yellow";
    case "canary":
      return "yellow";
    case "staging":
      return "gray";
    case "shadow":
      return "blue";
    default:
      return "gray";
  }
}

export function recommendationVariant(rec: string): Variant {
  switch (rec) {
    case "allow":
      return "green";
    case "monitor":
      return "blue";
    case "verify":
      return "yellow";
    case "review":
      return "yellow";
    case "block":
      return "red";
    case "restrict":
      return "yellow";
    default:
      return "gray";
  }
}
