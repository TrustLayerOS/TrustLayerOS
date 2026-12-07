"use client";

import { useState } from "react";
import useSWR from "swr";
import { ShieldCheck, Plus, Pencil, Trash2, ToggleLeft, ToggleRight } from "lucide-react";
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
  "bot_probability", "fraud_probability", "spam_probability", "anomaly_score",
  "voice_clone_risk", "deepfake_probability", "agent_behavior_risk",
];
const ACTIONS = ["allow", "monitor", "verify", "review", "block", "alert"];

function emptyPolicyForm() {
  return {
    name: "",
    conditions: [{ field: "risk_score", operator: "gte", value: 80 }],
    condition_logic: "AND",
    action: "block",
    priority: 500,
  };
}

export default function PoliciesPage() {
  const { data, isLoading, mutate } = useSWR("policies", listPolicies);
  const [showCreate, setShowCreate] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [actionError, setActionError] = useState("");
  const [form, setForm] = useState(emptyPolicyForm);

  function closeForm() {
    setShowCreate(false);
    setEditingId(null);
    setForm(emptyPolicyForm());
  }

  function startCreate() {
    setEditingId(null);
    setForm(emptyPolicyForm());
    setActionError("");
    setShowCreate(true);
  }

  function startEdit(policy: PolicyData) {
    setEditingId(policy.id);
    setForm({
      name: policy.name,
      conditions: policy.conditions.length > 0
        ? policy.conditions.map((condition) => ({ ...condition }))
        : emptyPolicyForm().conditions,
      condition_logic: policy.condition_logic || "AND",
      action: policy.action,
      priority: policy.priority,
    });
    setActionError("");
    setShowCreate(true);
  }

  function updateCondition(index: number, patch: Partial<PolicyCondition>) {
    setForm((current) => ({
      ...current,
      conditions: current.conditions.map((condition, i) =>
        i === index ? { ...condition, ...patch } : condition
      ),
    }));
  }

  async function handleSave() {
    if (!form.name.trim() || form.conditions.length === 0) return;
    setSaving(true);
    setActionError("");
    try {
      const body = {
        name: form.name.trim(),
        conditions: form.conditions,
        condition_logic: form.condition_logic,
        action: form.action,
        priority: form.priority,
      };
      if (editingId) {
        await updatePolicy(editingId, body);
      } else {
        await createPolicy(body);
      }
      await mutate();
      closeForm();
    } catch (error) {
      setActionError(error instanceof Error ? error.message : "Policy save failed");
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(id: string) {
    if (!confirm("Delete this policy?")) return;
    setActionError("");
    try {
      await deletePolicy(id);
      await mutate();
    } catch (error) {
      setActionError(error instanceof Error ? error.message : "Policy deletion failed");
    }
  }

  async function handleToggle(pol: PolicyData) {
    setActionError("");
    try {
      await updatePolicy(pol.id, { enabled: !pol.enabled });
      await mutate();
    } catch (error) {
      setActionError(error instanceof Error ? error.message : "Policy update failed");
    }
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
          onClick={startCreate}
          className="btn-primary"
        >
          <Plus className="w-4 h-4" />
          New Policy
        </button>
      </div>

      {actionError && (
        <p role="alert" className="text-sm text-danger rounded-md border border-border bg-surface-2 px-3 py-2">
          {actionError}
        </p>
      )}

      {/* Create form */}
      {showCreate && (
        <div className="card p-5 space-y-4 border-brand-500/30">
          <h2 className="text-sm font-medium text-foreground">
            {editingId ? "Edit Policy" : "Create Policy"}
          </h2>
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

          <div className="space-y-3">
            <div className="flex items-center justify-between gap-3">
              <label className="text-xs text-muted">IF conditions</label>
              <button
                type="button"
                onClick={() => setForm((current) => ({
                  ...current,
                  conditions: [...current.conditions, { field: "risk_score", operator: "gte", value: 80 }],
                }))}
                className="btn-ghost text-xs"
              >
                <Plus className="w-3.5 h-3.5" />
                Add condition
              </button>
            </div>
            {form.conditions.map((condition, index) => (
              <div key={index} className="grid grid-cols-1 sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)_auto] gap-3">
                <select
                  aria-label={`Condition ${index + 1} field`}
                  value={condition.field}
                  onChange={(event) => updateCondition(index, { field: event.target.value })}
                  className="input"
                >
                  {CONDITION_FIELDS.map((field) => <option key={field} value={field}>{field}</option>)}
                </select>
                <select
                  aria-label={`Condition ${index + 1} operator`}
                  value={condition.operator}
                  onChange={(event) => updateCondition(index, { operator: event.target.value })}
                  className="input"
                >
                  {["gte", "gt", "lte", "lt", "eq"].map((operator) => <option key={operator} value={operator}>{operator}</option>)}
                </select>
                <input
                  aria-label={`Condition ${index + 1} value`}
                  type="number"
                  value={condition.value}
                  onChange={(event) => updateCondition(index, { value: Number(event.target.value) })}
                  className="input"
                />
                <button
                  type="button"
                  aria-label={`Remove condition ${index + 1}`}
                  onClick={() => setForm((current) => ({
                    ...current,
                    conditions: current.conditions.filter((_, i) => i !== index),
                  }))}
                  disabled={form.conditions.length <= 1}
                  className="btn-ghost text-muted hover:text-red-400 disabled:opacity-40"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            ))}
            <label className="flex items-center gap-2 text-xs text-muted">
              Match
              <select
                value={form.condition_logic}
                onChange={(event) => setForm({ ...form, condition_logic: event.target.value })}
                className="input w-auto"
              >
                <option value="AND">all conditions (AND)</option>
                <option value="OR">any condition (OR)</option>
              </select>
            </label>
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
            IF&nbsp;
            {form.conditions.map((condition, index) => (
              <span key={index}>
                {index > 0 && <span className="text-muted"> {form.condition_logic} </span>}
                <span className="text-brand-300">{condition.field}</span>{" "}
                <span className="text-muted">{condition.operator}</span>{" "}
                <span className="text-amber-300">{condition.value}</span>
              </span>
            ))}
            &nbsp;→&nbsp;<span className="text-emerald-300">{form.action.toUpperCase()}</span>
          </div>

          <div className="flex gap-2">
            <button
              onClick={handleSave}
              disabled={saving || !form.name.trim() || form.conditions.length === 0}
              className="btn-primary text-sm disabled:opacity-50"
            >
              {saving ? "Saving…" : editingId ? "Update Policy" : "Save Policy"}
            </button>
            <button onClick={closeForm} className="btn-ghost text-sm" disabled={saving}>Cancel</button>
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
                  onClick={() => startEdit(pol)}
                  className="text-muted hover:text-foreground transition-colors"
                  title="Edit policy"
                >
                  <Pencil className="w-4 h-4" />
                </button>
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
