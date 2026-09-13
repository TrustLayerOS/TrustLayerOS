"use client";

import useSWR from "swr";
import { listTenants } from "@/lib/platform";

export function TenantFilter({
  value,
  onChange,
}: {
  value: string;
  onChange: (orgId: string) => void;
}) {
  const { data } = useSWR("hq-tenants", listTenants);

  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="w-full max-w-md bg-surface-2 border border-border rounded-lg px-3 py-2 text-sm text-foreground"
    >
      <option value="">All tenants</option>
      {(data?.tenants ?? []).map((t) => (
        <option key={t.id} value={t.id}>
          {t.name}
        </option>
      ))}
    </select>
  );
}
