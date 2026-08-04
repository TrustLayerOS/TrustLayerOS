"use client";

import { useState } from "react";
import useSWR from "swr";
import { Zap, RefreshCw } from "lucide-react";
import { ScoreRing } from "@/components/ui/ScoreRing";
import { Badge, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listSessions } from "@/lib/api";

const STATUS_FILTERS = ["", "active", "completed", "created", "expired"] as const;

export default function SessionsPage() {
  const [statusFilter, setStatusFilter] = useState("");
  const [page, setPage] = useState(0);
  const PAGE_SIZE = 25;

  const { data, isLoading, mutate } = useSWR(
    ["sessions", statusFilter, page],
    () => listSessions({ status: statusFilter || undefined, limit: PAGE_SIZE, offset: page * PAGE_SIZE }),
    { refreshInterval: 8000 }
  );

  return (
    <div className="space-y-5 max-w-7xl">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-white">Sessions</h1>
          <p className="text-sm text-zinc-500 mt-0.5">
            {data?.count ?? "—"} total sessions
          </p>
        </div>
        <button onClick={() => mutate()} className="btn-ghost flex items-center gap-1.5">
          <RefreshCw className="w-3.5 h-3.5" />
          Refresh
        </button>
      </div>

      {/* Filters */}
      <div className="flex gap-1.5 flex-wrap">
        {STATUS_FILTERS.map((s) => (
          <button
            key={s || "all"}
            onClick={() => { setStatusFilter(s); setPage(0); }}
            className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
              statusFilter === s
                ? "bg-brand-500 text-white"
                : "bg-zinc-800 text-zinc-400 hover:text-white"
            }`}
          >
            {s || "All"}
          </button>
        ))}
      </div>

      {/* Table */}
      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-zinc-800 text-left">
                {["Session ID", "User", "Type", "Status", "Trust", "Risk", "Created"].map((h) => (
                  <th key={h} className="px-4 py-3 text-xs font-medium text-zinc-500 uppercase tracking-wider">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-800">
              {isLoading ? (
                Array.from({ length: 8 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 7 }).map((_, j) => (
                      <td key={j} className="px-4 py-3">
                        <div className="h-3 bg-zinc-800 rounded animate-pulse w-20" />
                      </td>
                    ))}
                  </tr>
                ))
              ) : data?.sessions.length === 0 ? (
                <tr>
                  <td colSpan={7}>
                    <EmptyState
                      icon={Zap}
                      title="No sessions found"
                      description="Sessions appear here when applications integrate the TrustLayer SDK."
                    />
                  </td>
                </tr>
              ) : (
                (data?.sessions ?? []).map((s) => (
                  <tr
                    key={s.id}
                    className="hover:bg-zinc-800/30 transition-colors cursor-pointer"
                  >
                    <td className="px-4 py-3 font-mono text-xs text-zinc-300">{s.id}</td>
                    <td className="px-4 py-3 text-xs text-zinc-400">{s.user_id ?? "—"}</td>
                    <td className="px-4 py-3">
                      <Badge variant="gray">{s.type}</Badge>
                    </td>
                    <td className="px-4 py-3">
                      <Badge variant={statusVariant(s.status)}>{s.status}</Badge>
                    </td>
                    <td className="px-4 py-3">
                      {s.trust_score != null ? (
                        <div className="flex items-center gap-2">
                          <ScoreRing score={s.trust_score} size={28} strokeWidth={3} type="trust" />
                          <span className="text-xs text-zinc-300">{Math.round(s.trust_score)}</span>
                        </div>
                      ) : (
                        <span className="text-zinc-600 text-xs">—</span>
                      )}
                    </td>
                    <td className="px-4 py-3">
                      {s.risk_score != null ? (
                        <div className="flex items-center gap-2">
                          <ScoreRing score={s.risk_score} size={28} strokeWidth={3} type="risk" />
                          <span className="text-xs text-zinc-300">{Math.round(s.risk_score)}</span>
                        </div>
                      ) : (
                        <span className="text-zinc-600 text-xs">—</span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-xs text-zinc-500 whitespace-nowrap">
                      {formatDate(s.created_at)}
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
              {page * PAGE_SIZE + 1}–{Math.min((page + 1) * PAGE_SIZE, data?.count ?? 0)} of {data?.count}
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
