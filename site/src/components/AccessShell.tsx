import type { ReactNode } from "react";
import Link from "next/link";
import { SiteFooter, SiteHeader } from "@/components/SiteChrome";

export function AccessShell({
  kicker,
  title,
  lede,
  children,
}: {
  kicker: string;
  title: string;
  lede: string;
  children: ReactNode;
}) {
  return (
    <div>
      <SiteHeader />
      <main className="mx-auto grid max-w-6xl items-start gap-12 px-6 py-16 md:px-8 md:py-24 lg:grid-cols-[0.9fr_1.1fr]">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">{kicker}</p>
          <h1 className="display mt-4 text-5xl font-semibold leading-[1.02] tracking-tight">{title}</h1>
          <p className="mt-5 max-w-md text-base leading-relaxed text-ink-soft">{lede}</p>
          <p className="mt-8 text-sm text-ink-soft">
            <Link href="/" className="font-semibold text-pine hover:text-ink">
              Back to TrustLayer
            </Link>
          </p>
        </div>
        <div className="depth-panel rounded-3xl border border-line bg-paper-2 p-6 md:p-8">{children}</div>
      </main>
      <SiteFooter />
    </div>
  );
}

export function WaitlistConfirm({
  name,
  email,
  company,
  requestKey,
}: {
  name: string;
  email: string;
  company?: string;
  requestKey?: boolean;
}) {
  return (
    <div>
      <p className="flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.18em] text-pine">
        <span className="h-1.5 w-1.5 rounded-full bg-pine" />
        Waitlist
      </p>
      <h2 className="display mt-4 text-3xl font-semibold tracking-tight">You&apos;re on the waitlist.</h2>
        <p className="mt-3 text-sm leading-relaxed text-ink-soft">
          {`${name ? `${name}, ` : ""}${email}${company ? ` · ${company}` : ""}.`}
        </p>
      {requestKey && (
        <p className="mt-4 text-sm leading-relaxed text-ink-soft">
          API keys are not issued on this page. We open access from this list.
        </p>
      )}
    </div>
  );
}
