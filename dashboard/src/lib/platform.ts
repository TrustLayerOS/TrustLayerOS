import { getAuthHeader } from "@/lib/auth";

const BASE = "/api/v1/platform";

async function request<T>(path: string): Promise<T> {
  const auth = getAuthHeader();
  const res = await fetch(path, {
    headers: {
      "Content-Type": "application/json",
      ...(auth ? { Authorization: auth } : {}),
    },
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: res.statusText }));
    throw new Error((err as { message?: string }).message ?? res.statusText);
  }
  return res.json() as Promise<T>;
}

export interface NamedCount {
  name: string;
  count: number;
}

export interface DayPoint {
  day: string;
  sessions: number;
  events: number;
}

export interface PlatformOverview {
  organizations: number;
  console_users: number;
  sessions_7d: number;
  events_7d: number;
  open_alerts: number;
  sessions_total: number;
  avg_trust?: number;
  avg_risk?: number;
  by_status: NamedCount[];
  by_type: NamedCount[];
  daily: DayPoint[];
}

export interface Tenant {
  id: string;
  name: string;
  plan: string;
  created_at: string;
  members: number;
  sessions_7d: number;
  events_7d: number;
  open_alerts: number;
  avg_trust?: number;
  avg_risk?: number;
}

export interface TenantSession {
  id: string;
  organization_id: string;
  org_name?: string;
  user_id?: string;
  type: string;
  status: string;
  recommendation?: string;
  top_reason?: string;
  trust_score?: number;
  risk_score?: number;
  created_at: string;
}

export interface TenantMember {
  id: string;
  user_id: string;
  email: string;
  name: string;
  role: string;
  joined_at: string;
}

export interface TenantDetail extends Tenant {
  recent_sessions: TenantSession[];
  team: TenantMember[];
}

export interface ConsoleUser {
  id: string;
  email: string;
  name: string;
  platform_admin: boolean;
  created_at: string;
  last_login_at?: string;
  orgs: number;
}

export interface EndUser {
  user_id: string;
  sessions: number;
  last_seen: string;
  avg_trust?: number;
  avg_risk?: number;
}

export interface PlatformEvent {
  id: string;
  session_id: string;
  organization_id: string;
  org_name?: string;
  type: string;
  summary?: string;
  data: Record<string, unknown>;
  timestamp: string;
}

export interface PlatformLog {
  id: string;
  organization_id: string;
  actor_id: string;
  actor_type: string;
  action: string;
  resource_type?: string;
  resource_id?: string;
  created_at: string;
}

export function platformOverview() {
  return request<PlatformOverview>(`${BASE}/overview`);
}

export function listTenants() {
  return request<{ tenants: Tenant[]; count: number }>(`${BASE}/tenants`);
}

export function getTenant(id: string) {
  return request<TenantDetail>(`${BASE}/tenants/${encodeURIComponent(id)}`);
}

export function listTenantEndUsers(id: string) {
  return request<{ users: EndUser[]; count: number }>(
    `${BASE}/tenants/${encodeURIComponent(id)}/users`
  );
}

export function listPlatformSessions(orgId?: string) {
  const q = orgId ? `?org_id=${encodeURIComponent(orgId)}&limit=80` : "?limit=80";
  return request<{ sessions: TenantSession[]; count: number }>(`${BASE}/sessions${q}`);
}

export function listPlatformEvents(params?: { orgId?: string; sessionId?: string; type?: string }) {
  const q = new URLSearchParams();
  if (params?.orgId) q.set("org_id", params.orgId);
  if (params?.sessionId) q.set("session_id", params.sessionId);
  if (params?.type) q.set("type", params.type);
  q.set("limit", "80");
  return request<{ events: PlatformEvent[]; count: number }>(`${BASE}/events?${q}`);
}

export function getPlatformSession(id: string) {
  return request<TenantSession>(`${BASE}/sessions/${encodeURIComponent(id)}`);
}

export function platformML() {
  return request<{
    ml: string;
    status: string;
    provider?: string;
    voice: string;
    models: { face: boolean; deepfake: boolean; liveness: boolean; voice: boolean };
  }>(`${BASE}/ml`);
}

export function listPlatformUsers() {
  return request<{ users: ConsoleUser[]; count: number }>(`${BASE}/users`);
}

export function listPlatformLogs(orgId?: string) {
  const q = orgId ? `?org_id=${encodeURIComponent(orgId)}&limit=100` : "?limit=100";
  return request<{ logs: PlatformLog[]; count: number }>(`${BASE}/logs${q}`);
}
