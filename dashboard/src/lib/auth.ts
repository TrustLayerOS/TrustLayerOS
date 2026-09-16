/**
 * Dashboard auth helpers — JWT session for console users.
 * API keys remain optional for local/dev override in Settings.
 */

export type Role = "admin" | "developer" | "analyst" | "viewer";

export interface AuthUser {
  id: string;
  email: string;
  name: string;
  email_verified?: boolean;
}

export interface AuthOrg {
  id: string;
  name: string;
  plan: string;
}

export interface Membership {
  id: string;
  organization_id: string;
  user_id: string;
  role: Role;
  joined_at: string;
  org_name?: string;
  user_email?: string;
  user_name?: string;
}

export interface AuthSession {
  token: string;
  user: AuthUser;
  organization: AuthOrg;
  role: Role;
  memberships?: Membership[];
  platform_admin?: boolean;
}

export interface AuthResponse {
  token: string;
  token_type: string;
  expires_in: number;
  user: AuthUser;
  organization: AuthOrg;
  role: Role;
  platform_admin?: boolean;
}

const TOKEN_KEY = "tl_token";
const SESSION_KEY = "tl_session";
const API_KEY_KEY = "tl_api_key";

export function getToken(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem(TOKEN_KEY) ?? "";
}

export function getApiKey(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem(API_KEY_KEY) ?? "";
}

export function getSession(): AuthSession | null {
  if (typeof window === "undefined") return null;
  const raw = localStorage.getItem(SESSION_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as AuthSession;
  } catch {
    return null;
  }
}

export function saveAuth(res: AuthResponse, memberships?: Membership[]) {
  const session: AuthSession = {
    token: res.token,
    user: res.user,
    organization: res.organization,
    role: res.role,
    memberships,
    platform_admin: res.platform_admin ?? false,
  };
  localStorage.setItem(TOKEN_KEY, res.token);
  localStorage.setItem(SESSION_KEY, JSON.stringify(session));
  window.dispatchEvent(new Event("tl-auth-change"));
}

export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(SESSION_KEY);
  window.dispatchEvent(new Event("tl-auth-change"));
}

export function setApiKey(key: string) {
  if (key) localStorage.setItem(API_KEY_KEY, key);
  else localStorage.removeItem(API_KEY_KEY);
}

/** Bearer for API calls — prefer user JWT, fall back to API key. */
export function getAuthHeader(): string {
  const token = getToken();
  if (token) return `Bearer ${token}`;
  const key = getApiKey();
  if (key) return `Bearer ${key}`;
  return "";
}

export function isAuthenticated(): boolean {
  return Boolean(getToken() || getApiKey());
}

export function canManageTeam(role?: Role): boolean {
  return role === "admin";
}

export function canManageIntegrations(role?: Role): boolean {
  return role === "admin" || role === "developer";
}

export function roleLabel(role: string): string {
  switch (role) {
    case "admin":
      return "Admin";
    case "developer":
      return "Developer";
    case "analyst":
      return "Analyst";
    case "viewer":
      return "Viewer";
    default:
      return role;
  }
}
