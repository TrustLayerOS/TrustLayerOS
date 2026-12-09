"use client";

import { useEffect, useRef } from "react";
import CompliancePage from "@/app/(console)/compliance/page";
import TeamPage from "@/app/(console)/team/page";
import { X } from "lucide-react";

export type AccountSection = "team" | "compliance";

const sectionTitles: Record<AccountSection, string> = {
  team: "Team",
  compliance: "Compliance",
};

const sectionContent = {
  team: TeamPage,
  compliance: CompliancePage,
};

export function AccountSectionDialog({
  section,
  onClose,
}: {
  section: AccountSection;
  onClose: () => void;
}) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const Content = sectionContent[section];

  useEffect(() => {
    const dialog = dialogRef.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, []);

  return (
    <dialog
      ref={dialogRef}
      aria-label={sectionTitles[section]}
      onClose={onClose}
      onCancel={(event) => {
        event.preventDefault();
        dialogRef.current?.close();
      }}
      onKeyDown={(event) => {
        if (event.key === "Escape") {
          event.preventDefault();
          dialogRef.current?.close();
        }
      }}
      onClick={(event) => {
        if (event.target === event.currentTarget) dialogRef.current?.close();
      }}
      className="m-auto max-h-[90vh] w-[calc(100%-2rem)] max-w-5xl overflow-hidden rounded-2xl border border-border bg-background p-0 text-foreground shadow-2xl backdrop:bg-slate-950/70"
    >
      <div className="flex max-h-[90vh] flex-col">
        <div className="sticky top-0 z-10 flex justify-end border-b border-border bg-background/95 px-4 py-3 backdrop-blur">
          <button
            type="button"
            aria-label={`Close ${sectionTitles[section]}`}
            onClick={() => dialogRef.current?.close()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted transition-colors hover:bg-surface-hover hover:text-foreground"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto p-4 sm:p-6 [&>div]:!w-full [&>div]:!max-w-none">
          <Content />
        </div>
      </div>
    </dialog>
  );
}
