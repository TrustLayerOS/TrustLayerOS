"use client";

import { useState } from "react";
import useSWR from "swr";
import { Activity, RefreshCw, ScrollText } from "lucide-react";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listOperationalLogs } from "@/lib/api";

function statusClass(status: number) {
  if (status >= 500) return "text-danger";
  if (status >= 400) return "text-warning";
  return "text-success";
}

export default function LogsPage() {
  const [page, setPage] = useState(0);
  const PAGE_SIZE = 50;
  const { data, isLoading, mutate } = useSWR(
    ["oplogs", page],
    () => listOperationalLogs({ limit: PAGE_SIZE, offset: page * PAGE_SIZE }),
    { refreshInterval: 15000 }
  );

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <div className="page-heading-icon">
            <ScrollText className="h-5 w-5" />
          </div>
          <div>
            <h1 className="console-page-title">HTTP request logs</h1>
            <p className="text-sm text-muted mt-1">
              Inspect API activity, response health, and request outcomes.
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3">
          <span className="badge badge-gray">
            <Activity className="h-3.5 w-3.5" />
            {(data?.count ?? 0).toLocaleString()} requests
          </span>
          <button
            type="button"
            onClick={() => mutate()}
            aria-label="Refresh request logs"
            className="btn-secondary"
          >
          <RefreshCw className={`h-4 w-4 ${isLoading ? "animate-spin" : ""}`} />
          Refresh
          </button>
        </div>
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="data-table">
            <thead>
              <tr className="border-b border-border">
                {["Time", "Route", "Status", "Reason"].map((h) => (
                  <th key={h} className="px-4 py-3 text-left text-xs font-medium text-muted uppercase tracking-wider">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {isLoading ? (
                Array.from({ length: 8 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 4 }).map((_, j) => (
                      <td key={j} className="px-4 py-3">
                        <div className="h-3 bg-surface-2 rounded animate-pulse" />
                      </td>
                    ))}
                  </tr>
                ))
              ) : (data?.logs.length ?? 0) === 0 ? (
                <tr>
                  <td colSpan={4}>
                    <EmptyState
                      icon={ScrollText}
                      title="No request logs"
                      description="Ingest and evaluate calls show up here with the status and a short reason."
                    />
                  </td>
                </tr>
              ) : (
                data?.logs.map((entry) => (
                  <tr key={entry.id} className="hover:bg-surface-2/20 transition-colors">
                    <td className="px-4 py-3 text-xs text-muted whitespace-nowrap">{formatDate(entry.created_at)}</td>
                    <td className="px-4 py-3 font-mono text-xs">
                      {entry.method} {entry.route}
                    </td>
                    <td className={`px-4 py-3 font-mono text-xs ${statusClass(entry.status)}`}>{entry.status}</td>
                    <td className="px-4 py-3 text-xs">{entry.reason}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        {(data?.count ?? 0) > PAGE_SIZE && (
          <div className="flex items-center justify-between px-4 py-3 border-t border-border">
            <span className="text-xs text-muted">
              Showing {page * PAGE_SIZE + 1}–{Math.min((page + 1) * PAGE_SIZE, data?.count ?? 0)} of {data?.count}
            </span>
            <div className="flex gap-2">
              <button onClick={() => setPage((p) => Math.max(0, p - 1))} disabled={page === 0} className="btn-ghost text-xs disabled:opacity-40">
                Prev
              </button>
              <button
                onClick={() => setPage((p) => p + 1)}
                disabled={(page + 1) * PAGE_SIZE >= (data?.count ?? 0)}
                className="btn-ghost text-xs disabled:opacity-40"
              >
                Next
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
