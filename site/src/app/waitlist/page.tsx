import Link from "next/link";
import { SiteFooter, SiteHeader } from "@/components/SiteChrome";
import { WaitlistForm } from "@/components/WaitlistForm";

export default function WaitlistPage() {
  return (
    <div>
      <SiteHeader />
      <main className="mx-auto grid max-w-6xl items-start gap-12 px-6 py-16 md:px-8 md:py-20 lg:grid-cols-[0.95fr_1.05fr]">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.18em] text-pine">Waitlist</p>
          <h1 className="display mt-4 text-5xl font-semibold leading-[1.05] tracking-tight">Get started.</h1>
          <p className="mt-5 max-w-md text-base leading-relaxed text-ink-soft">
            Tell us who you are and where the check should sit first. Signup, login, payment, reviews, calls,
            and hiring are the same product.
          </p>
          <p className="mt-8 text-sm text-ink-soft">
            Looking around first? <Link href="/" className="font-semibold text-pine hover:text-ink">Back to TrustLayer</Link>
          </p>
        </div>
        <WaitlistForm />
      </main>
      <SiteFooter />
    </div>
  );
}
