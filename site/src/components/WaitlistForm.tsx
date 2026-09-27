"use client";

import { FormEvent, useEffect, useState } from "react";
import { ArrowRight, Check } from "lucide-react";

const STORAGE_KEY = "trustlayer.waitlist";

const USES = [
  "Signup",
  "Login",
  "Payment",
  "Reviews",
  "Calls",
  "Hiring",
  "Something else",
] as const;

type Entry = {
  name: string;
  email: string;
  company: string;
  website: string;
  use: string;
};

const EMPTY: Entry = { name: "", email: "", company: "", website: "", use: "Signup" };

export function WaitlistForm() {
  const [entry, setEntry] = useState<Entry>(EMPTY);
  const [saved, setSaved] = useState<Entry | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return;
      const parsed = JSON.parse(raw) as Entry;
      if (parsed?.email) setSaved(parsed);
    } catch {
      localStorage.removeItem(STORAGE_KEY);
    }
  }, []);

  function update(field: keyof Entry, value: string) {
    setEntry((current) => ({ ...current, [field]: value }));
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    const next = {
      name: entry.name.trim(),
      email: entry.email.trim(),
      company: entry.company.trim(),
      website: entry.website.trim(),
      use: entry.use,
    };
    if (!next.name || !next.company) {
      setError("Add your name and company.");
      return;
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(next.email)) {
      setError("Use a work email address.");
      return;
    }
    localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
    setSaved(next);
    setError("");
  }

  if (saved) {
    return (
      <div className="rounded-2xl border border-pine/30 bg-pine-soft p-6 shadow-card md:p-8">
        <div className="flex h-10 w-10 items-center justify-center rounded-full bg-pine text-on-pine">
          <Check className="h-5 w-5" />
        </div>
        <h2 className="display mt-5 text-3xl font-semibold tracking-tight">You&apos;re on the waitlist.</h2>
        <p className="mt-3 text-sm leading-relaxed text-ink-soft">
          {saved.name}, we have {saved.email} for {saved.company}
          {saved.use ? `, starting with ${saved.use.toLowerCase()}` : ""}.
        </p>
        <p className="mt-4 text-xs leading-relaxed text-ink-soft">
          This preview keeps the request on this device. The waitlist server comes next.
        </p>
        <button
          type="button"
          className="mt-6 text-sm font-semibold text-pine hover:text-ink"
          onClick={() => {
            localStorage.removeItem(STORAGE_KEY);
            setEntry(saved);
            setSaved(null);
          }}
        >
          Change request
        </button>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="rounded-2xl border border-line bg-paper-2 p-6 shadow-card md:p-8">
      <div className="grid gap-4">
        <Field label="Name" value={entry.name} onChange={(value) => update("name", value)} autoComplete="name" />
        <Field
          label="Work email"
          type="email"
          value={entry.email}
          onChange={(value) => update("email", value)}
          autoComplete="email"
        />
        <Field
          label="Company"
          value={entry.company}
          onChange={(value) => update("company", value)}
          autoComplete="organization"
        />
        <Field
          label="Website"
          value={entry.website}
          onChange={(value) => update("website", value)}
          autoComplete="url"
          placeholder="https://"
        />
        <label className="block text-sm">
          <span className="font-medium">Where the check goes first</span>
          <select
            className="mt-1.5 w-full rounded-lg border border-line bg-paper px-3 py-2.5 text-sm outline-none focus:border-pine"
            value={entry.use}
            onChange={(event) => update("use", event.target.value)}
          >
            {USES.map((use) => (
              <option key={use}>{use}</option>
            ))}
          </select>
        </label>
      </div>
      {error && <p className="mt-4 text-sm text-risk">{error}</p>}
      <button
        type="submit"
        className="btn-accent mt-6 inline-flex w-full items-center justify-center px-4 py-3 text-sm"
      >
        Join the waitlist
        <ArrowRight className="h-4 w-4" />
      </button>
    </form>
  );
}

function Field({
  label,
  value,
  onChange,
  type = "text",
  autoComplete,
  placeholder,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  type?: string;
  autoComplete?: string;
  placeholder?: string;
}) {
  return (
    <label className="block text-sm">
      <span className="font-medium">{label}</span>
      <input
        type={type}
        value={value}
        autoComplete={autoComplete}
        placeholder={placeholder}
        onChange={(event) => onChange(event.target.value)}
        className="mt-1.5 w-full rounded-lg border border-line bg-paper px-3 py-2.5 text-sm outline-none transition-colors placeholder:text-ink-soft/60 focus:border-pine"
      />
    </label>
  );
}
