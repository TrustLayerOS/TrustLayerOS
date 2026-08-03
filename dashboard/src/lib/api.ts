/**
 * API client for TrustLayerOS.
 * In the browser, calls go to /api/v1/* which Next.js proxies to the backend.
 */

const BASE = "/api/v1";
const ML_BASE = "/api/ml";

function getApiKey(): string {
  if (typeof window !== "undefined") {
    return localStorage.getItem("tl_api_key") ?? "";
  }
  return process.env["TRUSTLAYER_SECRET_KEY"] ?? "";
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const key = getApiKey();
  const res = await fetch(path, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(key ? { Authorization: `Bearer ${key}` } : {}),
      ...options.headers,
    },
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: res.statusText }));
    throw new Error((err as { message?: string }).message ?? res.statusText);
  }

  return res.json() as Promise<T>;
}

// ─── Sessions ────────────────────────────────────────────────────────────────

export interface SessionRow {
  id: string;
  organization_id: string;
  user_id?: string;
  type: string;
  status: string;
  risk_threshold: number;
  trust_score?: number;
  risk_score?: number;
  created_at: string;
  completed_at?: string;
}

export interface SessionsResponse {
  sessions: SessionRow[];
  count: number;
}

export function listSessions(params?: {
  status?: string;
  limit?: number;
  offset?: number;
}) {
  const q = new URLSearchParams();
  if (params?.status) q.set("status", params.status);
  if (params?.limit)  q.set("limit", String(params.limit));
  if (params?.offset) q.set("offset", String(params.offset));
  const qs = q.toString();
  return request<SessionsResponse>(`${BASE}/sessions${qs ? "?" + qs : ""}`);
}

// ─── Trust / Risk ─────────────────────────────────────────────────────────────

export interface TrustScoreData {
  trust_score: number;
  confidence: number;
  status: string;
  reasons: string[];
}

export interface RiskScoreData {
  risk_score: number;
  level: string;
  factors: string[];
  confidence: number;
  primary_factors: string[];
}

export interface EvaluationData {
  session_id: string;
  trust_score: TrustScoreData;
  risk_score: RiskScoreData;
  recommendation: string;
  explanation: string[];
}

export function getTrustScore(sessionId: string) {
  return request<TrustScoreData>(`${BASE}/trust/${sessionId}`);
}

export function getRiskScore(sessionId: string) {
  return request<RiskScoreData>(`${BASE}/risk/${sessionId}`);
}

export function evaluate(sessionId: string) {
  return request<EvaluationData>(`${BASE}/evaluate`, {
    method: "POST",
    body: JSON.stringify({ session_id: sessionId }),
  });
}

// ─── Alerts ───────────────────────────────────────────────────────────────────

export interface AlertData {
  id: string;
  organization_id: string;
  session_id?: string;
  user_id?: string;
  severity: "critical" | "high" | "medium" | "low";
  type: string;
  title: string;
  description?: string;
  risk_score?: number;
  signals: string[];
  status: "open" | "investigating" | "resolved";
  created_at: string;
  updated_at: string;
}

export interface AlertsResponse {
  alerts: AlertData[];
  count: number;
}

export function listAlerts(params?: { status?: string; limit?: number }) {
  const q = new URLSearchParams();
  if (params?.status) q.set("status", params.status);
  if (params?.limit)  q.set("limit", String(params.limit));
  const qs = q.toString();
  return request<AlertsResponse>(`${BASE}/alerts${qs ? "?" + qs : ""}`);
}

export function resolveAlert(
  alertId: string,
  body: { resolved_by?: string; notes?: string }
) {
  return request<{ resolved: boolean }>(`${BASE}/alerts/${alertId}/resolve`, {
    method: "POST",
    body: JSON.stringify(body),
  });
}

// ─── Policies ─────────────────────────────────────────────────────────────────

export interface PolicyCondition {
  field: string;
  operator: string;
  value: number;
}

export interface PolicyData {
  id: string;
  name: string;
  conditions: PolicyCondition[];
  condition_logic: string;
  action: string;
  priority: number;
  enabled: boolean;
  version: number;
  created_at: string;
}

export interface PoliciesResponse {
  policies: PolicyData[];
  count: number;
}

export function listPolicies() {
  return request<PoliciesResponse>(`${BASE}/policies`);
}

export function createPolicy(body: {
  name: string;
  conditions: PolicyCondition[];
  condition_logic?: string;
  action: string;
  priority?: number;
}) {
  return request<PolicyData>(`${BASE}/policies`, {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function deletePolicy(id: string) {
  return request<{ deleted: boolean }>(`${BASE}/policies/${id}`, {
    method: "DELETE",
  });
}

export function updatePolicy(
  id: string,
  body: Partial<{ name: string; enabled: boolean; action: string }>
) {
  return request<{ updated: boolean }>(`${BASE}/policies/${id}`, {
    method: "PUT",
    body: JSON.stringify(body),
  });
}

// ─── Webhooks ─────────────────────────────────────────────────────────────────

export interface WebhookData {
  id: string;
  url: string;
  events: string[];
  active: boolean;
  created_at: string;
}

export function listWebhooks() {
  return request<{ webhooks: WebhookData[]; count: number }>(`${BASE}/webhooks`);
}

export function createWebhook(url: string, events: string[]) {
  return request<WebhookData>(`${BASE}/webhooks`, {
    method: "POST",
    body: JSON.stringify({ url, events }),
  });
}

export function deleteWebhook(id: string) {
  return request<{ deleted: boolean }>(`${BASE}/webhooks/${id}`, {
    method: "DELETE",
  });
}

export function getWebhookDeliveries(
  webhookId: string,
  params?: { limit?: number }
) {
  const q = params?.limit ? `?limit=${params.limit}` : "";
  return request<{ deliveries: unknown[]; count: number }>(
    `${BASE}/webhooks/${webhookId}/deliveries${q}`
  );
}

// ─── Audit ────────────────────────────────────────────────────────────────────

export interface AuditEntry {
  id: string;
  actor_id: string;
  actor_type: string;
  action: string;
  resource_type?: string;
  resource_id?: string;
  ip_address?: string;
  created_at: string;
}

export function listAuditLogs(params?: { limit?: number; offset?: number }) {
  const q = new URLSearchParams();
  if (params?.limit)  q.set("limit", String(params.limit));
  if (params?.offset) q.set("offset", String(params.offset));
  const qs = q.toString();
  return request<{ logs: AuditEntry[]; count: number }>(
    `${BASE}/compliance/audit${qs ? "?" + qs : ""}`
  );
}

// ─── ML Models ────────────────────────────────────────────────────────────────

export interface ModelVersion {
  version: string;
  status: string;
  traffic_weight: number;
  precision_score?: number;
  recall_score?: number;
  f1_score?: number;
  auc_roc?: number;
  false_pos_rate?: number;
  created_at: string;
}

export interface ModelData {
  model_name: string;
  versions: ModelVersion[];
}

export function listModels() {
  return request<ModelData[]>(`${ML_BASE}/models`);
}

export function getModelMetrics() {
  return request<{ models: Record<string, unknown>; count: number }>(
    `${ML_BASE}/models/metrics/summary`
  );
}
