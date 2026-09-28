"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import useSWR from "swr";
import { getPlatformSession, listPlatformEvents } from "@/lib/platform";
import { formatDate } from "@/lib/utils";
import { useVisiblePoll } from "@/lib/live";

export default function PlatformSessionPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);
  const refresh = useVisiblePoll(4000);
  const { data: session, error } = useSWR(["hq-session", id], () => getPlatformSession(id), {
    refreshInterval: refresh,
  });
  const { data: events } = useSWR(
    ["hq-session-events", id],
    () => listPlatformEvents({ sessionId: id }),
    { refreshInterval: refresh }
  );

  return (
    <div className="space-y-5 max-w-4xl">
      <Link href="/platform/sessions" className="text-xs text-muted">
        Back to sessions
      </Link>
      <div>
        <h1 className="text-xl font-semibold font-mono text-foreground">{id}</h1>
        <p className="text-sm text-muted mt-1">
          Read-only. Raw audio and images stay redacted.
        </p>
      </div>
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Not found"}</p>}
      {session && (
        <div className="card p-4 text-sm space-y-1">
          <p>{session.org_name || session.organization_id} · {session.type} · {session.status}</p>
          <p className="text-muted">
            {session.recommendation || "not scored"}
            {session.top_reason ? ` · ${session.top_reason}` : ""}
          </p>
        </div>
      )}
      <div className="card overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3">When</th>
              <th className="p-3">Type</th>
              <th className="p-3">Summary</th>
            </tr>
          </thead>
          <tbody>
            {(events?.events ?? []).map((e) => (
              <tr key={e.id} className="border-b border-border/60">
                <td className="p-3 text-xs text-muted">{formatDate(e.timestamp)}</td>
                <td className="p-3 font-mono text-xs">{e.type}</td>
                <td className="p-3 text-xs text-muted">{e.summary}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
