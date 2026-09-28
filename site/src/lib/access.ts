export type Account = {
  email: string;
  name: string;
  picture?: string;
};

export type WaitlistEntry = {
  name: string;
  email: string;
  company: string;
  source: "form" | "google";
  apiKeyRequested: boolean;
};

const ACCOUNT_KEY = "trustlayer.account";
const WAITLIST_KEY = "trustlayer.waitlist";

export function readAccount(): Account | null {
  return readJson<Account>(ACCOUNT_KEY, (value) => Boolean(value?.email));
}

export function readWaitlist(): WaitlistEntry | null {
  return readJson<WaitlistEntry>(WAITLIST_KEY, (value) => Boolean(value?.email));
}

export function saveAccount(account: Account) {
  localStorage.setItem(ACCOUNT_KEY, JSON.stringify(account));
  window.dispatchEvent(new Event("trustlayer-access"));
}

export function saveWaitlist(entry: WaitlistEntry) {
  localStorage.setItem(WAITLIST_KEY, JSON.stringify(entry));
  window.dispatchEvent(new Event("trustlayer-access"));
}

export function joinFromGoogle(account: Account, requestKey: boolean) {
  saveAccount(account);
  const current = readWaitlist();
  saveWaitlist({
    name: account.name || current?.name || "",
    email: account.email,
    company: current?.company || "",
    source: "google",
    apiKeyRequested: Boolean(current?.apiKeyRequested || requestKey),
  });
}

export function clearAccount() {
  localStorage.removeItem(ACCOUNT_KEY);
  window.dispatchEvent(new Event("trustlayer-access"));
}

export function profileFromGoogleCredential(credential: string): Account {
  const payload = credential.split(".")[1];
  if (!payload) throw new Error("Google did not return a profile.");
  const json = JSON.parse(
    decodeURIComponent(
      atob(payload.replace(/-/g, "+").replace(/_/g, "/"))
        .split("")
        .map((char) => `%${char.charCodeAt(0).toString(16).padStart(2, "0")}`)
        .join("")
    )
  ) as { email?: string; name?: string; picture?: string };
  if (!json.email) throw new Error("Google did not return an email.");
  return { email: json.email, name: json.name || json.email, picture: json.picture };
}

function readJson<T>(key: string, ok: (value: T) => boolean): T | null {
  try {
    const raw = localStorage.getItem(key);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as T;
    return ok(parsed) ? parsed : null;
  } catch {
    return null;
  }
}
