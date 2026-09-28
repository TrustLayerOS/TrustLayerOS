"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Menu, X } from "lucide-react";
import { ThemeToggle } from "@/components/ThemeToggle";
import { readAccount, type Account } from "@/lib/access";

const NAV = [
  { href: "/#checks", label: "Checks" },
  { href: "/#customers", label: "Customers" },
  { href: "/#product", label: "Product" },
  { href: "/#how", label: "How it works" },
] as const;

export function SiteHeader() {
  const [open, setOpen] = useState(false);
  const [account, setAccount] = useState<Account | null>(null);

  useEffect(() => {
    const sync = () => setAccount(readAccount());
    sync();
    window.addEventListener("trustlayer-access", sync);
    return () => window.removeEventListener("trustlayer-access", sync);
  }, []);

  return (
    <header className="sticky top-0 z-50 border-b border-line bg-paper/75 shadow-[0_18px_50px_-28px_rgba(12,18,24,0.45)] backdrop-blur-xl">
      <div className="sensor-bar" />
      <div className="mx-auto grid h-16 w-full max-w-6xl grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-4 px-6 md:px-8">
        <Link href="/" className="display shrink-0 text-lg font-semibold">
          TrustLayer
        </Link>
        <nav className="hidden items-center justify-center gap-6 lg:flex" aria-label="Primary">
          {NAV.map((item) => (
            <Link key={item.href} href={item.href} className="whitespace-nowrap text-sm text-ink-soft transition-colors hover:text-ink">
              {item.label}
            </Link>
          ))}
        </nav>
        <div className="flex shrink-0 items-center justify-end gap-2">
          <ThemeToggle />
          <Link href="/signin" className="hidden whitespace-nowrap text-sm font-semibold text-ink-soft hover:text-ink sm:inline">
            {account ? account.name.split(" ")[0] : "Sign in"}
          </Link>
          <Link href="/waitlist" className="btn-accent hidden items-center whitespace-nowrap px-4 py-2 text-sm sm:inline-flex">
            Get started
          </Link>
          <button
            type="button"
            className="inline-flex h-9 w-9 items-center justify-center rounded-full border border-line bg-paper-2 lg:hidden"
            aria-expanded={open}
            aria-label={open ? "Close menu" : "Open menu"}
            onClick={() => setOpen((v) => !v)}
          >
            {open ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>
      </div>
      {open && (
        <nav className="border-t border-line px-6 py-4 lg:hidden" aria-label="Mobile">
          <div className="flex flex-col gap-1">
            {NAV.map((item) => (
              <Link key={item.href} href={item.href} className="rounded-md px-2 py-2.5 text-sm" onClick={() => setOpen(false)}>
                {item.label}
              </Link>
            ))}
            <Link href="/signin" className="rounded-md px-2 py-2.5 text-sm" onClick={() => setOpen(false)}>
              {account ? account.name.split(" ")[0] : "Sign in"}
            </Link>
            <Link href="/signup" className="rounded-md px-2 py-2.5 text-sm" onClick={() => setOpen(false)}>
              Sign up
            </Link>
            <Link href="/request" className="rounded-md px-2 py-2.5 text-sm" onClick={() => setOpen(false)}>
              Request an API key
            </Link>
            <Link href="/waitlist" className="btn-accent mt-2 inline-flex items-center justify-center px-3 py-2.5 text-sm" onClick={() => setOpen(false)}>
              Get started
            </Link>
          </div>
        </nav>
      )}
    </header>
  );
}

export function SiteFooter() {
  return (
    <footer className="border-t border-line">
      <div className="mx-auto grid max-w-6xl gap-10 px-6 py-14 md:grid-cols-[1.4fr_1fr_1fr] md:px-8">
        <div>
          <p className="display text-lg font-semibold">TrustLayer</p>
          <p className="mt-3 max-w-xs text-sm leading-relaxed text-ink-soft">
            Are-you-human security for the company that owns the site.
          </p>
        </div>
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.16em] text-pine">Product</p>
          <ul className="mt-3 space-y-2 text-sm text-ink-soft">
            {NAV.map((item) => (
              <li key={item.href}>
                <Link href={item.href} className="hover:text-ink">
                  {item.label}
                </Link>
              </li>
            ))}
          </ul>
        </div>
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.16em] text-pine">Access</p>
          <ul className="mt-3 space-y-2 text-sm text-ink-soft">
            <li>
              <Link href="/signup" className="hover:text-ink">
                Sign up
              </Link>
            </li>
            <li>
              <Link href="/signin" className="hover:text-ink">
                Sign in
              </Link>
            </li>
            <li>
              <Link href="/request" className="hover:text-ink">
                Request an API key
              </Link>
            </li>
            <li>
              <Link href="/waitlist" className="hover:text-ink">
                Join the waitlist
              </Link>
            </li>
          </ul>
        </div>
      </div>
      <div className="border-t border-line">
        <p className="mx-auto max-w-6xl px-6 py-5 text-xs text-ink-soft md:px-8">
          Scores describe a session. They are not proof of personhood.
        </p>
      </div>
    </footer>
  );
}
