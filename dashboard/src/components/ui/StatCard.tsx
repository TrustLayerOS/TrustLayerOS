import { cn } from "@/lib/utils";
import type { LucideIcon } from "lucide-react";

interface StatCardProps {
  label: string;
  value: string | number;
  delta?: string;
  positive?: boolean;
  icon?: LucideIcon;
  iconColor?: string;
  className?: string;
}

export function StatCard({
  label,
  value,
  delta,
  positive,
  icon: Icon,
  iconColor = "text-foreground",
  className,
}: StatCardProps) {
  return (
    <div className={cn("stat-card", className)}>
      <div className="flex items-start justify-between">
        <span className="stat-label">{label}</span>
        {Icon && (
          <div className={cn("rounded-md border border-border bg-surface-2 p-1.5", iconColor)}>
            <Icon className="h-3.5 w-3.5 opacity-70" />
          </div>
        )}
      </div>
      <span className="stat-value">{value}</span>
      {delta && (
        <span
          className={cn(
            "stat-delta",
            positive === true
              ? "text-success"
              : positive === false
                ? "text-danger"
                : "text-muted"
          )}
        >
          {delta}
        </span>
      )}
    </div>
  );
}
