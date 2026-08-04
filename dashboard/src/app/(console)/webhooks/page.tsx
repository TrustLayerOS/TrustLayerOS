"use client";

import { useState } from "react";
import useSWR from "swr";
import { Webhook, Plus, Trash2, ChevronRight } from "lucide-react";
import { Badge } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import {
  listWebhooks, createWebhook, deleteWebhook, getWebhookDeliveries,
} from "@/lib/api";

const EVENT_OPTIONS = [
  "risk.detected", "session.completed", "policy.action",
  "trust.updated", "*",
];

export default function WebhooksPage() {
  const { data, isLoading, mutate } = useSWR("webhooks", listWebhooks);
  const [showCreate, setShowCreate] = useState(false);
  const [url, setUrl] = useState("");
  const [events, setEvents] = useState<string[]>(["risk.detected", "session.completed"]);
  const [expandedId, setExpandedId] = useState<string | null>(null);

  const { data: deliveries } = useSWR(
    expandedId ? `deliveries-${expandedId}` : null,
    () => expandedId ? getWebhookDeliveries(expandedId, { limit: 20 }) : null
  );

  function toggleEvent(e: string) {
    setEvents((prev) =>
      prev.includes(e) ? prev.filter((x) => x !== e) : [...prev, e]
    );
  }

  async function handleCreate() {
    if (!url) return;
    await createWebhook(url, events);
    await mutate();
    setShowCreate(false);
    setUrl("");
    setEvents(["risk.detected", "session.completed"]);
  }

  async function handleDelete(id: string) {
    if (!confirm("Delete this webhook endpoint?")) return;
    await deleteWebhook(id);
    await mutate();
  }

  return (
    <div className="space-y-5 max-w-4xl">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-foreground">Webhooks</h1>
          <p className="text-sm text-muted mt-0.5">
            Receive real-time events from TrustLayerOS
          </p>
        </div>
        <button onClick={() => setShowCreate(true)} className="btn-primary flex items-center gap-1.5">
          <Plus className="w-4 h-4" />
          Add Endpoint
        </button>
      </div>

      {/* Create form */}
      {showCreate && (
        <div className="card p-5 space-y-4 border-brand-500/30">
          <h2 className="text-sm font-medium text-foreground">New Webhook Endpoint</h2>
          <div>
            <label className="text-xs text-muted mb-1 block">Endpoint URL *</label>
            <input
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder="https://your-server.com/webhook"
              className="w-full bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground placeholder:text-muted focus:outline-none focus:border-brand-500"
            />
          </div>
          <div>
            <label className="text-xs text-muted mb-2 block">Subscribe to events</label>
            <div className="flex flex-wrap gap-2">
              {EVENT_OPTIONS.map((e) => (
                <button
                  key={e}
                  onClick={() => toggleEvent(e)}
                  className={`px-2.5 py-1 rounded-lg text-xs font-mono transition-colors ${
                    events.includes(e)
                      ? "bg-brand-500/20 text-brand-300 border border-brand-500/30"
                      : "bg-surface-2 text-muted border border-transparent hover:text-foreground"
                  }`}
                >
                  {e}
                </button>
              ))}
            </div>
          </div>
          <div className="flex gap-2">
            <button onClick={handleCreate} className="btn-primary text-sm">Register</button>
            <button onClick={() => setShowCreate(false)} className="btn-ghost text-sm">Cancel</button>
          </div>
        </div>
      )}

      {/* List */}
      <div className="card divide-y divide-border overflow-hidden">
        {isLoading ? (
          <div className="p-8 text-center text-muted text-sm">Loading…</div>
        ) : data?.webhooks.length === 0 ? (
          <EmptyState
            icon={Webhook}
            title="No webhook endpoints"
            description="Add an endpoint to receive real-time trust events."
          />
        ) : (
          (data?.webhooks ?? []).map((wh) => (
            <div key={wh.id}>
              <div
                className="flex items-center gap-4 px-5 py-4 hover:bg-surface-2/20 cursor-pointer"
                onClick={() => setExpandedId(expandedId === wh.id ? null : wh.id)}
              >
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-foreground truncate">{wh.url}</p>
                  <div className="flex flex-wrap gap-1.5 mt-1.5">
                    {wh.events.slice(0, 4).map((e) => (
                      <span key={e} className="text-[10px] font-mono px-1.5 py-0.5 bg-surface-2 text-muted-foreground rounded">
                        {e}
                      </span>
                    ))}
                    {wh.events.length > 4 && (
                      <span className="text-[10px] text-muted">+{wh.events.length - 4}</span>
                    )}
                  </div>
                </div>
                <Badge variant={wh.active ? "green" : "gray"}>
                  {wh.active ? "active" : "inactive"}
                </Badge>
                <span className="text-xs text-muted hidden sm:block">{formatDate(wh.created_at)}</span>
                <ChevronRight className={`w-4 h-4 text-muted transition-transform ${expandedId === wh.id ? "rotate-90" : ""}`} />
                <button
                  onClick={(e) => { e.stopPropagation(); handleDelete(wh.id); }}
                  className="text-muted hover:text-red-400 transition-colors"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>

              {/* Delivery history */}
              {expandedId === wh.id && (
                <div className="bg-surface-2/50 px-5 py-4 border-t border-border">
                  <p className="text-xs font-medium text-muted-foreground mb-3">Recent Deliveries</p>
                  {!deliveries ? (
                    <p className="text-xs text-muted">Loading deliveries…</p>
                  ) : deliveries.count === 0 ? (
                    <p className="text-xs text-muted">No deliveries yet.</p>
                  ) : (
                    <div className="space-y-2">
                      {(deliveries.deliveries as Array<{
                        id: string; event_type: string; status: string; attempts: number; created_at: string;
                      }>).map((d) => (
                        <div key={d.id} className="flex items-center gap-3 text-xs">
                          <Badge variant={d.status === "delivered" ? "green" : "red"}>
                            {d.status}
                          </Badge>
                          <span className="font-mono text-muted-foreground">{d.event_type}</span>
                          <span className="text-muted">{d.attempts} attempt{d.attempts !== 1 ? "s" : ""}</span>
                          <span className="text-muted ml-auto">{formatDate(d.created_at)}</span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  );
}
