"use client";

import Link from "next/link";
import { ArrowRight, Shield } from "lucide-react";
import { ThemeToggle } from "@/components/theme/ThemeToggle";

const pillars = [
  {
    title: "Trust Score",
    body: "Know whether an interaction is authentic before you act on it.",
  },
  {
    title: "Risk Engine",
    body: "Detect fraud, bots, deepfakes, and anomalies in real time.",
  },
  {
    title: "Policy Control",
    body: "Allow, verify, or block with programmable trust policies.",
  },
];

export default function LandingPage() {
  return (
    <div className="relative min-h-screen flex flex-col overflow-hidden bg-background text-foreground">
      <div className="pointer-events-none absolute inset-0 grid-bg opacity-70" />

      <header className="relative z-10 flex items-center justify-between px-6 py-5 md:px-10">
        <div className="flex items-center gap-2.5">
          <div className="flex h-8 w-8 items-center justify-center rounded-md bg-accent text-accent-foreground">
            <Shield className="h-4 w-4" />
          </div>
          <span className="text-lg font-semibold tracking-tight">TrustLayer</span>
        </div>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <Link href="/login" className="btn-ghost hidden sm:inline-flex">
            Log in
          </Link>
          <Link href="/signup" className="btn-primary">
            Get started
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </div>
      </header>

      <main className="relative z-10 flex flex-1 flex-col justify-center px-6 pb-20 pt-10 md:px-10">
        <div className="mx-auto max-w-3xl space-y-8 text-center animate-fade-up">
          <p className="text-[11px] font-medium uppercase tracking-[0.22em] text-muted">
            Programmable trust infrastructure
          </p>
          <h1 className="text-5xl font-semibold tracking-tight sm:text-6xl md:text-7xl">
            TrustLayer
          </h1>
          <p className="mx-auto max-w-xl text-base leading-relaxed text-muted-foreground md:text-lg">
            Decide whether you can trust an interaction — who initiated it, how
            authentic it is, and what to do next.
          </p>
          <div className="flex flex-col items-center justify-center gap-3 pt-2 sm:flex-row">
            <Link href="/signup" className="btn-primary px-6 py-3 text-base">
              Create your organization
              <ArrowRight className="h-4 w-4" />
            </Link>
            <Link href="/login" className="btn-secondary px-6 py-3 text-base">
              Sign in to dashboard
            </Link>
          </div>
        </div>

        <div className="mx-auto mt-24 grid max-w-4xl grid-cols-1 gap-10 md:grid-cols-3 animate-fade-up-delay">
          {pillars.map((item) => (
            <div key={item.title} className="space-y-3 text-left md:text-center">
              <div className="inline-flex h-9 w-9 items-center justify-center rounded-md border border-border bg-surface text-foreground">
                <span className="h-1.5 w-1.5 rounded-full bg-foreground" />
              </div>
              <h2 className="text-base font-medium">{item.title}</h2>
              <p className="text-sm leading-relaxed text-muted">{item.body}</p>
            </div>
          ))}
        </div>
      </main>

      <footer className="relative z-10 px-6 py-6 text-center text-xs text-muted">
        Trust Operations for the AI-native internet
      </footer>
    </div>
  );
}
