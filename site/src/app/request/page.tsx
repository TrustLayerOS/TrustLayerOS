import { AccessShell } from "@/components/AccessShell";
import { AuthPanel } from "@/components/AuthPanel";

export default function RequestKeyPage() {
  return (
    <AccessShell
      kicker="API key"
      title="Request a key."
      lede="Sign in with Google first. The confirmation is a place on the waitlist, not a live key."
    >
      <AuthPanel mode="key" />
    </AccessShell>
  );
}
