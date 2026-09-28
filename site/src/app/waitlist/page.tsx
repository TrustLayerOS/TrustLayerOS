import { AccessShell } from "@/components/AccessShell";
import { WaitlistForm } from "@/components/WaitlistForm";

export default function WaitlistPage() {
  return (
    <AccessShell
      kicker="Waitlist"
      title="Get started."
      lede="Name, work email, and company. Signup and sign-in with Google land on this same list."
    >
      <WaitlistForm />
    </AccessShell>
  );
}
