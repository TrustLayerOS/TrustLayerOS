"use client";

import useSWR from "swr";
import { Users } from "lucide-react";
import { listPlatformUsers } from "@/lib/platform";
import { Badge } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";

export default function PlatformUsersPage() {
  const { data, error, isLoading } = useSWR("hq-users", listPlatformUsers);

  return (
    <div className="space-y-5 max-w-5xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Console users</h1>
        <p className="text-sm text-muted mt-0.5">People who can sign into a customer dashboard.</p>
      </div>
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}
      <div className="card overflow-x-auto">
        <table className="data-table">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3 font-medium">User</th>
              <th className="p-3 font-medium">HQ</th>
              <th className="p-3 font-medium">Orgs</th>
              <th className="p-3 font-medium">Last login</th>
            </tr>
          </thead>
          <tbody>
            {isLoading && !data
              ? Array.from({ length: 4 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 4 }).map((_, j) => (
                      <td key={j}><div className="h-3 w-24 animate-pulse rounded bg-surface-2" /></td>
                    ))}
                  </tr>
                ))
              : null}
            {(data?.users ?? []).map((u) => (
              <tr key={u.id} className="border-b border-border/60">
                <td className="p-3">
                  <p className="text-foreground">{u.name}</p>
                  <p className="text-xs text-muted">{u.email}</p>
                </td>
                <td className="p-3">
                  <Badge variant={u.platform_admin ? "green" : "gray"}>
                    {u.platform_admin ? "operator" : "tenant"}
                  </Badge>
                </td>
                <td className="p-3">{u.orgs}</td>
                <td className="p-3 text-xs text-muted">
                  {u.last_login_at ? formatDate(u.last_login_at) : "—"}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {!isLoading && (data?.users ?? []).length === 0 && (
          <EmptyState
            icon={Users}
            title="No console users"
            description="People show up here after they accept an invite to a customer dashboard."
          />
        )}
      </div>
    </div>
  );
}
