"use client";

import Link from "next/link";
import { ShieldCheck, ArrowRight, Lock, Activity, Bot } from "lucide-react";

const pillars = [
  {
    icon: Lock,
    title: "Trust Score",
    body: "Know whether an interaction is authentic before you act on it.",
  },
  {
    icon: Activity,
    title: "Risk Engine",
    body: "Detect fraud, bots, deepfakes, and anomalies in real time.",
  },
  {
    icon: Bot,
    title: "Policy Control",
    body: "Allow, verify, or block with programmable trust policies.",
  },
];

export default function LandingPage() {
  return (
    <div className="min-h-screen flex flex-col relative overflow-hidden bg-[#0a0a0b]">
      <div
        className="pointer-events-none absolute inset-0"
        style={{
          background:
            "radial-gradient(ellipse 90% 60% at 50% -10%, rgba(99,102,241,0.22), transparent 55%), radial-gradient(ellipse 50% 40% at 90% 80%, rgba(24,24,27,1), transparent)",
        }}
      />
      <div
        className="pointer-events-none absolute inset-0 opacity-[0.04]"
        style={{
          backgroundImage:
            "linear-gradient(rgba(255,255,255,.12) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,.12) 1px, transparent 1px)",
          backgroundSize: "64px 64px",
        }}
      />

      <header className="relative z-10 flex items-center justify-between px-6 md:px-10 py-5">
        <div className="flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-lg bg-brand-500 flex items-center justify-center">
            <ShieldCheck className="w-4.5 h-4.5 text-white" />
          </div>
          <span className="text-lg font-semibold tracking-tight text-white">
            TrustLayer
          </span>
        </div>
        <div className="flex items-center gap-3">
          <Link href="/login" className="btn-ghost text-sm">
            Log in
          </Link>
          <Link href="/signup" className="btn-primary inline-flex items-center gap-1.5">
            Get started
            <ArrowRight className="w-3.5 h-3.5" />
          </Link>
        </div>
      </header>

      <main className="relative z-10 flex-1 flex flex-col justify-center px-6 md:px-10 pb-20 pt-8">
        <div className="max-w-3xl mx-auto text-center space-y-8 animate-fade-up">
          <p className="text-xs uppercase tracking-[0.2em] text-brand-400 font-medium">
            Programmable trust infrastructure
          </p>
          <h1 className="text-4xl sm:text-5xl md:text-6xl font-semibold text-white tracking-tight leading-[1.1]">
            TrustLayer
          </h1>
          <p className="text-lg md:text-xl text-zinc-400 max-w-xl mx-auto leading-relaxed">
            Decide whether you can trust an interaction — who initiated it, how
            authentic it is, and what to do next.
          </p>
          <div className="flex flex-col sm:flex-row items-center justify-center gap-3 pt-2">
            <Link
              href="/signup"
              className="btn-primary inline-flex items-center gap-2 px-6 py-3 text-base"
            >
              Create your organization
              <ArrowRight className="w-4 h-4" />
            </Link>
            <Link
              href="/login"
              className="px-6 py-3 rounded-lg text-base text-zinc-300 border border-zinc-700 hover:border-zinc-500 hover:text-white transition-colors"
            >
              Sign in to dashboard
            </Link>
          </div>
        </div>

        <div className="max-w-4xl mx-auto mt-24 grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-10 animate-fade-up-delay">
          {pillars.map(({ icon: Icon, title, body }) => (
            <div key={title} className="text-left md:text-center space-y-3">
              <div className="inline-flex w-10 h-10 items-center justify-center rounded-lg bg-zinc-900 border border-zinc-800 text-brand-400">
                <Icon className="w-5 h-5" />
              </div>
              <h2 className="text-base font-medium text-white">{title}</h2>
              <p className="text-sm text-zinc-500 leading-relaxed">{body}</p>
            </div>
          ))}
        </div>
      </main>

      <footer className="relative z-10 px-6 py-6 text-center text-xs text-zinc-600">
        Trust Operations for the AI-native internet
      </footer>
    </div>
  );
}
