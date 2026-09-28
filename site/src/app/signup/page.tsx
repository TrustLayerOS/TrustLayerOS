import { AccessShell } from "@/components/AccessShell";
import { AuthPanel } from "@/components/AuthPanel";

export default function SignUpPage() {
  return (
    <AccessShell
      kicker="Sign up"
      title="Create your account."
      lede="Google is the account. Signing up adds you to the waitlist. We open the product from there."
    >
      <AuthPanel mode="signup" />
    </AccessShell>
  );
}
