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
  iconColor = "text-brand-400",
  className,
}: StatCardProps) {
  return (
    <div className={cn("stat-card", className)}>
      <div className="flex items-start justify-between">
        <span className="stat-label">{label}</span>
        {Icon && (
          <div className={cn("p-1.5 rounded-lg bg-zinc-800", iconColor)}>
            <Icon className="w-3.5 h-3.5" />
          </div>
        )}
      </div>
      <span className="stat-value">{value}</span>
      {delta && (
        <span
          className={cn(
            "stat-delta",
            positive === true ? "text-emerald-400" : positive === false ? "text-red-400" : "text-zinc-500"
          )}
        >
          {delta}
        </span>
      )}
    </div>
  );
}
