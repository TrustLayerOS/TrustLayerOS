import Link from "next/link";
import { ArrowRight, AudioLines, Bot, ScanFace } from "lucide-react";
import { Reveal } from "@/components/Reveal";
import { SiteFooter, SiteHeader } from "@/components/SiteChrome";

const CHECKS = [
  {
    name: "Bots",
    title: "Automation on the page",
    body: "Scripted clicks, pasted answers, webdriver, and mouse paths replayed from an earlier session.",
    icon: Bot,
    wash: "bg-pine-soft text-pine",
  },
  {
    name: "Deepfake cues",
    title: "A face that is not live",
    body: "A frozen photo, a screen recording, or a virtual camera presented as the person on the call.",
    icon: ScanFace,
    wash: "bg-risk-soft text-risk",
  },
  {
    name: "Voice",
    title: "A voice that does not hold",
    body: "Clone cues on a short spoken answer. The check uses the clip the page records, then stops.",
    icon: AudioLines,
    wash: "bg-gold-soft text-gold",
  },
] as const;

const CUSTOMERS = [
  { name: "Banks", body: "Signup, login, and payment pages where a script or a synthetic caller should not pass." },
  { name: "Technology", body: "Account creation, trial signup, and support calls on a product the company already runs." },
  { name: "Payments", body: "Checkout and payout review when the session looks automated or the camera is not live." },
  { name: "Marketplaces", body: "Reviews, listings, and seller checks that a bot can otherwise post at scale." },
  { name: "Support", body: "Voice and video calls where the person on the line may be a recording or a clone." },
  { name: "Hiring", body: "One customer, not the only one. The interview gets the same session check as any other page." },
] as const;

const STEPS = [
  { n: "01", title: "Place the check", body: "The company adds TrustLayer to a page it owns: signup, login, payment, review, a call, or an interview." },
  { n: "02", title: "Read the session", body: "Behavior is collected on that page. Camera and voice run only on the flows that need them, and only with consent." },
  { n: "03", title: "Return a decision", body: "The API returns a recommendation, human probability, deepfake risk, bot probability, and the reasons." },
  { n: "04", title: "The product acts", body: "Allow the session, send it to review, or stop it. The rule stays with the company that owns the site." },
] as const;

const INDUSTRIES = ["Banks", "Technology", "Payments", "Marketplaces", "Support", "Hiring"];

export default function HomePage() {
  return (
    <div>
      <SiteHeader />
      <main>
        <section className="relative mx-auto grid max-w-6xl items-center gap-12 px-6 py-16 md:px-8 md:py-24 lg:grid-cols-[1.05fr_0.95fr]">
          <div>
            <p className="rise flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.2em] text-pine">
              <span className="pulse-dot h-1.5 w-1.5 rounded-full bg-pine" />
              Are you human
            </p>
            <h1 className="display rise mt-5 max-w-xl text-5xl font-semibold leading-[0.95] md:text-6xl" style={{ animationDelay: "80ms" }}>
              Security against <span className="text-risk">AI</span>, on any site you own.
            </h1>
            <p className="rise mt-5 max-w-lg text-base leading-relaxed text-ink-soft md:text-lg" style={{ animationDelay: "160ms" }}>
              TrustLayer tells a company whether the session on its website is a human. Banks, technology
              companies, payments, marketplaces, support desks, and hiring teams use the same check.
            </p>
            <div className="rise mt-8 flex flex-col gap-3 sm:flex-row" style={{ animationDelay: "240ms" }}>
              <Link href="/waitlist" className="btn-accent inline-flex items-center justify-center px-5 py-3 text-sm">
                Get started
                <ArrowRight className="h-4 w-4" />
              </Link>
              <Link href="/#product" className="btn-quiet inline-flex items-center justify-center px-5 py-3 text-sm">
                See a session
              </Link>
            </div>
          </div>
          <SignalStage />
        </section>

        <section className="border-y border-line bg-pine-soft/70 py-4" aria-label="Built for">
          <div className="marquee">
            <div className="marquee-track px-6">
              {[...INDUSTRIES, ...INDUSTRIES].map((name, index) => (
                <span key={`${name}-${index}`} className="text-sm font-semibold tracking-wide text-pine">
                  {name}
                </span>
              ))}
            </div>
          </div>
        </section>

        <section id="checks" className="scroll-mt-20">
          <div className="mx-auto max-w-6xl px-6 py-20 md:px-8">
            <Reveal>
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">Checks</p>
              <h2 className="display mt-3 max-w-lg text-4xl font-semibold tracking-tight">Three questions about one session.</h2>
            </Reveal>
            <div className="mt-12 grid gap-4 md:grid-cols-3">
              {CHECKS.map((item, index) => (
                <Reveal key={item.name} delay={index * 80}>
                  <article className="card-lift h-full rounded-2xl border border-line bg-paper-2 p-6">
                    <div className={`flex h-11 w-11 items-center justify-center rounded-xl ${item.wash}`}>
                      <item.icon className="h-5 w-5" />
                    </div>
                    <p className="mt-5 text-xs font-semibold uppercase tracking-[0.14em] text-ink-soft">{item.name}</p>
                    <h3 className="display mt-2 text-2xl font-semibold tracking-tight">{item.title}</h3>
                    <p className="mt-3 text-sm leading-relaxed text-ink-soft">{item.body}</p>
                  </article>
                </Reveal>
              ))}
            </div>
          </div>
        </section>

        <section id="customers" className="scroll-mt-20 border-t border-line">
          <div className="mx-auto max-w-6xl px-6 py-20 md:px-8">
            <Reveal>
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">Customers</p>
              <h2 className="display mt-3 max-w-xl text-4xl font-semibold tracking-tight">Any company with a page that should be a human.</h2>
            </Reveal>
            <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {CUSTOMERS.map((item, index) => (
                <Reveal key={item.name} delay={index * 60}>
                  <article className="card-lift h-full rounded-2xl border border-line bg-paper-2 p-6">
                    <h3 className="text-base font-semibold">{item.name}</h3>
                    <p className="mt-2 text-sm leading-relaxed text-ink-soft">{item.body}</p>
                  </article>
                </Reveal>
              ))}
            </div>
          </div>
        </section>

        <section id="product" className="scroll-mt-20 border-t border-line">
          <div className="mx-auto grid max-w-6xl gap-12 px-6 py-20 md:px-8 lg:grid-cols-2 lg:items-start">
            <Reveal>
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">Product</p>
              <h2 className="display mt-3 text-4xl font-semibold tracking-tight">What the dashboard shows.</h2>
              <p className="mt-4 max-w-md text-sm leading-relaxed text-ink-soft">
                Each session returns a recommendation and the numbers behind it. The operator sees human
                probability, deepfake risk, bot probability, and the top reason.
              </p>
              <ul className="mt-8 space-y-4 text-sm">
                {[
                  ["allow", "The session clears the policy you set.", "bg-pine"],
                  ["review", "A person looks at this one before it proceeds.", "bg-gold"],
                  ["block", "The page stops the session.", "bg-risk"],
                ].map(([label, copy, dot]) => (
                  <li key={label} className="grid grid-cols-[6.5rem_1fr] gap-4">
                    <span className="flex items-center gap-2 font-mono text-xs uppercase tracking-wide">
                      <span className={`h-2 w-2 rounded-full ${dot}`} />
                      {label}
                    </span>
                    <span className="text-ink-soft">{copy}</span>
                  </li>
                ))}
              </ul>
            </Reveal>
            <Reveal delay={100}>
              <pre className="overflow-x-auto rounded-2xl border border-line bg-paper-2 p-5 font-mono text-xs leading-7 text-ink shadow-card">
                <span className="text-ink-soft/70">{"// example evaluate response"}</span>
                {"\n"}
                {`{
  "recommendation": `}
                <span className="text-gold">&quot;review&quot;</span>
                {`,
  "human_probability": `}
                <span className="text-pine">0.41</span>
                {`,
  "deepfake_risk": `}
                <span className="text-gold">0.62</span>
                {`,
  "reasons": [
    "replayed_trajectory",
    "frozen_photo"
  ]
}`}
              </pre>
            </Reveal>
          </div>
        </section>

        <section id="how" className="scroll-mt-20 border-t border-line">
          <div className="mx-auto max-w-6xl px-6 py-20 md:px-8">
            <Reveal>
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">How it works</p>
              <h2 className="display mt-3 text-4xl font-semibold tracking-tight">From a page you own to a decision.</h2>
            </Reveal>
            <ol className="mt-12 grid gap-4 md:grid-cols-2">
              {STEPS.map((step, index) => (
                <Reveal key={step.n} delay={index * 70}>
                  <li className="h-full rounded-2xl border border-line bg-paper-2 p-6">
                    <p className="display text-3xl font-semibold text-pine">{step.n}</p>
                    <h3 className="mt-3 text-base font-semibold">{step.title}</h3>
                    <p className="mt-2 text-sm leading-relaxed text-ink-soft">{step.body}</p>
                  </li>
                </Reveal>
              ))}
            </ol>
          </div>
        </section>

        <section className="border-t border-line">
          <div className="mx-auto max-w-6xl px-6 py-20 md:px-8">
            <Reveal>
              <div className="max-w-2xl rounded-2xl border border-line bg-paper-2 p-8">
                <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">Limits</p>
                <h2 className="display mt-3 text-4xl font-semibold tracking-tight">What the score is.</h2>
                <p className="mt-4 text-sm leading-relaxed text-ink-soft">
                  A score is a cue about this session. It is not proof that someone is a unique person, and it is
                  not a document identity check. Camera and voice stay off unless that flow needs them. Raw media
                  is kept only when the company turns that on, and only for the retention window they set.
                </p>
              </div>
            </Reveal>
          </div>
        </section>

        <section className="border-t border-line bg-band text-band-fg">
          <div className="mx-auto flex max-w-6xl flex-col gap-8 px-6 py-20 md:flex-row md:items-end md:justify-between md:px-8 md:py-24">
            <div>
              <h2 className="display text-4xl font-semibold md:text-5xl">Put the check on your site.</h2>
              <p className="mt-4 max-w-md text-sm leading-relaxed text-band-muted">
                Get started joins the waitlist. We open access from there.
              </p>
            </div>
            <Link href="/waitlist" className="btn-accent inline-flex items-center justify-center px-5 py-3 text-sm">
              Get started
              <ArrowRight className="h-4 w-4" />
            </Link>
          </div>
        </section>
      </main>
      <SiteFooter />
    </div>
  );
}

function SignalStage() {
  return (
    <div className="rise relative" style={{ animationDelay: "180ms" }}>
      <svg viewBox="0 0 440 460" className="pointer-events-none absolute inset-0 h-full w-full" aria-hidden="true">
        <circle className="orbit" cx="220" cy="210" r="168" fill="none" stroke="currentColor" strokeOpacity="0.18" />
        <circle className="orbit orbit-slow" cx="220" cy="210" r="132" fill="none" stroke="var(--pine)" strokeOpacity="0.55" strokeDasharray="3 10" />
        <circle cx="220" cy="210" r="86" fill="none" stroke="var(--risk)" strokeOpacity="0.45" strokeDasharray="2 7" />
        <path
          className="trace-human"
          d="M28 250 C70 190 110 190 152 250 S236 310 278 250 S360 190 412 236"
          fill="none"
          stroke="var(--pine)"
          strokeWidth="2.4"
          strokeLinecap="round"
        />
        <path
          className="trace-risk"
          d="M28 286 L78 246 L118 312 L168 228 L214 300 L262 236 L310 318 L358 250 L412 292"
          fill="none"
          stroke="var(--risk)"
          strokeWidth="1.6"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
      <div className="relative px-2 pb-2 pt-16 sm:px-8">
        <SessionCard />
      </div>
    </div>
  );
}

function SessionCard() {
  const bars = [
    { label: "Human", value: "0.41", width: "41%", color: "bg-pine" },
    { label: "Deepfake", value: "0.62", width: "62%", color: "bg-gold" },
    { label: "Bot", value: "0.77", width: "77%", color: "bg-risk" },
  ];

  return (
    <div className="scan rounded-3xl border border-line bg-paper-2/90 shadow-card backdrop-blur-md">
      <div className="flex items-center justify-between border-b border-line px-5 py-3">
        <p className="text-xs font-semibold uppercase tracking-[0.16em] text-ink-soft">Session</p>
        <p className="flex items-center gap-2 font-mono text-xs uppercase tracking-wide text-gold">
          <span className="pulse-dot h-1.5 w-1.5 rounded-full bg-gold" />
          review
        </p>
      </div>
      <div className="space-y-4 px-5 py-5">
        {bars.map((bar, index) => (
          <div key={bar.label}>
            <div className="flex items-baseline justify-between text-sm">
              <span className="text-ink-soft">{bar.label}</span>
              <span className="font-mono tabular-nums">{bar.value}</span>
            </div>
            <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-track">
              <div
                className={`meter-fill h-full rounded-full ${bar.color}`}
                style={{ width: bar.width, animationDelay: `${280 + index * 120}ms` }}
              />
            </div>
          </div>
        ))}
      </div>
      <div className="border-t border-line px-5 py-4 text-sm">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-ink-soft">Top reason</p>
        <p className="mt-2 font-mono text-xs text-risk">replayed_trajectory</p>
        <p className="mt-1 font-mono text-xs text-ink-soft">frozen_photo</p>
      </div>
    </div>
  );
}
