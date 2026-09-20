"use client";

import { useEffect, useState } from "react";
import useSWR from "swr";
import { Lock, Trash2, ShieldCheck, FileDown, FileCheck } from "lucide-react";
import { Badge } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import {
  deleteUserData,
  exportUserData,
  getRetentionPolicy,
  grantConsent,
  listConsents,
  revokeConsent,
  updateRetentionPolicy,
  type RetentionPolicy,
} from "@/lib/api";

export default function CompliancePage() {
  const { data: retention, mutate: mutateRetention } = useSWR(
    "retention",
    getRetentionPolicy
  );
  const { data: consentData, mutate: mutateConsents, isLoading: consentsLoading } = useSWR(
    "consents",
    () => listConsents()
  );

  const [retForm, setRetForm] = useState<RetentionPolicy>({
    session_retention_days: 90,
    event_retention_days: 90,
    audit_retention_days: 365,
    store_raw_media: false,
  });

  const [deleteUserId, setDeleteUserId] = useState("");
  const [exportUserId, setExportUserId] = useState("");
  const [consentUserId, setConsentUserId] = useState("");
  const [consentType, setConsentType] = useState("signal_collection");
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (retention) setRetForm(retention);
  }, [retention]);

  function flash(ok: string) {
    setMessage(ok);
    setError("");
    setTimeout(() => setMessage(""), 3000);
  }

  function fail(err: unknown) {
    setError(err instanceof Error ? err.message : String(err));
    setTimeout(() => setError(""), 5000);
  }

  async function saveRetention() {
    try {
      await updateRetentionPolicy(retForm);
      await mutateRetention();
      flash("Retention policy updated.");
    } catch (err) {
      fail(err);
    }
  }

  async function onGrantConsent() {
    if (!consentUserId) return;
    try {
      await grantConsent(consentUserId, consentType);
      await mutateConsents();
      flash(`Consent granted for ${consentUserId}`);
    } catch (err) {
      fail(err);
    }
  }

  async function onRevokeConsent() {
    if (!consentUserId) return;
    try {
      await revokeConsent(consentUserId, consentType);
      await mutateConsents();
      flash(`Consent revoked for ${consentUserId}`);
    } catch (err) {
      fail(err);
    }
  }

  async function onDeleteUser() {
    if (!deleteUserId) return;
    if (!confirm(`Permanently delete ALL data for user "${deleteUserId}"? This cannot be undone.`)) return;
    try {
      await deleteUserData(deleteUserId);
      await mutateConsents();
      flash(`All data for "${deleteUserId}" deleted.`);
      setDeleteUserId("");
    } catch (err) {
      fail(err);
    }
  }

  async function onExportUser() {
    if (!exportUserId) return;
    try {
      const data = await exportUserData(exportUserId);
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `trustlayer-export-${exportUserId}.json`;
      a.click();
      URL.revokeObjectURL(url);
      flash(`Exported ${exportUserId} (${Object.keys(data.tables_row_counts || {}).join(", ")}).`);
    } catch (err) {
      fail(err);
    }
  }

  const consents = consentData?.consents ?? [];

  return (
    <div className="space-y-6 max-w-3xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Compliance</h1>
        <p className="text-sm text-muted mt-0.5">
          GDPR · SOC 2 · Data retention · User consent management
        </p>
      </div>

      {message && (
        <div className="bg-emerald-950 border border-emerald-800 text-emerald-300 text-sm px-4 py-3 rounded-lg">
          {message}
        </div>
      )}
      {error && (
        <div className="bg-red-950 border border-red-800 text-red-300 text-sm px-4 py-3 rounded-lg">
          {error}
        </div>
      )}

      <div className="flex flex-wrap gap-3">
        {["SOC 2 (planned)", "GDPR", "HIPAA (planned)", "ISO 27001 (planned)"].map((c) => (
          <div key={c} className="flex items-center gap-1.5 px-3 py-2 rounded-lg bg-surface-2 border border-border">
            <ShieldCheck className="w-3.5 h-3.5 text-brand-400" />
            <span className="text-xs text-foreground">{c}</span>
          </div>
        ))}
      </div>

      <div className="card p-5 space-y-4">
        <h2 className="text-sm font-medium text-foreground flex items-center gap-2">
          <Lock className="w-4 h-4 text-brand-400" />
          Data Retention Policy
        </h2>
        <p className="text-xs text-muted">
          Configure how long different data types are retained before automatic deletion.
        </p>
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
          {[
            { key: "session_retention_days" as const, label: "Sessions (days)" },
            { key: "event_retention_days" as const, label: "Events (days)" },
            { key: "audit_retention_days" as const, label: "Audit logs (days)" },
          ].map(({ key, label }) => (
            <div key={key}>
              <label className="text-xs text-muted mb-1 block">{label}</label>
              <input
                type="number"
                value={retForm[key]}
                onChange={(e) => setRetForm({ ...retForm, [key]: Number(e.target.value) })}
                className="w-full bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground focus:outline-none focus:border-brand-500"
              />
            </div>
          ))}
        </div>
        <label className="flex items-start gap-2 text-sm text-foreground cursor-pointer">
          <input
            type="checkbox"
            checked={!!retForm.store_raw_media}
            onChange={(e) => setRetForm({ ...retForm, store_raw_media: e.target.checked })}
            className="mt-1"
          />
          <span>
            <span className="font-medium">Store raw media after scoring</span>
            <span className="block text-xs text-muted mt-0.5">
              Off by default. When off, <code>image_b64</code> / <code>audio_*</code> are stripped
              after server ML scoring — only scores and encrypted features remain. The worker
              enforces these retention days hourly.
            </span>
          </span>
        </label>
        <button onClick={saveRetention} className="btn-primary text-sm">
          Save Retention Policy
        </button>
      </div>

      <div className="card p-5 space-y-4">
        <h2 className="text-sm font-medium text-foreground">User Consent Management</h2>
        <p className="text-xs text-muted">
          Grants stored in <code>consent_records</code>. Biometric ingest fails closed without a
          biometric grant (or an event-level consent flag).
        </p>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label className="text-xs text-muted mb-1 block">User ID</label>
            <input
              value={consentUserId}
              onChange={(e) => setConsentUserId(e.target.value)}
              placeholder="user_123"
              className="w-full bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground placeholder:text-muted focus:outline-none focus:border-brand-500"
            />
          </div>
          <div>
            <label className="text-xs text-muted mb-1 block">Consent type</label>
            <select
              value={consentType}
              onChange={(e) => setConsentType(e.target.value)}
              className="w-full bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground focus:outline-none focus:border-brand-500"
            >
              <option value="signal_collection">Signal collection</option>
              <option value="data_processing">Data processing</option>
              <option value="analytics">Analytics</option>
              <option value="biometric">Biometric (face / voice)</option>
            </select>
          </div>
        </div>
        <div className="flex gap-2">
          <button onClick={onGrantConsent} className="btn-primary text-sm">Grant Consent</button>
          <button onClick={onRevokeConsent} className="btn-ghost text-sm border border-border">Revoke Consent</button>
        </div>

        <div className="border-t border-border pt-4 space-y-2">
          <h3 className="text-xs font-medium text-muted uppercase tracking-wide">
            Recorded grants ({consentData?.count ?? 0})
          </h3>
          {consentsLoading && (
            <p className="text-xs text-muted">Loading consent records…</p>
          )}
          {!consentsLoading && consents.length === 0 && (
            <EmptyState
              icon={FileCheck}
              title="No consent records"
              description="Grant consent for a user ID to see it listed here."
            />
          )}
          {consents.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="text-left text-xs text-muted border-b border-border">
                    <th className="py-2 pr-3 font-medium">User</th>
                    <th className="py-2 pr-3 font-medium">Type</th>
                    <th className="py-2 pr-3 font-medium">Status</th>
                    <th className="py-2 font-medium">When</th>
                  </tr>
                </thead>
                <tbody>
                  {consents.map((row) => {
                    const active = row.granted && !row.revoked_at;
                    return (
                      <tr key={row.id} className="border-b border-border/60">
                        <td className="py-2 pr-3 text-foreground font-mono text-xs">{row.user_id}</td>
                        <td className="py-2 pr-3 text-foreground">{row.consent_type}</td>
                        <td className="py-2 pr-3">
                          <Badge variant={active ? "green" : "gray"}>
                            {active ? "granted" : "revoked"}
                          </Badge>
                        </td>
                        <td className="py-2 text-muted text-xs">
                          {formatDate(row.revoked_at ?? row.granted_at ?? row.created_at)}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      <div className="card p-5 space-y-4">
        <h2 className="text-sm font-medium text-foreground flex items-center gap-2">
          <FileDown className="w-4 h-4 text-brand-400" />
          Subject export (GDPR Article 15 / 20)
        </h2>
        <p className="text-xs text-muted">
          Download sessions, events (scores only — raw media never included), consent, and
          reputation for a subject ID. Tables: sessions, events, consent_records, reputation,
          reputation_events, org_attacker_signals (on delete).
        </p>
        <div className="flex gap-3">
          <input
            value={exportUserId}
            onChange={(e) => setExportUserId(e.target.value)}
            placeholder="user_id to export"
            className="flex-1 bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground placeholder:text-muted focus:outline-none focus:border-brand-500"
          />
          <button
            onClick={onExportUser}
            disabled={!exportUserId}
            className="btn-primary text-sm disabled:opacity-40"
          >
            Export JSON
          </button>
        </div>
      </div>

      <div className="card p-5 space-y-4 border-red-950/50">
        <h2 className="text-sm font-medium text-foreground flex items-center gap-2">
          <Trash2 className="w-4 h-4 text-red-400" />
          Right to Erasure (GDPR Article 17)
        </h2>
        <p className="text-xs text-muted">
          Permanently delete all data associated with a user. This action is irreversible and
          removes sessions, events, reputation, and consent records.
        </p>
        <div className="flex gap-3">
          <input
            value={deleteUserId}
            onChange={(e) => setDeleteUserId(e.target.value)}
            placeholder="user_id to delete"
            className="flex-1 bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground placeholder:text-muted focus:outline-none focus:border-red-500"
          />
          <button
            onClick={onDeleteUser}
            disabled={!deleteUserId}
            className="px-4 py-2 bg-red-900/30 hover:bg-red-900/50 border border-red-800 text-red-300 text-sm rounded-lg transition-colors disabled:opacity-40"
          >
            Delete All Data
          </button>
        </div>
      </div>

      <div className="card p-5">
        <h2 className="text-sm font-medium text-foreground flex items-center gap-2 mb-3">
          <FileDown className="w-4 h-4 text-muted-foreground" />
          Compliance Reports
        </h2>
        <p className="text-xs text-muted mb-4">
          Download audit logs and compliance reports for external review.
        </p>
        <a href="/audit" className="btn-ghost text-sm inline-flex items-center gap-1.5 border border-border">
          <FileDown className="w-3.5 h-3.5" />
          View Audit Logs
        </a>
      </div>
    </div>
  );
}
