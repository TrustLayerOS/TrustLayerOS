import { AccessShell } from "@/components/AccessShell";
import { AuthPanel } from "@/components/AuthPanel";

export default function SignInPage() {
  return (
    <AccessShell
      kicker="Sign in"
      title="Continue with Google."
      lede="Sign in uses the same Google account. A new sign-in is added to the waitlist."
    >
      <AuthPanel mode="signin" />
    </AccessShell>
  );
}
