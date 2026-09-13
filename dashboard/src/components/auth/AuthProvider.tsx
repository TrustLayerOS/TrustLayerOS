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
  saveAuth,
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
} | null> {
  try {
    const res = await fetch("/api/v1/account/me", {
      headers: { Authorization: `Bearer ${token}` },
    });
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
    const me = await fetchMe(current.token);
    if (!me) {
      clearAuth();
      setSession(null);
      setLoading(false);
      return;
    }
    const next: AuthSession = {
      token: current.token,
      user: me.user,
      organization: me.organization,
      role: me.role,
      memberships: me.memberships,
      platform_admin: me.platform_admin,
    };
    localStorage.setItem("tl_session", JSON.stringify(next));
    setSession(next);
    setLoading(false);
  }, []);

  const applyAuth = useCallback(async (res: AuthResponse) => {
    saveAuth(res);
    const me = await fetchMe(res.token);
    const next: AuthSession = {
      token: res.token,
      user: me?.user ?? res.user,
      organization: me?.organization ?? res.organization,
      role: me?.role ?? res.role,
      memberships: me?.memberships,
      platform_admin: me?.platform_admin,
    };
    localStorage.setItem("tl_session", JSON.stringify(next));
    setSession(next);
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
