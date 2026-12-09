/**
 * API client for TrustLayerOS.
 * In the browser, calls go to /api/v1/* which Next.js proxies to the backend.
 */

import { clearAuth, getAuthHeader, getToken } from "@/lib/auth";

const BASE = "/api/v1";

function eventNonce(): string {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) {
    return crypto.randomUUID();
  }
  return `tl-${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const auth = getAuthHeader();
  const needsNonce = path.includes("/events");
  const res = await fetch(path, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(auth ? { Authorization: auth } : {}),
      ...(needsNonce ? { "X-TrustLayer-Nonce": eventNonce() } : {}),
      ...options.headers,
    },
  });

  if (res.status === 401 && getToken()) {
    clearAuth();
    window.location.replace("/login");
  }

  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: res.statusText }));
    throw new Error((err as { message?: string }).message ?? res.statusText);
  }

  return res.json() as Promise<T>;
}

export interface ProjectData {
  id: string;
  organization_id: string;
  name: string;
  created_at: string;
  archived_at?: string;
  public_key_count: number;
  session_count: number;
  page_view_count: number;
  last_used_at?: string;
  last_session_at?: string;
}

export interface ProjectKeyData {
  id: string;
  project_id?: string;
  name: string;
  key_prefix: string;
  key_type: "public" | "secret";
  created_at: string;
  last_used_at?: string;
  revoked_at?: string;
}

export interface GeneratedKeyPair {
  public_key: string;
  secret_key: string;
  project_id: string;
  name: string;
}

export function listProjects() {
  return request<{ projects: ProjectData[]; count: number }>(`${BASE}/projects`);
}

export function getProject(projectId: string) {
  return request<ProjectData>(`${BASE}/projects/${encodeURIComponent(projectId)}`);
}

export function createProject(name: string) {
  return request<ProjectData>(`${BASE}/projects`, {
    method: "POST",
    body: JSON.stringify({ name }),
  });
}

export function renameProject(projectId: string, name: string) {
  return request<ProjectData>(`${BASE}/projects/${encodeURIComponent(projectId)}`, {
    method: "PUT",
    body: JSON.stringify({ name }),
  });
}

export function archiveProject(projectId: string) {
  return request<{ archived: boolean; id: string }>(
    `${BASE}/projects/${encodeURIComponent(projectId)}`,
    { method: "DELETE" }
  );
}

export function restoreProject(projectId: string) {
  return request<{ restored: boolean; id: string }>(
    `${BASE}/projects/${encodeURIComponent(projectId)}/restore`,
    { method: "POST" }
  );
}

export function listProjectKeys(projectId: string) {
  const q = new URLSearchParams({ project_id: projectId });
  return request<{ keys: ProjectKeyData[]; count: number }>(
    `${BASE}/auth/keys?${q.toString()}`
  );
}

export function generateProjectKeys(name: string, projectId: string) {
  return request<GeneratedKeyPair>(`${BASE}/auth/keys`, {
    method: "POST",
    body: JSON.stringify({ name, project_id: projectId }),
  });
}

export function revokeApiKey(keyId: string) {
  return request<{ revoked: boolean; id: string }>(
    `${BASE}/auth/keys/${encodeURIComponent(keyId)}`,
    { method: "DELETE" }
  );
}

// ─── Sessions ────────────────────────────────────────────────────────────────

export interface SessionRow {
  id: string;
  organization_id: string;
  project_id?: string;
  user_id?: string;
  type: string;
  status: string;
  risk_threshold: number;
  trust_score?: number;
  risk_score?: number;
  created_at: string;
  completed_at?: string;
  modules?: string[];
  recommendation?: string;
  top_reason?: string;
}

export interface SessionsResponse {
  sessions: SessionRow[];
  count: number;
  active?: number;
  scored?: number;
  shields?: { bot: number; agent: number; deepfake: number };
  risk_buckets?: { low: number; moderate: number; high: number; critical: number };
}

export function listSessions(params?: {
  status?: string;
  project_id?: string;
  limit?: number;
  offset?: number;
}) {
  const q = new URLSearchParams();
  if (params?.status) q.set("status", params.status);
  if (params?.project_id) q.set("project_id", params.project_id);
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
  human_probability: number;
  deepfake_risk: number;
  integrity_score: number;
  recommendation: string;
  reasons: string[];
  confidence: number;
  trust_score: TrustScoreData;
  risk_score: RiskScoreData;
  explanation: string[];
  field_provenance?: FieldProvenance[];
  modules?: {
    interview?: {
      integrity_score: number;
      ai_assistance_probability: number;
      identity_consistency: number;
      risk_factors: string[];
      recommendation: string;
    };
    deepfake?: {
      deepfake_probability: number;
      confidence: number;
      status: string;
      replay_risk?: number;
      voice_clone_risk?: number;
      temporal_risk?: number;
      lip_sync_risk?: number;
      av_sync_risk?: number;
      liveness_passed?: boolean;
      face_match?: number;
      /** onnx | mixed | heuristic_fallback */
      implementation?: string;
      reasons?: string[];
    };
    bot?: {
      bot_probability: number;
      human_probability: number;
      is_bot: boolean;
      confidence: number;
      signals: string[];
    };
    fraud?: {
      fraud_probability: number;
      risk_score: number;
      factors: string[];
    };
    anomaly?: {
      anomaly_score: number;
      is_anomaly: boolean;
      deviations: string[];
    };
    spam?: {
      spam_probability: number;
      spam_score: number;
      is_spam: boolean;
      signals: string[];
      action: string;
    };
    agent?: {
      implementation?: string;
      trust_score: number;
      is_authorized: boolean;
      owner_verified: boolean;
      behavior_risk: number;
      permission_violations: string[];
      recommendation: string;
      signals: string[];
    };
  };
}

export function getSession(sessionId: string) {
  return request<{
    id: string;
    organization_id: string;
    user_id?: string;
    type: string;
    status: string;
    modules?: string[];
    risk_threshold: number;
    created_at: string;
    completed_at?: string;
    metadata?: Record<string, unknown>;
  }>(`${BASE}/sessions/${sessionId}`);
}

export interface SignalEvent {
  id: string;
  session_id: string;
  project_id?: string;
  type: string;
  timestamp: string;
  summary: string;
  data: Record<string, unknown>;
}

export function listSessionEvents(sessionId: string) {
  return request<{ events: SignalEvent[]; count: number }>(
    `${BASE}/sessions/${encodeURIComponent(sessionId)}/events`
  );
}

export function listSignals(type?: string, projectId?: string) {
  const q = new URLSearchParams({ limit: "80" });
  if (type) q.set("type", type);
  if (projectId) q.set("project_id", projectId);
  return request<{ events: SignalEvent[]; count: number }>(`${BASE}/events?${q.toString()}`);
}

export interface MLRuntime {
  ml: "up" | "down" | string;
  status: string;
  provider?: string;
  voice: string;
  models: {
    face: boolean;
    deepfake: boolean;
    liveness: boolean;
    voice: boolean;
    face_embed?: boolean;
    speaker?: boolean;
  };
}

export function getModelRuntime() {
  return request<MLRuntime>(`${BASE}/models/runtime`);
}

export function getTrustScore(sessionId: string) {
  return request<TrustScoreData>(`${BASE}/trust/${sessionId}`);
}

export function getRiskScore(sessionId: string) {
  return request<RiskScoreData>(`${BASE}/risk/${sessionId}`);
}

export function reviewSession(sessionId: string, label: "false_positive" | "confirmed", note?: string) {
  return request<{ session_id: string; label: string }>(`${BASE}/sessions/${sessionId}/review`, {
    method: "POST",
    body: JSON.stringify({ label, note: note ?? "" }),
  });
}

export interface ReviewRow {
  session_id: string;
  type: string;
  label: string;
  note?: string;
  reviewed_at?: string;
  recommendation?: string;
}

export function createSession(body: { type: string; modules: string[]; metadata?: Record<string, string> }) {
  return request<{ id: string }>(`${BASE}/sessions`, {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function sendEvent(sessionId: string, type: string, data: Record<string, unknown>) {
  return request<{ accepted: boolean }>(`${BASE}/events`, {
    method: "POST",
    body: JSON.stringify({ session_id: sessionId, type, data }),
  });
}

export function exportReviews() {
  return request<{ reviews: ReviewRow[]; count: number }>(`${BASE}/reviews/export`);
}

export function evaluate(sessionId: string, modules?: string[]) {
  return request<EvaluationData>(`${BASE}/evaluate`, {
    method: "POST",
    body: JSON.stringify({ session_id: sessionId, modules }),
  });
}

// ─── Alerts ───────────────────────────────────────────────────────────────────

export interface AlertData {
  id: string;
  organization_id: string;
  project_id?: string;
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

export function listAlerts(params?: { status?: string; limit?: number; project_id?: string }) {
  const q = new URLSearchParams();
  if (params?.status) q.set("status", params.status);
  if (params?.limit)  q.set("limit", String(params.limit));
  if (params?.project_id) q.set("project_id", params.project_id);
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
  body: Partial<{
    name: string;
    conditions: PolicyCondition[];
    condition_logic: string;
    enabled: boolean;
    action: string;
    priority: number;
  }>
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

export interface OperationalLog {
  id: string;
  project_id?: string;
  method: string;
  route: string;
  status: number;
  reason: string;
  created_at: string;
}

export function listOperationalLogs(params?: { limit?: number; offset?: number; project_id?: string }) {
  const q = new URLSearchParams();
  if (params?.limit) q.set("limit", String(params.limit));
  if (params?.offset) q.set("offset", String(params.offset));
  if (params?.project_id) q.set("project_id", params.project_id);
  const qs = q.toString();
  return request<{ logs: OperationalLog[]; count: number }>(
    `${BASE}/logs${qs ? "?" + qs : ""}`
  );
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

// ─── Compliance / consent ─────────────────────────────────────────────────────

export interface ConsentRecord {
  id: string;
  user_id: string;
  consent_type: string;
  granted: boolean;
  ip_address?: string;
  user_agent?: string;
  granted_at?: string;
  revoked_at?: string;
  created_at: string;
}

export interface RetentionPolicy {
  session_retention_days: number;
  event_retention_days: number;
  audit_retention_days: number;
  store_raw_media: boolean;
}

export function listConsents(userId?: string) {
  const q = userId ? `?user_id=${encodeURIComponent(userId)}` : "";
  return request<{ consents: ConsentRecord[]; count: number }>(
    `${BASE}/compliance/consent${q}`
  );
}

export function grantConsent(userId: string, consentType: string) {
  return request<{ granted: boolean; user_id: string; consent_type: string }>(
    `${BASE}/compliance/consent`,
    { method: "POST", body: JSON.stringify({ user_id: userId, consent_type: consentType }) }
  );
}

export function revokeConsent(userId: string, consentType: string) {
  return request<{ revoked: boolean }>(`${BASE}/compliance/consent`, {
    method: "DELETE",
    body: JSON.stringify({ user_id: userId, consent_type: consentType }),
  });
}

export function getRetentionPolicy() {
  return request<RetentionPolicy>(`${BASE}/compliance/retention`);
}

export function updateRetentionPolicy(body: RetentionPolicy) {
  return request<RetentionPolicy>(`${BASE}/compliance/retention`, {
    method: "PUT",
    body: JSON.stringify(body),
  });
}

export function deleteUserData(userId: string) {
  return request<{ deleted: boolean; user_id: string }>(
    `${BASE}/compliance/users/${encodeURIComponent(userId)}`,
    { method: "DELETE" }
  );
}

export function exportUserData(userId: string) {
  return request<{
    user_id: string;
    organization_id: string;
    exported_at: string;
    tables_row_counts: Record<string, number>;
    sessions: unknown[];
    events: unknown[];
    consents: ConsentRecord[];
    reputation?: Record<string, unknown>;
  }>(`${BASE}/compliance/users/${encodeURIComponent(userId)}/export`);
}

// ─── Analytics ────────────────────────────────────────────────────────────────

export interface AnalyticsSummary {
  avg_trust: number;
  scored_sessions: number;
  avg_trust_delta: number;
  avg_risk: number;
  verified_users: number;
  verified_pct: number;
  risk_events: number;
  risk_events_delta_pct: number;
  high_risk_sessions: number;
  total_sessions: number;
  completed_sessions: number;
}

export interface PageViewAnalytics {
  period_days: number;
  page_views: number;
  top_pages: Array<{ path: string; views: number }>;
  daily: Array<{ date: string; views: number }>;
  top_referrers: Array<{ origin: string; views: number }>;
}

export function getPageViewAnalytics(days = 30, projectId?: string) {
  const q = new URLSearchParams({ days: String(days) });
  if (projectId) q.set("project_id", projectId);
  return request<PageViewAnalytics>(`${BASE}/analytics/pageviews?${q.toString()}`);
}

export interface AnalyticsTrendPoint {
  date: string;
  label: string;
  avg_trust: number;
  avg_risk: number;
  sessions: number;
}

export interface AnalyticsModule {
  module: string;
  flagged: number;
  total: number;
}

export interface AnalyticsSignal {
  name: string;
  count: number;
}

export interface AnalyticsRecommendation {
  recommendation: string;
  count: number;
}

export interface AnalyticsOverview {
  summary: AnalyticsSummary;
  trend: AnalyticsTrendPoint[];
  modules: AnalyticsModule[];
  recommendations?: AnalyticsRecommendation[];
  top_signals: AnalyticsSignal[];
  period_days: number;
}

export function getAnalyticsOverview(days = 7, projectId?: string) {
  const q = new URLSearchParams({ days: String(days) });
  if (projectId) q.set("project_id", projectId);
  return request<AnalyticsOverview>(`${BASE}/analytics/overview?${q.toString()}`);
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
  deployed_at?: string;
  artifact_path?: string;
  implementation?: string;
  calibration_note?: string;
  calibrated_on?: string;
  n_samples?: number;
  shadow_of?: string;
}

export interface ModelData {
  model_name: string;
  versions: ModelVersion[];
}

export interface ThresholdTable {
  version: string;
  calibrated: boolean;
  calibrated_on?: string;
  n_samples: number;
  min_samples_for_production: number;
  human_allow: number;
  human_verify_below: number;
  deepfake_block: number;
  deepfake_suspicious: number;
  integrity_review_below: number;
  liveness_pass: number;
  voice_clone_high: number;
  fraud_block: number;
  bot_is_bot: number;
  anomaly_flag: number;
  label_source?: string;
  note: string;
}

export interface FieldProvenance {
  field: string;
  source: string;
  note: string;
}

export interface HumanMapMeta {
  version: string;
  source: string;
  note: string;
  calibrated_on: string;
  n_samples: number;
  n_holdout: number;
  holdout_accuracy: number;
  label_source?: string;
}

export interface ReviewGate {
  confirmed: number;
  false_positive: number;
  bot_fraud_ready: boolean;
}

export interface ModelsResponse {
  models: ModelData[];
  ml_service_online: boolean;
  ml_service_url?: string;
  thresholds?: ThresholdTable;
  human_map?: HumanMapMeta;
  field_provenance?: FieldProvenance[];
  review_gate?: ReviewGate;
}

export function listModels() {
  return request<ModelsResponse>(`${BASE}/models`);
}

export function getModelMetrics() {
  return request<{
    models: Record<string, Record<string, unknown>>;
    count: number;
  }>(`${BASE}/models/metrics/summary`);
}

export function shadowModelVersion(name: string, version: string) {
  return request<{ status: string }>(
    `${BASE}/models/${encodeURIComponent(name)}/versions/${encodeURIComponent(version)}/shadow`,
    { method: "POST" }
  );
}

export function rollbackModelVersion(name: string, version: string) {
  return request<{ status: string }>(
    `${BASE}/models/${encodeURIComponent(name)}/versions/${encodeURIComponent(version)}/rollback`,
    { method: "POST" }
  );
}
