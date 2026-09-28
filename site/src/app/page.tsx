import Link from "next/link";
import { ArrowRight, AudioLines, Bot, ScanFace } from "lucide-react";
import { DepthFrame, HeroField } from "@/components/HeroField";
import { HumanGate } from "@/components/HumanGate";
import { Reveal } from "@/components/Reveal";
import { SessionDeck } from "@/components/SessionDeck";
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
    <HumanGate>
    <div>
      <SiteHeader />
      <main>
        <section className="relative isolate overflow-hidden">
          <div className="hero-grid pointer-events-none absolute inset-0" />
          <HeroField />
          <div className="hero-scrim pointer-events-none absolute inset-0" />
          <div className="pointer-events-none absolute -left-24 top-10 h-64 w-64 rounded-full bg-pine/15 blur-3xl" />
          <div className="pointer-events-none absolute bottom-0 right-[12%] h-72 w-72 rounded-full bg-risk/10 blur-3xl" />
          <div className="relative z-10 mx-auto grid min-h-[calc(100svh-4.25rem)] max-w-6xl items-center gap-14 px-6 py-16 md:px-8 md:py-20 lg:grid-cols-[1.05fr_0.95fr] lg:gap-8">
            <div className="min-w-0">
              <p className="rise flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.2em] text-pine">
                <span className="pulse-dot h-1.5 w-1.5 rounded-full bg-pine" />
                Are you human
              </p>
              <h1 className="display rise mt-5 max-w-xl text-[2.55rem] font-semibold leading-[0.96] sm:text-5xl md:text-6xl lg:text-7xl" style={{ animationDelay: "80ms" }}>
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
            <DepthFrame>
              <SessionDeck />
            </DepthFrame>
          </div>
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
                  <article className="card-lift depth-panel h-full rounded-2xl border border-line bg-paper-2 p-6">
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
                  <article className="card-lift depth-panel h-full rounded-2xl border border-line bg-paper-2 p-6">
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
              <Link href="/request" className="btn-quiet mt-6 inline-flex items-center px-4 py-2 text-sm">
                Request an API key
              </Link>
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
              <div className="relative isolate pb-14 pr-12">
                <div className="absolute inset-4 -z-10 translate-x-4 translate-y-5 rounded-2xl border border-line bg-pine-soft/80" />
                <div className="absolute inset-4 -z-20 translate-x-8 translate-y-10 rounded-2xl border border-pine/20 bg-paper" />
              <pre className="depth-panel relative overflow-x-auto rounded-2xl border border-line bg-paper-2/95 p-5 font-mono text-xs leading-7 text-ink backdrop-blur-sm">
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
              </div>
            </Reveal>
          </div>
        </section>

        <section id="how" className="scroll-mt-20 border-t border-line">
          <div className="mx-auto max-w-6xl px-6 py-20 md:px-8">
            <Reveal>
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">How it works</p>
              <h2 className="display mt-3 text-4xl font-semibold tracking-tight">From a page you own to a decision.</h2>
            </Reveal>
            <ol className="mt-12 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
              {STEPS.map((step, index) => (
                <Reveal key={step.n} delay={index * 70}>
                  <li className="card-lift depth-panel relative h-full rounded-2xl border border-line bg-paper-2 p-6">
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
              <div className="depth-panel relative overflow-hidden rounded-3xl border border-line bg-paper-2 p-8 md:p-12">
                <div className="pointer-events-none absolute -right-16 -top-16 h-48 w-48 rounded-full bg-pine/10 blur-3xl" />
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
    </HumanGate>
  );
}

