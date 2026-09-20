"use client";

import Link from "next/link";
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type ReactNode,
} from "react";
import { ArrowRight, Shield } from "lucide-react";
import { ThemeToggle } from "@/components/theme/ThemeToggle";

function useParallax() {
  const [offset, setOffset] = useState({ x: 0, y: 0, scroll: 0 });

  useEffect(() => {
    let raf = 0;
    let mx = 0;
    let my = 0;
    let scroll = 0;

    const tick = () => {
      setOffset({ x: mx, y: my, scroll });
      raf = 0;
    };

    const onMove = (e: MouseEvent) => {
      const nx = (e.clientX / window.innerWidth - 0.5) * 2;
      const ny = (e.clientY / window.innerHeight - 0.5) * 2;
      mx = nx;
      my = ny;
      if (!raf) raf = requestAnimationFrame(tick);
    };

    const onScroll = () => {
      scroll = window.scrollY;
      if (!raf) raf = requestAnimationFrame(tick);
    };

    window.addEventListener("mousemove", onMove, { passive: true });
    window.addEventListener("scroll", onScroll, { passive: true });
    onScroll();
    return () => {
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("scroll", onScroll);
      if (raf) cancelAnimationFrame(raf);
    };
  }, []);

  return offset;
}

function useInView<T extends HTMLElement>(margin = "0px 0px -10% 0px") {
  const ref = useRef<T | null>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const io = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) setVisible(true);
      },
      { rootMargin: margin, threshold: 0.15 }
    );
    io.observe(el);
    return () => io.disconnect();
  }, [margin]);

  return { ref, visible };
}

function Reveal({
  children,
  className = "",
  delay = 0,
}: {
  children: ReactNode;
  className?: string;
  delay?: number;
}) {
  const { ref, visible } = useInView<HTMLDivElement>();
  return (
    <div
      ref={ref}
      className={`landing-reveal ${visible ? "is-visible" : ""} ${className}`}
      style={{ transitionDelay: `${delay}ms` }}
    >
      {children}
    </div>
  );
}

function TrustConsoleVisual({
  style,
}: {
  style?: CSSProperties;
}) {
  return (
    <div className="landing-console" style={style}>
      <div className="landing-console-glow" />
      <div className="landing-glass landing-console-frame">
        <div className="landing-console-bar">
          <div className="flex items-center gap-2">
            <span className="landing-dot" />
            <span className="landing-dot opacity-50" />
            <span className="landing-dot opacity-30" />
          </div>
          <span className="font-mono text-[10px] tracking-wide text-muted">
            trust.ops / live
          </span>
          <span className="font-mono text-[10px] text-muted">99.98%</span>
        </div>

        <div className="grid gap-3 p-4 md:grid-cols-[1fr_1.2fr_0.9fr] md:p-5">
          <div className="landing-glass-inset space-y-3 p-4">
            <p className="text-[10px] uppercase tracking-[0.18em] text-muted">
              Trust score
            </p>
            <div className="flex items-end gap-3">
              <span className="landing-score">92</span>
              <span className="mb-2 text-xs text-muted">/ 100</span>
            </div>
            <div className="landing-meter">
              <div className="landing-meter-fill" style={{ width: "92%" }} />
            </div>
            <p className="text-xs text-muted-foreground">
              Session authenticated · low anomaly pressure
            </p>
          </div>

          <div className="landing-glass-inset space-y-3 p-4">
            <p className="text-[10px] uppercase tracking-[0.18em] text-muted">
              Signal stream
            </p>
            <div className="space-y-2 font-mono text-[11px]">
              {[
                ["device.fingerprint", "pass"],
                ["behavior.cadence", "pass"],
                ["network.risk", "watch"],
                ["identity.consistency", "pass"],
              ].map(([k, v]) => (
                <div
                  key={k}
                  className="flex items-center justify-between border-b border-border/60 pb-2 last:border-0"
                >
                  <span className="text-muted">{k}</span>
                  <span
                    className={
                      v === "pass" ? "text-foreground" : "text-muted-foreground"
                    }
                  >
                    {v}
                  </span>
                </div>
              ))}
            </div>
          </div>

          <div className="landing-glass-inset flex flex-col justify-between p-4">
            <div>
              <p className="text-[10px] uppercase tracking-[0.18em] text-muted">
                Policy
              </p>
              <p className="mt-3 text-sm font-medium text-foreground">Allow</p>
              <p className="mt-1 text-xs leading-relaxed text-muted">
                Confidence above threshold. Continue without friction.
              </p>
            </div>
            <div className="mt-4 h-16 overflow-hidden rounded-md border border-border/70">
              <div className="landing-wave" />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default function LandingPage() {
  const { x, y, scroll } = useParallax();
  const [navSolid, setNavSolid] = useState(false);

  useEffect(() => {
    setNavSolid(scroll > 24);
  }, [scroll]);

  const layer = useCallback(
    (depth: number, extra = 0) =>
      ({
        transform: `translate3d(${x * depth * 12}px, ${
          y * depth * 10 + scroll * depth * -0.08 + extra
        }px, 0)`,
      }) as CSSProperties,
    [x, y, scroll]
  );

  return (
    <div className="landing-root relative min-h-screen overflow-x-hidden bg-background text-foreground">
      {/* Atmosphere layers */}
      <div className="pointer-events-none fixed inset-0 overflow-hidden">
        <div className="landing-aurora" style={layer(0.35)} />
        <div className="landing-orb landing-orb-a" style={layer(0.55)} />
        <div className="landing-orb landing-orb-b" style={layer(0.8)} />
        <div className="landing-grid" style={layer(0.15)} />
        <div className="landing-noise" />
      </div>

      {/* Nav */}
      <header
        className={`landing-nav fixed inset-x-0 top-0 z-50 transition-all duration-500 ${
          navSolid ? "landing-nav-solid" : ""
        }`}
      >
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-6 md:px-8">
          <Link href="/" className="flex items-center gap-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-accent text-accent-foreground shadow-soft">
              <Shield className="h-4 w-4" />
            </div>
            <span className="text-[15px] font-semibold tracking-tight">
              TrustLayer
            </span>
          </Link>
          <div className="flex items-center gap-2 sm:gap-3">
            <Link
              href="/competitors"
              className="btn-ghost hidden text-sm sm:inline-flex"
            >
              vs competitors
            </Link>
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

      <main>
        {/* Hero — one composition */}
        <section className="relative flex min-h-screen flex-col justify-center pb-16 pt-28 md:pb-24 md:pt-32">
          <div className="relative z-10 mx-auto w-full max-w-6xl px-6 md:px-8">
            <div
              className="mx-auto max-w-3xl text-center"
              style={layer(0.12)}
            >
              <p className="landing-kicker animate-fade-up">
                Continuous session authenticity
              </p>
              <h1 className="landing-brand-hero animate-fade-up mt-5">
                TrustLayer
              </h1>
              <p className="animate-fade-up mx-auto mt-6 max-w-xl text-base leading-relaxed text-muted-foreground md:text-lg">
                The API apps call to know if the other side is a real human — not a deepfake,
                bot, or synthetic identity — without forcing users to give up privacy.
                Features and scores by default; raw media only with consent and retention limits.
              </p>
              <div className="animate-fade-up mt-9 flex flex-col items-center justify-center gap-3 sm:flex-row">
                <Link href="/signup" className="btn-primary px-7 py-3 text-[15px]">
                  Start building trust
                  <ArrowRight className="h-4 w-4" />
                </Link>
                <Link href="/login" className="btn-secondary px-7 py-3 text-[15px]">
                  Open the console
                </Link>
              </div>
            </div>

            <div
              className="relative mx-auto mt-16 max-w-5xl animate-fade-up-delay md:mt-20"
              style={layer(0.28, 8)}
            >
              <TrustConsoleVisual style={layer(0.45)} />
            </div>
          </div>
        </section>

        {/* Pipeline */}
        <section className="relative z-10 border-t border-border/70 py-24 md:py-32">
          <div className="mx-auto max-w-6xl px-6 md:px-8">
            <Reveal>
              <p className="landing-kicker">How it works</p>
              <h2 className="mt-4 max-w-2xl text-3xl font-semibold tracking-tight md:text-4xl">
                From signal to decision, without the guesswork.
              </h2>
            </Reveal>

            <div className="mt-14 grid gap-4 md:grid-cols-4">
              {[
                {
                  step: "01",
                  title: "Capture",
                  body: "SDK collects identity, device, and behavior signals in-session.",
                },
                {
                  step: "02",
                  title: "Score",
                  body: "Trust and risk engines evaluate authenticity in real time.",
                },
                {
                  step: "03",
                  title: "Decide",
                  body: "Policies allow, verify, or block with full explainability.",
                },
                {
                  step: "04",
                  title: "Operate",
                  body: "Your team investigates and tunes controls from one console.",
                },
              ].map((item, i) => (
                <Reveal key={item.step} delay={i * 90}>
                  <div className="landing-glass landing-panel h-full p-5 md:p-6">
                    <span className="font-mono text-[11px] text-muted">
                      {item.step}
                    </span>
                    <h3 className="mt-4 text-lg font-medium tracking-tight">
                      {item.title}
                    </h3>
                    <p className="mt-2 text-sm leading-relaxed text-muted">
                      {item.body}
                    </p>
                  </div>
                </Reveal>
              ))}
            </div>
          </div>
        </section>

        {/* Product pillars — one job */}
        <section className="relative z-10 py-24 md:py-32">
          <div className="mx-auto max-w-6xl px-6 md:px-8">
            <Reveal>
              <p className="landing-kicker">Platform</p>
              <h2 className="mt-4 max-w-2xl text-3xl font-semibold tracking-tight md:text-4xl">
                Infrastructure for every interaction you need to trust.
              </h2>
            </Reveal>

            <div className="mt-14 space-y-4">
              {[
                {
                  title: "Trust Score",
                  body: "A single 0–100 confidence signal that your product can act on — login, interview, payment, or agent action.",
                },
                {
                  title: "Risk Engine",
                  body: "Fraud, bots, deepfakes, and anomalies surface as explainable risk factors, not opaque model dumps.",
                },
                {
                  title: "Policy Control",
                  body: "Programmable allow / verify / block rules with audit trails built for security and compliance teams.",
                },
              ].map((item, i) => (
                <Reveal key={item.title} delay={i * 80}>
                  <div className="landing-glass landing-row group flex flex-col gap-3 px-6 py-7 transition-colors md:flex-row md:items-center md:justify-between md:px-8">
                    <div className="max-w-2xl">
                      <h3 className="text-xl font-medium tracking-tight">
                        {item.title}
                      </h3>
                      <p className="mt-2 text-sm leading-relaxed text-muted md:text-[15px]">
                        {item.body}
                      </p>
                    </div>
                    <div className="hidden h-px w-24 bg-border transition-all group-hover:w-32 md:block" />
                  </div>
                </Reveal>
              ))}
            </div>
          </div>
        </section>

        {/* Closing CTA */}
        <section className="relative z-10 pb-28 pt-8 md:pb-36">
          <div className="mx-auto max-w-6xl px-6 md:px-8">
            <Reveal>
              <div className="mb-10 text-center">
                <p className="landing-kicker">Not them</p>
                <p className="mt-3 text-sm text-muted-foreground">
                  Not Worldcoin · Not KYC · Not CAPTCHA —{" "}
                  <Link href="/competitors" className="text-foreground underline-offset-4 hover:underline">
                    see the matrix
                  </Link>
                </p>
              </div>
            </Reveal>
            <Reveal>
              <div className="landing-glass landing-cta relative overflow-hidden px-8 py-16 text-center md:px-16 md:py-20">
                <div className="landing-cta-sheen" />
                <h2 className="relative text-3xl font-semibold tracking-tight md:text-5xl">
                  Build on trust infrastructure.
                </h2>
                <p className="relative mx-auto mt-4 max-w-lg text-sm text-muted md:text-base">
                  Create your organization, invite your team, and ship trust
                  decisions with the same rigor as your core product.
                </p>
                <div className="relative mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
                  <Link
                    href="/signup"
                    className="btn-primary px-7 py-3 text-[15px]"
                  >
                    Create organization
                    <ArrowRight className="h-4 w-4" />
                  </Link>
                  <Link
                    href="/login"
                    className="btn-secondary px-7 py-3 text-[15px]"
                  >
                    Sign in
                  </Link>
                </div>
              </div>
            </Reveal>
          </div>
        </section>
      </main>

      <footer className="relative z-10 border-t border-border/70 py-8">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-3 px-6 text-xs text-muted md:flex-row md:px-8">
          <div className="flex items-center gap-2">
            <Shield className="h-3.5 w-3.5" />
            <span>TrustLayer</span>
          </div>
          <p>Trust Operations for the AI-native internet</p>
        </div>
      </footer>
    </div>
  );
}
