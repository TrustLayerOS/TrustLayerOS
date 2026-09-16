"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import {
  AuthSession,
  AuthResponse,
  Membership,
  clearAuth,
  getSession,
  roleLabel,
} from "@/lib/auth";

interface AuthContextValue {
  session: AuthSession | null;
  loading: boolean;
  refresh: () => Promise<void>;
  applyAuth: (res: AuthResponse) => Promise<void>;
  logout: () => void;
  roleLabel: typeof roleLabel;
}

const AuthContext = createContext<AuthContextValue | null>(null);

async function fetchMe(token: string): Promise<{
  user: AuthSession["user"];
  organization: AuthSession["organization"];
  role: AuthSession["role"];
  memberships: Membership[];
  platform_admin?: boolean;
} | null | "unauthorized"> {
  try {
    const res = await fetch("/api/v1/account/me", {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.status === 401) return "unauthorized";
    if (!res.ok) return null;
    return res.json();
  } catch {
    return null;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<AuthSession | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    const current = getSession();
    if (!current?.token) {
      setSession(null);
      setLoading(false);
      return;
    }
    // Keep cached session visible while validating (avoids /platform → /login flash).
    setSession(current);
    const me = await fetchMe(current.token);
    if (me === "unauthorized") {
      clearAuth();
      setSession(null);
      setLoading(false);
      return;
    }
    if (!me) {
      // Transient error — keep cached session (including platform_admin).
      setLoading(false);
      return;
    }
    const next: AuthSession = {
      token: current.token,
      user: me.user,
      organization: me.organization,
      role: me.role,
      memberships: me.memberships,
      platform_admin: me.platform_admin ?? current.platform_admin,
    };
    localStorage.setItem("tl_session", JSON.stringify(next));
    setSession(next);
    setLoading(false);
  }, []);

  const applyAuth = useCallback(async (res: AuthResponse) => {
    const me = await fetchMe(res.token);
    const platformAdmin =
      (me && me !== "unauthorized" ? me.platform_admin : undefined) ??
      res.platform_admin ??
      false;
    const next: AuthSession = {
      token: res.token,
      user: (me && me !== "unauthorized" ? me.user : undefined) ?? res.user,
      organization:
        (me && me !== "unauthorized" ? me.organization : undefined) ??
        res.organization,
      role: (me && me !== "unauthorized" ? me.role : undefined) ?? res.role,
      memberships: me && me !== "unauthorized" ? me.memberships : undefined,
      platform_admin: platformAdmin,
    };
    localStorage.setItem("tl_token", res.token);
    localStorage.setItem("tl_session", JSON.stringify(next));
    setSession(next);
    window.dispatchEvent(new Event("tl-auth-change"));
  }, []);

  const logout = useCallback(() => {
    clearAuth();
    setSession(null);
  }, []);

  useEffect(() => {
    refresh();
    const onChange = () => refresh();
    window.addEventListener("tl-auth-change", onChange);
    return () => window.removeEventListener("tl-auth-change", onChange);
  }, [refresh]);

  return (
    <AuthContext.Provider
      value={{ session, loading, refresh, applyAuth, logout, roleLabel }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
