"use client";

import Link from "next/link";
import { useEffect, useState, type FormEvent } from "react";
import { useParams } from "next/navigation";
import useSWR, { useSWRConfig } from "swr";
import { Activity, Eye, KeyRound, ShieldCheck } from "lucide-react";
import { Badge, statusVariant } from "@/components/ui/Badge";
import { StatCard } from "@/components/ui/StatCard";
import {
  generateProjectKeys,
  getAnalyticsOverview,
  getPageViewAnalytics,
  getProject,
  listOperationalLogs,
  listProjectKeys,
  listSessions,
  archiveProject,
  renameProject,
  restoreProject,
  revokeApiKey,
} from "@/lib/api";
import { formatDate } from "@/lib/utils";
import { useProjectScope } from "@/components/project/ProjectScope";

function formatTime(value?: string) {
  if (!value) return "Never";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "Unknown" : date.toLocaleString();
}

function connectionLabel(lastUsedAt?: string) {
  if (!lastUsedAt) return "Waiting for first API request";
  return Date.now() - new Date(lastUsedAt).getTime() <= 5 * 60 * 1000
    ? "Connected recently"
    : "Inactive";
}

export default function ProjectDetailPage() {
  const { id: projectId } = useParams<{ id: string }>();
  const { organizationId, setProjectId } = useProjectScope();
  const { mutate } = useSWRConfig();
  const projectsKey = ["projects", organizationId];
  const projectKey = ["project", organizationId, projectId];
  const keysKey = ["project-keys", organizationId, projectId];
  const sessionsKey = ["project-sessions", organizationId, projectId];
  const analyticsKey = ["project-analytics", organizationId, projectId];
  const pageViewsKey = ["project-pageviews", organizationId, projectId];
  const { data: project, error: projectError } = useSWR(projectKey, () => getProject(projectId), {
    refreshInterval: 15000,
  });
  const { data: requestLogs, error: requestLogsError } = useSWR(
    project ? ["project-logs", organizationId, projectId] : null,
    () => listOperationalLogs({ project_id: projectId, limit: 10 })
  );
  const { data: keys } = useSWR(keysKey, () => listProjectKeys(projectId), {
    refreshInterval: 15000,
  });
  const { data: sessions } = useSWR(sessionsKey, () => listSessions({ project_id: projectId, limit: 10 }), {
    refreshInterval: (latest) => (latest?.scored ?? 0) > 0 ? 0 : 15000,
  });
  const { data: analytics } = useSWR(analyticsKey, () => getAnalyticsOverview(7, projectId));
  const { data: pageViews, error: pageViewsError } = useSWR(
    pageViewsKey,
    () => getPageViewAnalytics(30, projectId),
    { refreshInterval: 30000 }
  );
  const [keyName, setKeyName] = useState("");
  const [projectName, setProjectName] = useState("");
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState("");
  const [operationError, setOperationError] = useState("");
  const [operationBusy, setOperationBusy] = useState(false);
  const [newKeys, setNewKeys] = useState<{ public_key: string; secret_key: string } | null>(null);

  useEffect(() => setProjectId(projectId), [projectId, setProjectId]);

  async function submitProjectName(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!project) return;
    const trimmedName = (projectName || project.name).trim();
    if (!trimmedName || trimmedName === project.name) return;

    setOperationBusy(true);
    setOperationError("");
    try {
      await renameProject(projectId, trimmedName);
      setProjectName("");
      await Promise.all([mutate(projectKey), mutate(projectsKey)]);
    } catch (err) {
      setOperationError(err instanceof Error ? err.message : "Project update failed");
    } finally {
      setOperationBusy(false);
    }
  }

  async function toggleArchive() {
    if (!project) return;
    const action = project.archived_at ? "restore" : "archive";
    if (action === "archive" && !window.confirm(
      "Archive this project? Its API keys will be revoked. Existing sessions and page-view history will be retained."
    )) return;

    setOperationBusy(true);
    setOperationError("");
    try {
      if (action === "archive") {
        await archiveProject(projectId);
      } else {
        await restoreProject(projectId);
      }
      await Promise.all([mutate(projectKey), mutate(keysKey), mutate(projectsKey)]);
    } catch (err) {
      setOperationError(err instanceof Error ? err.message : `Project ${action} failed`);
    } finally {
      setOperationBusy(false);
    }
  }

  async function revokeKey(keyId: string) {
    if (!window.confirm("Revoke this API key? This cannot be undone.")) return;
    setOperationBusy(true);
    setOperationError("");
    try {
      await revokeApiKey(keyId);
      await Promise.all([mutate(keysKey), mutate(projectKey)]);
    } catch (err) {
      setOperationError(err instanceof Error ? err.message : "API key revocation failed");
    } finally {
      setOperationBusy(false);
    }
  }

  async function submitKey(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedName = keyName.trim();
    if (!trimmedName) return;

    setCreating(true);
    setError("");
    try {
      const generated = await generateProjectKeys(trimmedName, projectId);
      setNewKeys(generated);
      setKeyName("");
      await Promise.all([mutate(keysKey), mutate(projectKey)]);
    } catch (err) {
      setError(err instanceof Error ? err.message : "API key generation failed");
    } finally {
      setCreating(false);
    }
  }

  if (projectError) {
    return (
      <div role="alert" className="text-sm text-danger">
        {projectError instanceof Error ? projectError.message : "Project not found"}
      </div>
    );
  }

  if (!project) {
    return <div className="text-sm text-muted">Loading project…</div>;
  }

  const summary = analytics?.summary;
  const hasScoredSession = (sessions?.scored ?? 0) > 0;

  return (
    <div className="space-y-6 max-w-7xl">
      <div>
        <Link href="/projects" className="text-xs text-muted hover:text-foreground">
          ← All projects
        </Link>
        <h1 className="text-xl font-semibold text-foreground mt-2">
          {project.name}{project.archived_at ? " (archived)" : ""}
        </h1>
        <p className="text-xs font-mono text-muted mt-1">{project.id}</p>
        <p className="text-xs text-muted mt-2">
          Connection: {project.archived_at ? "Archived" : connectionLabel(project.last_used_at)} · Last API request: {formatTime(project.last_used_at)}
        </p>
        <div className="mt-4 flex flex-wrap gap-2">
          <Link href="/sessions" className="btn-secondary text-xs">Project sessions</Link>
          <Link href="/logs" className="btn-secondary text-xs">Project request logs</Link>
          <Link href="/analytics" className="btn-secondary text-xs">Project analytics</Link>
        </div>
      </div>

      {operationError && (
        <p role="alert" className="text-sm text-danger rounded-md border border-border bg-surface-2 px-3 py-2">
          {operationError}
        </p>
      )}

      {!project.archived_at && !hasScoredSession && (
        <section className="card overflow-hidden border-accent/30">
          <div className="border-b border-border p-5 sm:p-6">
            <p className="text-xs font-semibold uppercase tracking-[0.14em] text-accent">Project quick start</p>
            <h2 className="mt-1 text-lg font-semibold text-foreground">Connect your first integration</h2>
            <p className="mt-1 text-sm text-muted">
              This workspace is isolated from other projects. Use its secret key only on your server.
            </p>
            <div className="mt-4 grid gap-2 text-xs sm:grid-cols-3">
              <span className="rounded-lg bg-surface-2 px-3 py-2 text-success">1. Project created</span>
              <span className={`rounded-lg bg-surface-2 px-3 py-2 ${project.public_key_count > 0 ? "text-success" : "text-muted"}`}>
                {project.public_key_count > 0 ? "✓" : "2."} Generate project keys
              </span>
              <span className="rounded-lg bg-surface-2 px-3 py-2 text-muted">3. Complete first evaluation</span>
            </div>
          </div>
          <div className="grid gap-5 p-5 sm:p-6 lg:grid-cols-[1fr_auto] lg:items-end">
            <div className="space-y-3">
              <p className="text-xs font-medium text-foreground">Install the SDK</p>
              <pre className="overflow-x-auto rounded-lg border border-border bg-surface-2 p-3 text-xs text-foreground">
                <code>npm install @trustlayer/sdk</code>
              </pre>
              <p className="text-xs font-medium text-foreground">Create a server-side session</p>
              <pre className="overflow-x-auto rounded-lg border border-border bg-surface-2 p-3 text-xs leading-relaxed text-foreground">
                <code>{`import { TrustLayer } from "@trustlayer/sdk";

const trustLayer = TrustLayer.initialize({
  apiKey: process.env.TRUSTLAYER_SECRET_KEY!,
});
const session = await trustLayer.createSession({ type: "authentication" });`}</code>
              </pre>
              <p className="text-[11px] text-warning">
                Store the secret key in your server environment; never expose it in browser code.
              </p>
            </div>
            <Link
              href={project.public_key_count > 0 ? "/logs" : "#project-keys"}
              className="btn-primary shrink-0"
            >
              {project.public_key_count > 0 ? "Watch project logs" : "Generate project keys"}
            </Link>
          </div>
        </section>
      )}

      <section className="card p-5 space-y-3">
        <h2 className="text-sm font-medium text-foreground">Project settings</h2>
        <form onSubmit={submitProjectName} className="flex flex-col sm:flex-row gap-2">
          <input
            value={projectName || project.name}
            onChange={(event) => setProjectName(event.target.value)}
            maxLength={120}
            aria-label="Project name"
            className="input flex-1"
            disabled={Boolean(project.archived_at)}
          />
          <button
            type="submit"
            disabled={Boolean(project.archived_at) || operationBusy || !(projectName || project.name).trim() || (projectName || project.name).trim() === project.name}
            className="btn-primary text-sm disabled:opacity-50"
          >
            Save name
          </button>
          <button
            type="button"
            onClick={toggleArchive}
            disabled={operationBusy}
            className="btn-secondary text-sm disabled:opacity-50"
          >
            {operationBusy ? "Working…" : project.archived_at ? "Restore project" : "Archive project"}
          </button>
        </form>
        {project.archived_at && (
          <p className="text-xs text-muted">
            Archived projects keep their historical data. Existing keys stay revoked; generate new keys after restoring.
          </p>
        )}
      </section>

      <div className="grid grid-cols-2 lg:grid-cols-5 gap-4">
        <StatCard label="Sessions" value={project.session_count} icon={Activity} iconColor="text-foreground" />
        <StatCard label="Active public keys" value={project.public_key_count} icon={KeyRound} iconColor="text-foreground" />
        <StatCard
          label="Page views (30 days)"
          value={pageViewsError ? "unavailable" : pageViews ? pageViews.page_views.toLocaleString() : "…"}
          icon={Eye}
          iconColor="text-foreground"
        />
        <StatCard
          label="Mean trust score (7 days)"
          value={summary?.scored_sessions ? `${Math.round(summary.avg_trust)} / 100` : "—"}
          icon={ShieldCheck}
          iconColor="text-foreground"
        />
        <StatCard label="High-risk sessions" value={summary?.high_risk_sessions ?? "—"} icon={Activity} iconColor="text-foreground" />
      </div>
      <p className="text-xs text-muted -mt-4">
        Mean trust is the average 0–100 trust score across scored sessions in the last 7 days; it is not a site-wide visitor or human percentage.
      </p>

      <section id="project-keys" className="card p-5 space-y-4">
        <div>
          <h2 className="text-sm font-medium text-foreground">Website traffic · last {pageViews?.period_days ?? 30} days</h2>
          <p className="text-xs text-muted mt-1">Page views are separate from trust sessions. Only page paths and referrer origins are collected.</p>
        </div>
        {pageViewsError && (
          <p role="alert" className="text-sm text-danger">
            Unable to load page-view analytics: {pageViewsError instanceof Error ? pageViewsError.message : "request failed"}
          </p>
        )}
        {pageViews?.top_pages.length ? (
          <div className="divide-y divide-border">
            {pageViews.top_pages.map((page) => (
              <div key={page.path} className="py-2 flex items-center justify-between gap-4 text-xs">
                <span className="font-mono text-foreground break-all">{page.path}</span>
                <span className="text-muted whitespace-nowrap">{page.views.toLocaleString()} views</span>
              </div>
            ))}
          </div>
        ) : (
          <p className="text-xs text-muted">No page views recorded in this period yet.</p>
        )}
        {pageViews?.top_referrers.length ? (
          <div>
            <h3 className="text-xs font-medium text-foreground mb-2">Top referrer origins</h3>
            <div className="flex flex-wrap gap-2">
              {pageViews.top_referrers.map((referrer) => (
                <span key={referrer.origin} className="rounded border border-border px-2 py-1 text-xs text-muted">
                  {referrer.origin} · {referrer.views}
                </span>
              ))}
            </div>
          </div>
        ) : null}
      </section>

      <section className="card p-5 space-y-4">
        <div>
          <h2 className="text-sm font-medium text-foreground">Project API keys</h2>
          <p className="text-xs text-muted mt-1">
            Keys created here are scoped to this project. The dashboard never shows an existing secret key again.
          </p>
        </div>
        <form onSubmit={submitKey} className="flex flex-col sm:flex-row gap-2">
          <input
            value={keyName}
            onChange={(event) => setKeyName(event.target.value)}
            placeholder="Key name (e.g. Website production)"
            className="input flex-1"
            maxLength={120}
            aria-label="API key name"
            disabled={Boolean(project.archived_at)}
          />
          <button type="submit" disabled={!keyName.trim() || creating || Boolean(project.archived_at)} className="btn-primary text-sm disabled:opacity-50">
            {creating ? "Generating…" : "Generate key pair"}
          </button>
        </form>
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
        {newKeys && (
          <div className="rounded-lg border border-border bg-surface-2 p-4 space-y-3">
            <p className="text-xs text-amber-400">Copy the secret key now. It cannot be retrieved later.</p>
            <div>
              <p className="text-[11px] text-muted mb-1">Public key — browser-safe</p>
              <code className="block break-all text-xs text-foreground">{newKeys.public_key}</code>
            </div>
            <div>
              <p className="text-[11px] text-muted mb-1">Secret key — server only</p>
              <code className="block break-all text-xs text-foreground">{newKeys.secret_key}</code>
            </div>
          </div>
        )}
        <div className="divide-y divide-border">
          {(keys?.keys ?? []).map((key) => (
            <div key={key.id} className="py-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
              <span className="font-medium text-foreground">{key.name}</span>
              <span className="font-mono text-muted">{key.key_prefix}…</span>
              <Badge variant={key.revoked_at ? "gray" : "green"}>{key.revoked_at ? "revoked" : key.key_type}</Badge>
              <span className="text-muted">Last used {formatTime(key.last_used_at)}</span>
              {!key.revoked_at && (
                <button
                  type="button"
                  onClick={() => revokeKey(key.id)}
                  disabled={operationBusy}
                  className="text-danger hover:underline disabled:opacity-50"
                >
                  Revoke
                </button>
              )}
            </div>
          ))}
          {keys && keys.keys.length === 0 && (
            <p className="py-3 text-xs text-muted">No API keys are associated with this project yet.</p>
          )}
        </div>
      </section>

      <section className="card">
        <div className="px-5 py-4 border-b border-border flex items-center justify-between">
          <h2 className="text-sm font-medium text-foreground">Recent project sessions</h2>
          <Link href="/analytics" className="text-xs text-muted hover:text-foreground">
            Project analytics
          </Link>
        </div>
        <div className="divide-y divide-border">
          {(sessions?.sessions ?? []).map((session) => (
            <Link
              key={session.id}
              href={`/sessions/${encodeURIComponent(session.id)}`}
              className="flex flex-wrap items-center gap-3 px-5 py-3 hover:bg-surface-2"
            >
              <span className="flex-1 min-w-48 font-mono text-xs text-foreground">{session.id}</span>
              <span className="text-xs text-muted">{session.recommendation ?? "not scored"}</span>
              <Badge variant={statusVariant(session.status)}>{session.status}</Badge>
              <span className="text-[11px] text-muted">{formatDate(session.created_at)}</span>
            </Link>
          ))}
          {sessions && sessions.sessions.length === 0 && (
            <p className="px-5 py-6 text-center text-sm text-muted">
              No sessions recorded for this project yet. Session data appears when an SDK request is made with one of its keys.
            </p>
          )}
        </div>
      </section>

      <section className="card">
        <div className="px-5 py-4 border-b border-border flex items-center justify-between">
          <div>
            <h2 className="text-sm font-medium text-foreground">Project request logs</h2>
            <p className="mt-1 text-xs text-muted">HTTP activity captured for this project</p>
          </div>
          <Link href="/logs" className="text-xs text-muted hover:text-foreground">View all logs</Link>
        </div>
        {requestLogsError ? (
          <p role="alert" className="px-5 py-4 text-sm text-danger">
            Unable to load project logs: {requestLogsError instanceof Error ? requestLogsError.message : "request failed"}
          </p>
        ) : requestLogs?.logs.length ? (
          <div className="divide-y divide-border">
            {requestLogs.logs.slice(0, 8).map((entry) => (
              <div key={entry.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 px-5 py-3 text-xs">
                <span className="text-muted whitespace-nowrap">{formatDate(entry.created_at)}</span>
                <span className="font-mono text-foreground">{entry.method} {entry.route}</span>
                <span className={entry.status >= 400 ? "text-danger" : "text-success"}>{entry.status}</span>
                <span className="text-muted">{entry.reason}</span>
              </div>
            ))}
          </div>
        ) : (
          <p className="px-5 py-6 text-center text-sm text-muted">
            No project request logs yet. Older organization-level logs without project attribution remain in All projects.
          </p>
        )}
      </section>
    </div>
  );
}
