"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { GoogleSignIn } from "@/components/GoogleSignIn";
import { WaitlistConfirm } from "@/components/AccessShell";
import { clearAccount, joinFromGoogle, readAccount, readWaitlist, type Account } from "@/lib/access";

export function AuthPanel({ mode }: { mode: "signin" | "signup" | "key" }) {
  const [account, setAccount] = useState<Account | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    const current = readAccount();
    if (mode === "key" && current) joinFromGoogle(current, true);
    setAccount(current);
    setReady(true);
  }, [mode]);

  const onSignedIn = useCallback((next: Account) => setAccount(next), []);

  if (!ready) return <div className="h-24" />;

  if (account && (mode === "key" || readWaitlist())) {
    const entry = readWaitlist();
    return (
      <div className="space-y-6">
        <WaitlistConfirm
          name={entry?.name || account.name}
          email={account.email}
          company={entry?.company}
          requestKey={mode === "key" || entry?.apiKeyRequested}
        />
        <div className="flex flex-wrap gap-x-4 gap-y-2 text-sm">
          {mode !== "key" && (
            <Link href="/request" className="font-semibold text-pine hover:text-ink">
              Request an API key
            </Link>
          )}
          <button
            type="button"
            className="font-semibold text-pine hover:text-ink"
            onClick={() => {
              clearAccount();
              setAccount(null);
            }}
          >
            Sign out
          </button>
        </div>
      </div>
    );
  }

  return (
    <div>
      <p className="text-sm leading-relaxed text-ink-soft">
        {mode === "key"
          ? "Sign in with Google. Then we confirm your place on the waitlist."
          : mode === "signup"
            ? "Continue with Google. A new account is added to the waitlist."
            : "Sign in with Google. If this account is new, it joins the waitlist."}
      </p>
      <div className="mt-6">
        <GoogleSignIn requestKey={mode === "key"} onSignedIn={onSignedIn} />
      </div>
      <div className="mt-6 flex flex-wrap gap-x-4 gap-y-2 text-sm text-ink-soft">
        {mode !== "signup" && (
          <Link href="/signup" className="font-semibold text-pine hover:text-ink">
            Create an account
          </Link>
        )}
        {mode !== "signin" && (
          <Link href="/signin" className="font-semibold text-pine hover:text-ink">
            Sign in
          </Link>
        )}
        <Link href="/waitlist" className="font-semibold text-pine hover:text-ink">
          Use the short form
        </Link>
      </div>
    </div>
  );
}
