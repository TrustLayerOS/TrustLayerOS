"use client";

import Link from "next/link";
import { ArrowRight, Shield } from "lucide-react";
import { ThemeToggle } from "@/components/theme/ThemeToggle";

const MATRIX = [
  {
    them: "Worldcoin",
    what: "Biometric uniqueness / iris network",
    us: "Session authenticity API — not an iris passport or proof-of-personhood coin",
  },
  {
    them: "Persona / Onfido",
    what: "One-shot KYC document IDV",
    us: "Continuous during the call — camera, liveness, behavior — not a document uploaded once",
  },
  {
    them: "Turnstile / Arkose",
    what: "Bot challenges at the edge",
    us: "Live human + deepfake on media sessions, not just “is this client a cheap bot”",
  },
  {
    them: "Prove",
    what: "Phone / identity graph",
    us: "We score this session’s signals — not the SIM or credit-file graph",
  },
] as const;

export default function CompetitorsPage() {
  return (
    <div className="landing-root relative min-h-screen overflow-x-hidden bg-background text-foreground">
      <div className="pointer-events-none fixed inset-0 overflow-hidden">
        <div className="landing-aurora opacity-60" />
        <div className="landing-grid opacity-40" />
        <div className="landing-noise" />
      </div>

      <header className="landing-nav landing-nav-solid fixed inset-x-0 top-0 z-50">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-6 md:px-8">
          <Link href="/" className="flex items-center gap-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-accent text-accent-foreground shadow-soft">
              <Shield className="h-4 w-4" />
            </div>
            <span className="text-[15px] font-semibold tracking-tight">TrustLayer</span>
          </Link>
          <div className="flex items-center gap-2 sm:gap-3">
            <ThemeToggle className="landing-glass-btn" />
            <Link href="/login" className="btn-ghost hidden sm:inline-flex">
              Log in
            </Link>
            <Link href="/signup" className="btn-primary">
              Get started
              <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          </div>
        </div>
      </header>

      <main className="relative z-10 mx-auto max-w-4xl px-6 pb-28 pt-28 md:px-8 md:pt-32">
        <p className="landing-kicker">Positioning</p>
        <h1 className="mt-4 text-4xl font-semibold tracking-tight md:text-5xl">
          Not Worldcoin. Not KYC. Not CAPTCHA.
        </h1>
        <p className="mt-5 max-w-2xl text-base leading-relaxed text-muted-foreground md:text-lg">
          TrustLayer is the API apps call to know if the other side is a real human — not a
          deepfake, bot, or synthetic identity — without forcing users to give up privacy.
          Features and scores by default; raw media only with consent and retention limits.
        </p>

        <div className="landing-glass mt-10 space-y-1 overflow-hidden p-1">
          {MATRIX.map((row) => (
            <div
              key={row.them}
              className="landing-glass-inset grid gap-3 px-5 py-5 md:grid-cols-[0.9fr_1fr_1.3fr] md:items-start"
            >
              <div>
                <p className="text-xs uppercase tracking-[0.14em] text-muted">Them</p>
                <p className="mt-1 font-medium">{row.them}</p>
              </div>
              <div>
                <p className="text-xs uppercase tracking-[0.14em] text-muted">What they are</p>
                <p className="mt-1 text-sm text-muted-foreground">{row.what}</p>
              </div>
              <div>
                <p className="text-xs uppercase tracking-[0.14em] text-muted">Why we are not them</p>
                <p className="mt-1 text-sm text-foreground">{row.us}</p>
              </div>
            </div>
          ))}
        </div>

        <section className="mt-14 space-y-4">
          <h2 className="text-xl font-semibold tracking-tight">What we are not</h2>
          <ul className="space-y-2 text-sm leading-relaxed text-muted-foreground">
            <li>Not unique personhood (1 human ↔ 1 account) — that is Worldcoin’s category.</li>
            <li>Not a KYC / document IDV replacement — use Persona or Onfido for that once.</li>
            <li>Not a CAPTCHA replacement — Turnstile / Arkose cover cheap bots at the edge.</li>
            <li>
              Optional org-scoped soft uniqueness (repeat device / behavior inside one customer)
              is a repeat-attacker signal — never marketed as proof of personhood.
            </li>
          </ul>
        </section>

        <div className="mt-12 flex flex-col gap-3 sm:flex-row">
          <Link href="/signup" className="btn-primary px-6 py-3">
            Start building
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
          <Link href="/" className="btn-secondary px-6 py-3">
            Back to TrustLayer
          </Link>
        </div>
      </main>
    </div>
  );
}
