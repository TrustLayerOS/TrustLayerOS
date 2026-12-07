"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import useSWR, { useSWRConfig } from "swr";
import { FolderOpen, Plus, Activity } from "lucide-react";
import { createProject, listProjects } from "@/lib/api";
import { useProjectScope } from "@/components/project/ProjectScope";

function connectionLabel(lastUsedAt?: string) {
  if (!lastUsedAt) return "Waiting for first API request";
  const elapsed = Date.now() - new Date(lastUsedAt).getTime();
  return elapsed <= 5 * 60 * 1000 ? "Connected recently" : "Inactive";
}

function formatTime(value?: string) {
  if (!value) return "Never";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "Unknown" : date.toLocaleString();
}

export default function ProjectsPage() {
  const router = useRouter();
  const { organizationId } = useProjectScope();
  const { mutate } = useSWRConfig();
  const projectsKey = organizationId ? ["projects", organizationId] : null;
  const { data, error, isLoading } = useSWR(projectsKey, listProjects, {
    refreshInterval: 15000,
  });
  const [name, setName] = useState("");
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState("");

  async function submitProject(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedName = name.trim();
    if (!trimmedName) return;

    setCreating(true);
    setCreateError("");
    try {
      const project = await createProject(trimmedName);
      setName("");
      await mutate(projectsKey);
      router.push(`/projects/${encodeURIComponent(project.id)}`);
    } catch (err) {
      setCreateError(err instanceof Error ? err.message : "Project creation failed");
    } finally {
      setCreating(false);
    }
  }

  return (
    <div className="space-y-6 max-w-7xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Projects</h1>
        <p className="text-sm text-muted mt-0.5">
          Separate API keys, sessions, and analytics for each application.
        </p>
      </div>

      <form onSubmit={submitProject} className="card p-5 space-y-3">
        <h2 className="text-sm font-medium text-foreground">Create a project</h2>
        <div className="flex flex-col sm:flex-row gap-2">
          <input
            value={name}
            onChange={(event) => setName(event.target.value)}
            maxLength={120}
            placeholder="Project name (e.g. TejasVaij website)"
            className="input flex-1"
            aria-label="Project name"
          />
          <button
            type="submit"
            disabled={!name.trim() || creating}
            className="btn-primary text-sm disabled:opacity-50 inline-flex items-center justify-center gap-2"
          >
            <Plus className="w-4 h-4" />
            {creating ? "Creating…" : "Create project"}
          </button>
        </div>
        {createError && (
          <p role="alert" className="text-sm text-danger">{createError}</p>
        )}
      </form>

      {error && (
        <p role="alert" className="text-sm text-danger rounded-md border border-border bg-surface-2 px-3 py-2">
          {error instanceof Error ? error.message : "Failed to load projects"}
        </p>
      )}

      <section className="space-y-3">
        <h2 className="text-sm font-medium text-foreground">Your projects</h2>
        {isLoading ? (
          <div className="card p-6 text-sm text-muted">Loading projects…</div>
        ) : data?.projects.length ? (
          <div className="grid gap-3">
            {data.projects.map((project) => (
              <Link
                key={project.id}
                href={`/projects/${encodeURIComponent(project.id)}`}
                className="card p-5 flex flex-col gap-4 sm:flex-row sm:items-center hover:bg-surface-2 transition-colors"
              >
                <div className="flex min-w-0 flex-1 items-start gap-3">
                  <FolderOpen className="w-5 h-5 mt-0.5 text-brand-400 shrink-0" />
                  <div className="min-w-0">
                    <p className="font-medium text-foreground truncate">
                      {project.name}
                      {project.archived_at && <span className="ml-2 text-xs text-muted">(archived)</span>}
                    </p>
                    <p className="text-[11px] font-mono text-muted truncate">{project.id}</p>
                  </div>
                </div>
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 text-xs">
                  <div>
                    <p className="text-muted mb-1">Connection</p>
                    <p className="text-foreground inline-flex items-center gap-1.5">
                      <Activity className="w-3.5 h-3.5" />
                      {project.archived_at ? "Archived" : connectionLabel(project.last_used_at)}
                    </p>
                  </div>
                  <div>
                    <p className="text-muted mb-1">Public keys</p>
                    <p className="text-foreground">{project.public_key_count}</p>
                  </div>
                  <div>
                    <p className="text-muted mb-1">Sessions</p>
                    <p className="text-foreground">{project.session_count}</p>
                  </div>
                  <div>
                    <p className="text-muted mb-1">Page views (all time)</p>
                    <p className="text-foreground">{project.page_view_count.toLocaleString()}</p>
                  </div>
                  <div className="col-span-2 sm:col-span-3">
                    <p className="text-muted mb-1">Last API request</p>
                    <p className="text-foreground">{formatTime(project.last_used_at)}</p>
                  </div>
                </div>
              </Link>
            ))}
          </div>
        ) : (
          <div className="card p-6 text-sm text-muted">
            No projects yet. Create one, then generate a project-specific API key.
          </div>
        )}
      </section>
    </div>
  );
}
