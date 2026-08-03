"use client";

import { useState } from "react";
import useSWR from "swr";
import { FileText, RefreshCw } from "lucide-react";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listAuditLogs } from "@/lib/api";

const ACTION_COLOR: Record<string, string> = {
  "session.created":    "text-blue-400",
  "session.completed":  "text-green-400",
  "policy.updated":     "text-amber-400",
  "user_data.deleted":  "text-red-400",
  "consent.granted":    "text-emerald-400",
  "consent.revoked":    "text-orange-400",
};

export default function AuditPage() {
  const [page, setPage] = useState(0);
  const PAGE_SIZE = 50;

  const { data, isLoading, mutate } = useSWR(
    ["audit", page],
    () => listAuditLogs({ limit: PAGE_SIZE, offset: page * PAGE_SIZE }),
    { refreshInterval: 30000 }
  );

  return (
    <div className="space-y-5 max-w-5xl">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-white">Audit Logs</h1>
          <p className="text-sm text-zinc-500 mt-0.5">
            Complete trail of all platform actions — SOC 2 / GDPR compliant
          </p>
        </div>
        <button onClick={() => mutate()} className="btn-ghost flex items-center gap-1.5">
          <RefreshCw className="w-3.5 h-3.5" />
          Refresh
        </button>
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-zinc-800">
                {["Timestamp", "Actor", "Action", "Resource", "IP"].map((h) => (
                  <th key={h} className="px-4 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-800">
              {isLoading ? (
                Array.from({ length: 10 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 5 }).map((_, j) => (
                      <td key={j} className="px-4 py-3">
                        <div className="h-3 bg-zinc-800 rounded animate-pulse" />
                      </td>
                    ))}
                  </tr>
                ))
              ) : data?.logs.length === 0 ? (
                <tr>
                  <td colSpan={5}>
                    <EmptyState
                      icon={FileText}
                      title="No audit logs"
                      description="Audit events are recorded when platform actions occur."
                    />
                  </td>
                </tr>
              ) : (
                (data?.logs ?? []).map((entry) => (
                  <tr key={entry.id} className="hover:bg-zinc-800/20 transition-colors">
                    <td className="px-4 py-3 text-xs text-zinc-500 whitespace-nowrap">
                      {formatDate(entry.created_at)}
                    </td>
                    <td className="px-4 py-3">
                      <div className="text-xs text-zinc-300">{entry.actor_id}</div>
                      <div className="text-[10px] text-zinc-600">{entry.actor_type}</div>
                    </td>
                    <td className="px-4 py-3 font-mono text-xs">
                      <span className={ACTION_COLOR[entry.action] ?? "text-zinc-400"}>
                        {entry.action}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-xs text-zinc-500">
                      {entry.resource_type && (
                        <span>{entry.resource_type}: </span>
                      )}
                      {entry.resource_id && (
                        <span className="font-mono text-zinc-400">{entry.resource_id}</span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-xs text-zinc-600 font-mono">
                      {entry.ip_address ?? "—"}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        {(data?.count ?? 0) > PAGE_SIZE && (
          <div className="flex items-center justify-between px-4 py-3 border-t border-zinc-800">
            <span className="text-xs text-zinc-500">
              Showing {page * PAGE_SIZE + 1}–{Math.min((page + 1) * PAGE_SIZE, data?.count ?? 0)} of {data?.count}
            </span>
            <div className="flex gap-2">
              <button onClick={() => setPage(p => Math.max(0, p - 1))} disabled={page === 0} className="btn-ghost text-xs disabled:opacity-40">
                ← Prev
              </button>
              <button
                onClick={() => setPage(p => p + 1)}
                disabled={(page + 1) * PAGE_SIZE >= (data?.count ?? 0)}
                className="btn-ghost text-xs disabled:opacity-40"
              >
                Next →
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
