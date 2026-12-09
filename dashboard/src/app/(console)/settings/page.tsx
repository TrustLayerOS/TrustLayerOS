"use client";

import { useState } from "react";
import Link from "next/link";
import useSWR from "swr";
import { Key, RefreshCw, Eye, EyeOff, Copy, CheckCheck } from "lucide-react";
import { useAuth } from "@/components/auth/AuthProvider";
import { getAuthHeader, getApiKey, setApiKey as persistApiKey } from "@/lib/auth";
import { listProjects } from "@/lib/api";

export default function SettingsPage() {
  const { session } = useAuth();
  const [apiKey, setApiKey] = useState(() => getApiKey());
  const [newKeyName, setNewKeyName] = useState("");
  const [showKey, setShowKey] = useState(false);
  const [copied, setCopied] = useState(false);
  const [generating, setGenerating] = useState(false);
  const [error, setError] = useState("");
  const [generatedKeys, setGeneratedKeys] = useState<{
    public_key: string;
    secret_key: string;
  } | null>(null);
  const [projectId, setProjectId] = useState("");
  const projectsKey = session?.organization.id
    ? ["projects", session.organization.id]
    : null;
  const { data: projectData } = useSWR(projectsKey, listProjects);

  function saveKey(k: string) {
    setApiKey(k);
    persistApiKey(k);
  }

  async function generateKeys() {
    if (!newKeyName || !projectId) return;
    setGenerating(true);
    setError("");
    try {
      const auth = getAuthHeader();
      const res = await fetch("/api/v1/auth/keys", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          ...(auth ? { Authorization: auth } : {}),
        },
        body: JSON.stringify({ name: newKeyName, project_id: projectId }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.message || "Failed to generate keys");
      setGeneratedKeys(data);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Failed to generate keys. Admin or Developer role required."
      );
    } finally {
      setGenerating(false);
    }
  }

  async function copy(text: string) {
    await navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  }

  return (
    <div className="space-y-6 max-w-2xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Settings</h1>
        <p className="text-sm text-muted mt-0.5">
          Account, API keys, and dashboard configuration
        </p>
      </div>

      {session && (
        <div className="card p-5 space-y-2">
          <h2 className="text-sm font-medium text-foreground">Signed in</h2>
          <p className="text-sm text-foreground">{session.user.name}</p>
          <p className="text-xs text-muted">{session.user.email}</p>
          <p className="text-xs text-muted">
            {session.organization.name} · {session.role}
          </p>
        </div>
      )}

      <div className="card p-5 space-y-3">
        <h2 className="text-sm font-medium text-foreground flex items-center gap-2">
          <Key className="w-4 h-4 text-brand-400" />
          Optional API Key override
        </h2>
        <p className="text-xs text-muted">
          When signed in, your session JWT is used automatically. Paste a{" "}
          <code className="text-muted-foreground">tl_secret_*</code> key here only for
          local API-key-only access.
        </p>
        <div className="flex gap-2">
          <div className="relative flex-1">
            <input
              type={showKey ? "text" : "password"}
              value={apiKey}
              onChange={(e) => saveKey(e.target.value)}
              placeholder="tl_secret_..."
              className="input w-full pr-8"
            />
            <button
              onClick={() => setShowKey(!showKey)}
              className="absolute right-2 top-1/2 -translate-y-1/2 text-muted hover:text-foreground"
            >
              {showKey ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
            </button>
          </div>
          <div className="flex flex-col sm:flex-row sm:items-center gap-2">
            <label htmlFor="api-key-project" className="text-xs text-muted">Project</label>
            <select
              id="api-key-project"
              value={projectId}
              onChange={(event) => setProjectId(event.target.value)}
              className="input flex-1"
              disabled={!projectData?.projects.length}
            >
              <option value="" disabled>
                {projectData?.projects.length ? "Choose a project" : "Create a project first"}
              </option>
              {projectData?.projects.map((project) => (
                <option key={project.id} value={project.id}>{project.name}</option>
              ))}
            </select>
            <Link href="/projects" className="text-xs text-muted hover:text-foreground">
              Manage projects
            </Link>
          </div>
          <button
            onClick={() => copy(apiKey)}
            className="p-2 bg-surface-2 hover:bg-surface-hover rounded-lg text-muted-foreground transition-colors"
            title="Copy"
          >
            {copied ? (
              <CheckCheck className="w-4 h-4 text-emerald-400" />
            ) : (
              <Copy className="w-4 h-4" />
            )}
          </button>
        </div>
      </div>

      <div className="card p-5 space-y-4">
        <h2 className="text-sm font-medium text-foreground flex items-center gap-2">
          <RefreshCw className="w-4 h-4 text-brand-400" />
          Generate New API Key Pair
        </h2>
        <p className="text-xs text-muted">
          Creates a public + secret key pair for SDK integrations. Admin or
          Developer role required. Choose a project first; keys are never created
          for an implicit default project. Store the secret key securely — shown once.
        </p>
        {error && (
          <p className="text-sm text-danger rounded-md border border-border bg-surface-2 px-3 py-2">
            {error}
          </p>
        )}
        <div className="flex gap-2">
          <input
            value={newKeyName}
            onChange={(e) => setNewKeyName(e.target.value)}
            placeholder="Key name (e.g. Production)"
            className="input flex-1"
          />
          <button
            onClick={generateKeys}
            disabled={!newKeyName || !projectId || generating}
            className="btn-primary text-sm disabled:opacity-50"
          >
            {generating ? "Generating…" : "Generate"}
          </button>
        </div>

        {generatedKeys && (
          <div className="bg-surface-2 rounded-xl p-4 space-y-3">
            <p className="text-xs font-medium text-amber-400">
              Save the secret key — it won&apos;t be shown again
            </p>
            {[
              { label: "Public key (tl_public_)", value: generatedKeys.public_key },
              { label: "Secret key (tl_secret_)", value: generatedKeys.secret_key },
            ].map((k) => (
              <div key={k.label}>
                <p className="text-xs text-muted mb-1">{k.label}</p>
                <div className="flex gap-2">
                  <code className="flex-1 text-xs text-foreground bg-black/30 px-3 py-2 rounded-lg font-mono break-all">
                    {k.value}
                  </code>
                  <button
                    onClick={() => copy(k.value)}
                    className="p-2 bg-surface-2 rounded-lg text-muted-foreground shrink-0"
                  >
                    <Copy className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="card p-5 space-y-3">
        <h2 className="text-sm font-medium text-foreground">Backend Connection</h2>
        <div className="grid grid-cols-2 gap-3 text-xs">
          <div className="bg-surface-2 rounded-lg p-3">
            <p className="text-muted mb-1">API URL</p>
            <p className="text-foreground font-mono">localhost:8080</p>
          </div>
          <div className="bg-surface-2 rounded-lg p-3">
            <p className="text-muted mb-1">Mailpit UI</p>
            <p className="text-foreground font-mono">localhost:8025</p>
          </div>
        </div>
      </div>
    </div>
  );
}
