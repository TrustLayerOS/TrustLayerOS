"use client";

import { FormEvent, useEffect, useState } from "react";
import { ArrowRight } from "lucide-react";
import { WaitlistConfirm } from "@/components/AccessShell";
import { readWaitlist, saveWaitlist, type WaitlistEntry } from "@/lib/access";

const EMPTY = { name: "", email: "", company: "" };

export function WaitlistForm() {
  const [entry, setEntry] = useState(EMPTY);
  const [saved, setSaved] = useState<WaitlistEntry | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    const existing = readWaitlist();
    if (existing?.email) setSaved(existing);
  }, []);

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    const next = {
      name: entry.name.trim(),
      email: entry.email.trim(),
      company: entry.company.trim(),
    };
    if (!next.name || !next.company) {
      setError("Add your name and company.");
      return;
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(next.email)) {
      setError("Use a work email address.");
      return;
    }
    const record: WaitlistEntry = {
      ...next,
      source: "form",
      apiKeyRequested: readWaitlist()?.apiKeyRequested ?? false,
    };
    saveWaitlist(record);
    setSaved(record);
    setError("");
  }

  if (saved) {
    return (
      <div className="space-y-6">
        <WaitlistConfirm
          name={saved.name}
          email={saved.email}
          company={saved.company}
          requestKey={saved.apiKeyRequested}
        />
        <button
          type="button"
          className="text-sm font-semibold text-pine hover:text-ink"
          onClick={() => {
            setEntry({ name: saved.name, email: saved.email, company: saved.company });
            setSaved(null);
          }}
        >
          Edit details
        </button>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="grid gap-4">
      <Field label="Name" value={entry.name} autoComplete="name" onChange={(name) => setEntry({ ...entry, name })} />
      <Field
        label="Work email"
        type="email"
        value={entry.email}
        autoComplete="email"
        onChange={(email) => setEntry({ ...entry, email })}
      />
      <Field
        label="Company"
        value={entry.company}
        autoComplete="organization"
        onChange={(company) => setEntry({ ...entry, company })}
      />
      {error && <p className="text-sm text-risk">{error}</p>}
      <button type="submit" className="btn-accent mt-2 inline-flex w-full items-center justify-center px-4 py-3 text-sm">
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
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  type?: string;
  autoComplete?: string;
}) {
  return (
    <label className="block text-sm">
      <span className="font-medium">{label}</span>
      <input
        type={type}
        value={value}
        autoComplete={autoComplete}
        onChange={(event) => onChange(event.target.value)}
        className="mt-1.5 w-full rounded-xl border border-line bg-paper px-3 py-2.5 text-sm outline-none transition-colors focus:border-pine"
      />
    </label>
  );
}
