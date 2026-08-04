"use client";

import { FormEvent, useCallback, useEffect, useState } from "react";
import { Mail, Trash2, UserPlus, Users } from "lucide-react";
import { useAuth } from "@/components/auth/AuthProvider";
import { canManageTeam, getAuthHeader, roleLabel, type Role } from "@/lib/auth";
import { formatDate } from "@/lib/utils";

interface Member {
  id: string;
  user_id: string;
  role: Role;
  joined_at: string;
  user_email: string;
  user_name: string;
}

interface Invitation {
  id: string;
  email: string;
  role: Role;
  status: string;
  expires_at: string;
  created_at: string;
  inviter_name?: string;
}

const ROLES: Role[] = ["admin", "developer", "analyst", "viewer"];

export default function TeamPage() {
  const { session } = useAuth();
  const isAdmin = canManageTeam(session?.role);

  const [members, setMembers] = useState<Member[]>([]);
  const [invites, setInvites] = useState<Invitation[]>([]);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<Role>("developer");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    const headers = { Authorization: getAuthHeader() };
    const [mRes, iRes] = await Promise.all([
      fetch("/api/v1/org/members", { headers }),
      isAdmin
        ? fetch("/api/v1/org/invites", { headers })
        : Promise.resolve(null),
    ]);
    if (mRes.ok) {
      const data = await mRes.json();
      setMembers(data.members ?? []);
    }
    if (iRes?.ok) {
      const data = await iRes.json();
      setInvites(data.invitations ?? []);
    }
  }, [isAdmin]);

  useEffect(() => {
    load().catch(() => setError("Failed to load team"));
  }, [load]);

  async function invite(e: FormEvent) {
    e.preventDefault();
    setError("");
    setNotice("");
    setLoading(true);
    try {
      const res = await fetch("/api/v1/org/invites", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: getAuthHeader(),
        },
        body: JSON.stringify({ email, role }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.message || "Invite failed");
      setEmail("");
      if (data.email_sent) {
        setNotice("Invitation emailed. Check Mailpit at http://localhost:8025");
      } else {
        setNotice(
          data.warning ||
            `Invite created. Share this link: ${data.accept_url ?? ""}`
        );
      }
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Invite failed");
    } finally {
      setLoading(false);
    }
  }

  async function updateRole(memberId: string, nextRole: Role) {
    const res = await fetch(`/api/v1/org/members/${memberId}`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
        Authorization: getAuthHeader(),
      },
      body: JSON.stringify({ role: nextRole }),
    });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      setError(data.message || "Failed to update role");
      return;
    }
    await load();
  }

  async function removeMember(memberId: string) {
    if (!confirm("Remove this member from the organization?")) return;
    const res = await fetch(`/api/v1/org/members/${memberId}`, {
      method: "DELETE",
      headers: { Authorization: getAuthHeader() },
    });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      setError(data.message || "Failed to remove member");
      return;
    }
    await load();
  }

  async function revokeInvite(id: string) {
    const res = await fetch(`/api/v1/org/invites/${id}`, {
      method: "DELETE",
      headers: { Authorization: getAuthHeader() },
    });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      setError(data.message || "Failed to revoke invite");
      return;
    }
    await load();
  }

  return (
    <div className="space-y-6 max-w-3xl">
      <div>
        <h1 className="text-xl font-semibold text-white">Team</h1>
        <p className="text-sm text-zinc-500 mt-0.5">
          {session?.organization.name ?? "Organization"} · manage members and roles
        </p>
      </div>

      {error && (
        <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
          {error}
        </p>
      )}
      {notice && (
        <p className="text-sm text-emerald-400 bg-emerald-950/30 border border-emerald-900/40 rounded-lg px-3 py-2">
          {notice}
        </p>
      )}

      {isAdmin && (
        <div className="card p-5 space-y-4">
          <h2 className="text-sm font-medium text-white flex items-center gap-2">
            <UserPlus className="w-4 h-4 text-brand-400" />
            Invite teammate
          </h2>
          <form onSubmit={invite} className="flex flex-col sm:flex-row gap-2">
            <input
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="colleague@company.com"
              className="flex-1 bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-2 text-sm text-zinc-100 focus:outline-none focus:border-brand-500"
            />
            <select
              value={role}
              onChange={(e) => setRole(e.target.value as Role)}
              className="bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-2 text-sm text-zinc-200 focus:outline-none focus:border-brand-500"
            >
              {ROLES.map((r) => (
                <option key={r} value={r}>
                  {roleLabel(r)}
                </option>
              ))}
            </select>
            <button
              type="submit"
              disabled={loading}
              className="btn-primary disabled:opacity-50"
            >
              {loading ? "Sending…" : "Send invite"}
            </button>
          </form>
          <p className="text-[11px] text-zinc-600">
            Emails go through Mailpit in development — open{" "}
            <a
              href="http://localhost:8025"
              target="_blank"
              rel="noreferrer"
              className="text-zinc-400 underline"
            >
              localhost:8025
            </a>
          </p>
        </div>
      )}

      <div className="card overflow-hidden">
        <div className="px-5 py-3 border-b border-zinc-800 flex items-center gap-2">
          <Users className="w-4 h-4 text-zinc-500" />
          <h2 className="text-sm font-medium text-white">Members</h2>
          <span className="text-xs text-zinc-600 ml-auto">{members.length}</span>
        </div>
        <ul className="divide-y divide-zinc-800">
          {members.map((m) => (
            <li
              key={m.id}
              className="px-5 py-3 flex items-center gap-3 text-sm"
            >
              <div className="w-8 h-8 rounded-full bg-brand-600/80 flex items-center justify-center text-xs font-medium text-white shrink-0">
                {(m.user_name || m.user_email || "?").charAt(0).toUpperCase()}
              </div>
              <div className="min-w-0 flex-1">
                <p className="text-zinc-200 truncate">{m.user_name}</p>
                <p className="text-xs text-zinc-500 truncate">{m.user_email}</p>
              </div>
              {isAdmin && m.user_id !== session?.user.id ? (
                <select
                  value={m.role}
                  onChange={(e) => updateRole(m.id, e.target.value as Role)}
                  className="bg-zinc-900 border border-zinc-700 rounded-lg px-2 py-1 text-xs text-zinc-300"
                >
                  {ROLES.map((r) => (
                    <option key={r} value={r}>
                      {roleLabel(r)}
                    </option>
                  ))}
                </select>
              ) : (
                <span className="badge badge-blue">{roleLabel(m.role)}</span>
              )}
              {isAdmin && m.user_id !== session?.user.id && (
                <button
                  onClick={() => removeMember(m.id)}
                  className="p-1.5 text-zinc-500 hover:text-red-400"
                  title="Remove"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              )}
            </li>
          ))}
          {members.length === 0 && (
            <li className="px-5 py-8 text-center text-sm text-zinc-600">
              No members yet
            </li>
          )}
        </ul>
      </div>

      {isAdmin && (
        <div className="card overflow-hidden">
          <div className="px-5 py-3 border-b border-zinc-800 flex items-center gap-2">
            <Mail className="w-4 h-4 text-zinc-500" />
            <h2 className="text-sm font-medium text-white">Pending invites</h2>
          </div>
          <ul className="divide-y divide-zinc-800">
            {invites.map((inv) => (
              <li
                key={inv.id}
                className="px-5 py-3 flex items-center gap-3 text-sm"
              >
                <div className="min-w-0 flex-1">
                  <p className="text-zinc-200 truncate">{inv.email}</p>
                  <p className="text-xs text-zinc-500">
                    {roleLabel(inv.role)} · expires {formatDate(inv.expires_at)}
                  </p>
                </div>
                <button
                  onClick={() => revokeInvite(inv.id)}
                  className="text-xs text-zinc-500 hover:text-red-400"
                >
                  Revoke
                </button>
              </li>
            ))}
            {invites.length === 0 && (
              <li className="px-5 py-8 text-center text-sm text-zinc-600">
                No pending invitations
              </li>
            )}
          </ul>
        </div>
      )}
    </div>
  );
}
