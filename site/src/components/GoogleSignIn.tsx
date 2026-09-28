"use client";

import { useEffect, useRef, useState } from "react";
import { joinFromGoogle, profileFromGoogleCredential, type Account } from "@/lib/access";

const CLIENT_ID = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;

type GoogleId = {
  initialize: (config: {
    client_id: string;
    callback: (response: { credential?: string }) => void;
  }) => void;
  renderButton: (parent: HTMLElement, options: Record<string, string | number>) => void;
};

declare global {
  interface Window {
    google?: { accounts: { id: GoogleId } };
  }
}

export function GoogleSignIn({
  requestKey = false,
  onSignedIn,
}: {
  requestKey?: boolean;
  onSignedIn: (account: Account) => void;
}) {
  const host = useRef<HTMLDivElement>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!CLIENT_ID || !host.current) return;
    let cancelled = false;

    function paint() {
      if (cancelled || !host.current || !window.google || !CLIENT_ID) return;
      const dark = document.documentElement.dataset.theme === "dark";
      host.current.innerHTML = "";
      window.google.accounts.id.initialize({
        client_id: CLIENT_ID,
        callback: (response) => {
          try {
            if (!response.credential) throw new Error("Google sign-in was cancelled.");
            const account = profileFromGoogleCredential(response.credential);
            joinFromGoogle(account, requestKey);
            onSignedIn(account);
          } catch (err) {
            setError(err instanceof Error ? err.message : "Google sign-in failed.");
          }
        },
      });
      window.google.accounts.id.renderButton(host.current, {
        type: "standard",
        theme: dark ? "filled_black" : "outline",
        size: "large",
        text: "continue_with",
        shape: "pill",
        width: 320,
        logo_alignment: "left",
      });
    }

    if (window.google?.accounts?.id) {
      paint();
      return;
    }
    const existing = document.getElementById("google-gsi") as HTMLScriptElement | null;
    if (existing) {
      existing.addEventListener("load", paint);
      return () => existing.removeEventListener("load", paint);
    }
    const script = document.createElement("script");
    script.id = "google-gsi";
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.onload = paint;
    document.head.appendChild(script);
    return () => {
      cancelled = true;
    };
  }, [onSignedIn, requestKey]);

  if (!CLIENT_ID) {
    return (
      <p className="text-sm leading-relaxed text-ink-soft">
        Google sign-in needs <span className="font-mono text-xs">NEXT_PUBLIC_GOOGLE_CLIENT_ID</span> on this site.
      </p>
    );
  }

  return (
    <div>
      <div ref={host} className="min-h-10" />
      {error && <p className="mt-3 text-sm text-risk">{error}</p>}
    </div>
  );
}
