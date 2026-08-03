"use client";

import { Bell, Search, Key } from "lucide-react";
import { useState } from "react";

export function TopBar() {
  const [apiKey, setApiKey] = useState(() =>
    typeof window !== "undefined" ? localStorage.getItem("tl_api_key") ?? "" : ""
  );
  const [showKey, setShowKey] = useState(false);

  function saveKey(k: string) {
    setApiKey(k);
    if (typeof window !== "undefined") {
      localStorage.setItem("tl_api_key", k);
    }
  }

  return (
    <header className="h-14 shrink-0 flex items-center justify-between px-6 border-b border-zinc-800 bg-[#0d0d0f]">
      {/* Search placeholder */}
      <div className="flex items-center gap-2 text-zinc-500 text-sm">
        <Search className="w-4 h-4" />
        <span>Trust Operations Center</span>
      </div>

      <div className="flex items-center gap-3">
        {/* API Key input */}
        <div className="flex items-center gap-2">
          <Key className="w-3.5 h-3.5 text-zinc-500 shrink-0" />
          <input
            type={showKey ? "text" : "password"}
            placeholder="tl_secret_..."
            value={apiKey}
            onChange={(e) => saveKey(e.target.value)}
            onFocus={() => setShowKey(true)}
            onBlur={() => setShowKey(false)}
            className="bg-zinc-900 border border-zinc-700 rounded-lg px-3 py-1.5 text-xs text-zinc-200 placeholder-zinc-600 w-48 focus:outline-none focus:border-brand-500"
          />
        </div>

        {/* Alerts bell */}
        <button className="relative p-2 rounded-lg hover:bg-zinc-800 text-zinc-400 hover:text-white transition-colors">
          <Bell className="w-4 h-4" />
          <span className="absolute top-1.5 right-1.5 w-1.5 h-1.5 bg-red-500 rounded-full" />
        </button>

        {/* Avatar */}
        <div className="w-7 h-7 rounded-full bg-brand-600 flex items-center justify-center text-xs font-medium text-white">
          A
        </div>
      </div>
    </header>
  );
}
