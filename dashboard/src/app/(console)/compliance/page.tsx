"use client";

import { useState } from "react";
import useSWR from "swr";
import { Lock, Trash2, ShieldCheck, FileDown } from "lucide-react";

const BASE = "/api/v1";

function getKey() {
  return typeof window !== "undefined" ? localStorage.getItem("tl_api_key") ?? "" : "";
}

async function req<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const res = await fetch(path, {
    ...opts,
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${getKey()}`,
      ...opts.headers,
    },
  });
  if (!res.ok) throw new Error(res.statusText);
  return res.json() as Promise<T>;
}

interface RetentionPolicy {
  session_retention_days: number;
  event_retention_days: number;
  audit_retention_days: number;
}

export default function CompliancePage() {
  const { data: retention, mutate: mutateRetention } = useSWR<RetentionPolicy>(
    "retention",
    () => req<RetentionPolicy>(`${BASE}/compliance/retention`)
  );

  const [retForm, setRetForm] = useState<RetentionPolicy>({
    session_retention_days: 90,
    event_retention_days: 90,
    audit_retention_days: 365,
  });

  const [deleteUserId, setDeleteUserId] = useState("");
  const [consentUserId, setConsentUserId] = useState("");
  const [consentType, setConsentType] = useState("signal_collection");
  const [message, setMessage] = useState("");

  // Sync form with fetched data
  if (retention && retForm.session_retention_days === 90 && retention.session_retention_days !== 90) {
    setRetForm(retention);
  }

  async function saveRetention() {
    await req(`${BASE}/compliance/retention`, {
      method: "PUT",
      body: JSON.stringify(retForm),
    });
    await mutateRetention();
    setMessage("Retention policy updated.");
    setTimeout(() => setMessage(""), 3000);
  }

  async function grantConsent() {
    if (!consentUserId) return;
    await req(`${BASE}/compliance/consent`, {
      method: "POST",
      body: JSON.stringify({ user_id: consentUserId, consent_type: consentType }),
    });
    setMessage(`Consent granted for ${consentUserId}`);
    setTimeout(() => setMessage(""), 3000);
  }

  async function revokeConsent() {
    if (!consentUserId) return;
    await req(`${BASE}/compliance/consent`, {
      method: "DELETE",
      body: JSON.stringify({ user_id: consentUserId, consent_type: consentType }),
    });
    setMessage(`Consent revoked for ${consentUserId}`);
    setTimeout(() => setMessage(""), 3000);
  }

  async function deleteUser() {
    if (!deleteUserId) return;
    if (!confirm(`Permanently delete ALL data for user "${deleteUserId}"? This cannot be undone.`)) return;
    await req(`${BASE}/compliance/users/${deleteUserId}`, { method: "DELETE" });
    setMessage(`All data for "${deleteUserId}" deleted.`);
    setDeleteUserId("");
    setTimeout(() => setMessage(""), 5000);
  }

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

      {/* Compliance badges */}
      <div className="flex flex-wrap gap-3">
        {["SOC 2 (planned)", "GDPR", "HIPAA (planned)", "ISO 27001 (planned)"].map((c) => (
          <div key={c} className="flex items-center gap-1.5 px-3 py-2 rounded-lg bg-surface-2 border border-border">
            <ShieldCheck className="w-3.5 h-3.5 text-brand-400" />
            <span className="text-xs text-foreground">{c}</span>
          </div>
        ))}
      </div>

      {/* Data Retention */}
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
            { key: "event_retention_days"   as const, label: "Events (days)" },
            { key: "audit_retention_days"   as const, label: "Audit logs (days)" },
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
        <button onClick={saveRetention} className="btn-primary text-sm">
          Save Retention Policy
        </button>
      </div>

      {/* Consent Management */}
      <div className="card p-5 space-y-4">
        <h2 className="text-sm font-medium text-foreground">User Consent Management</h2>
        <p className="text-xs text-muted">
          Grant or revoke user consent for signal collection and data processing.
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
            </select>
          </div>
        </div>
        <div className="flex gap-2">
          <button onClick={grantConsent} className="btn-primary text-sm">Grant Consent</button>
          <button onClick={revokeConsent} className="btn-ghost text-sm border border-border">Revoke Consent</button>
        </div>
      </div>

      {/* GDPR Deletion */}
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
            onClick={deleteUser}
            disabled={!deleteUserId}
            className="px-4 py-2 bg-red-900/30 hover:bg-red-900/50 border border-red-800 text-red-300 text-sm rounded-lg transition-colors disabled:opacity-40"
          >
            Delete All Data
          </button>
        </div>
      </div>

      {/* Export */}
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
