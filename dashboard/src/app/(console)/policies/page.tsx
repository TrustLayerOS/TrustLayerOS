"use client";

import { useState } from "react";
import useSWR from "swr";
import { ShieldCheck, Plus, Trash2, ToggleLeft, ToggleRight } from "lucide-react";
import { Badge } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import {
  listPolicies, createPolicy, deletePolicy, updatePolicy,
  type PolicyData, type PolicyCondition,
} from "@/lib/api";

const ACTION_COLORS: Record<string, string> = {
  allow:   "badge-green",
  monitor: "badge-blue",
  verify:  "badge-yellow",
  review:  "badge-yellow",
  block:   "badge-red",
  alert:   "badge-yellow",
};

const CONDITION_FIELDS = [
  "trust_score", "risk_score", "identity_risk",
  "device_risk", "behavior_risk", "content_risk",
  "bot_probability", "voice_clone_risk", "deepfake_probability", "agent_behavior_risk",
];
const ACTIONS = ["allow", "monitor", "verify", "review", "block", "alert"];

export default function PoliciesPage() {
  const { data, isLoading, mutate } = useSWR("policies", listPolicies);
  const [showCreate, setShowCreate] = useState(false);
  const [form, setForm] = useState({
    name: "",
    field: "risk_score",
    operator: "gte",
    value: 80,
    action: "block",
    priority: 500,
  });

  async function handleCreate() {
    if (!form.name) return;
    const conditions: PolicyCondition[] = [
      { field: form.field, operator: form.operator, value: form.value },
    ];
    await createPolicy({
      name: form.name,
      conditions,
      action: form.action,
      priority: form.priority,
    });
    await mutate();
    setShowCreate(false);
    setForm({ name: "", field: "risk_score", operator: "gte", value: 80, action: "block", priority: 500 });
  }

  async function handleDelete(id: string) {
    if (!confirm("Delete this policy?")) return;
    await deletePolicy(id);
    await mutate();
  }

  async function handleToggle(pol: PolicyData) {
    await updatePolicy(pol.id, { enabled: !pol.enabled });
    await mutate();
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <div className="page-heading-icon">
            <ShieldCheck className="h-5 w-5" />
          </div>
          <div>
            <h1 className="console-page-title">Trust policies</h1>
            <p className="text-sm text-muted mt-1">
              Turn trust signals into clear, consistent decisions.
            </p>
          </div>
        </div>
        <button
          onClick={() => setShowCreate(true)}
          className="btn-primary"
        >
          <Plus className="w-4 h-4" />
          New Policy
        </button>
      </div>

      {/* Create form */}
      {showCreate && (
        <div className="card p-5 space-y-4 border-brand-500/30">
          <h2 className="text-sm font-medium text-foreground">Create Policy</h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="text-xs text-muted mb-1 block">Policy name *</label>
              <input
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder="e.g. Block Critical Risk"
                className="input"
              />
            </div>
            <div>
              <label className="text-xs text-muted mb-1 block">Priority</label>
              <input
                type="number"
                value={form.priority}
                onChange={(e) => setForm({ ...form, priority: Number(e.target.value) })}
                className="input"
              />
            </div>
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div>
              <label className="text-xs text-muted mb-1 block">IF field</label>
              <select
                value={form.field}
                onChange={(e) => setForm({ ...form, field: e.target.value })}
                className="input"
              >
                {CONDITION_FIELDS.map((f) => <option key={f} value={f}>{f}</option>)}
              </select>
            </div>
            <div>
              <label className="text-xs text-muted mb-1 block">Operator</label>
              <select
                value={form.operator}
                onChange={(e) => setForm({ ...form, operator: e.target.value })}
                className="input"
              >
                {["gte", "gt", "lte", "lt", "eq"].map((o) => <option key={o} value={o}>{o}</option>)}
              </select>
            </div>
            <div>
              <label className="text-xs text-muted mb-1 block">Value</label>
              <input
                type="number"
                value={form.value}
                onChange={(e) => setForm({ ...form, value: Number(e.target.value) })}
                className="input"
              />
            </div>
          </div>

          <div>
            <label className="text-xs text-muted mb-1 block">THEN action</label>
            <div className="flex gap-2 flex-wrap">
              {ACTIONS.map((a) => (
                <button
                  key={a}
                  onClick={() => setForm({ ...form, action: a })}
                  className={`chip ${form.action === a ? "chip-on" : ""}`}
                >
                  {a}
                </button>
              ))}
            </div>
          </div>

          {/* Preview */}
          <div className="bg-surface-2 rounded-lg p-3 text-xs font-mono text-muted-foreground">
            IF&nbsp;<span className="text-brand-300">{form.field}</span>&nbsp;
            <span className="text-muted">{form.operator}</span>&nbsp;
            <span className="text-amber-300">{form.value}</span>
            &nbsp;→&nbsp;
            <span className="text-emerald-300">{form.action.toUpperCase()}</span>
          </div>

          <div className="flex gap-2">
            <button onClick={handleCreate} className="btn-primary text-sm">Save Policy</button>
            <button onClick={() => setShowCreate(false)} className="btn-ghost text-sm">Cancel</button>
          </div>
        </div>
      )}

      {/* Policy list */}
      <div className="grid gap-5 xl:grid-cols-[minmax(0,1.6fr)_minmax(320px,0.8fr)]">
      <div className="card divide-y divide-border overflow-hidden">
        <div className="flex items-center justify-between gap-3 px-5 py-4 border-b border-border">
          <div>
            <h2 className="text-sm font-semibold text-foreground">Custom policies</h2>
            <p className="mt-1 text-xs text-muted">Organization-specific decision rules</p>
          </div>
          <Badge variant="gray">{data?.policies.length ?? 0} rules</Badge>
        </div>
        {isLoading ? (
          <div className="p-8 text-center text-muted text-sm">Loading…</div>
        ) : data?.policies.length === 0 ? (
          <EmptyState
            icon={ShieldCheck}
            title="No custom policies"
            description="Create policies to automate trust decisions. System default policies are always active."
          />
        ) : (
          (data?.policies ?? []).map((pol) => (
            <div
              key={pol.id}
              className={`flex items-start gap-4 px-5 py-4 transition-colors ${
                pol.enabled ? "" : "opacity-50"
              }`}
            >
              <div className="flex-1 min-w-0">
                <div className="flex flex-wrap items-center gap-2 mb-1">
                  <span className="text-sm font-medium text-foreground">{pol.name}</span>
                  <span className={`badge ${ACTION_COLORS[pol.action] ?? "badge-gray"}`}>
                    {pol.action}
                  </span>
                  <span className="text-[10px] text-muted">v{pol.version}</span>
                </div>
                <div className="text-xs text-muted font-mono">
                  {pol.conditions.map((c, i) => (
                    <span key={i}>
                      {i > 0 && <span className="text-zinc-700"> {pol.condition_logic} </span>}
                      <span className="text-muted-foreground">{c.field}</span>
                      <span className="text-muted"> {c.operator} </span>
                      <span className="text-amber-400">{c.value}</span>
                    </span>
                  ))}
                </div>
                <p className="text-[10px] text-zinc-700 mt-1">
                  Priority {pol.priority} · Created {formatDate(pol.created_at)}
                </p>
              </div>
              <div className="flex items-center gap-2 shrink-0">
                <button
                  onClick={() => handleToggle(pol)}
                  className="text-muted hover:text-foreground transition-colors"
                  title={pol.enabled ? "Disable" : "Enable"}
                >
                  {pol.enabled
                    ? <ToggleRight className="w-5 h-5 text-brand-400" />
                    : <ToggleLeft className="w-5 h-5" />
                  }
                </button>
                <button
                  onClick={() => handleDelete(pol.id)}
                  className="text-muted hover:text-red-400 transition-colors"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </div>
          ))
        )}
      </div>

      {/* Default system policies info */}
      <div className="card h-fit p-5">
        <div className="mb-4 flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-surface-2 text-accent">
            <ShieldCheck className="h-4 w-4" />
          </div>
          <div>
            <h2 className="text-sm font-semibold text-foreground">System guardrails</h2>
            <p className="mt-0.5 text-xs text-muted">Always active · cannot be disabled</p>
          </div>
        </div>
        <div className="space-y-2 text-xs font-mono">
          {[
            { rule: "risk_score ≥ 90", action: "BLOCK", color: "text-danger" },
            { rule: "risk_score ≥ 70", action: "VERIFY", color: "text-warning" },
            { rule: "trust_score < 40", action: "REVIEW", color: "text-warning" },
          ].map((p) => (
            <div key={p.rule} className="flex items-center gap-3 rounded-xl border border-border bg-surface-2 px-3 py-3 text-muted">
              <ShieldCheck className="h-4 w-4 shrink-0 text-accent" />
              <span>IF</span>
              <span className="text-foreground">{p.rule}</span>
              <span className="ml-auto">→</span>
              <span className={p.color}>{p.action}</span>
            </div>
          ))}
        </div>
      </div>
      </div>
    </div>
  );
}
