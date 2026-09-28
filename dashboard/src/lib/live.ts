"use client";

import { useEffect, useState } from "react";

/** SWR refresh interval. Returns 0 while the browser tab is hidden. */
export function useVisiblePoll(ms: number): number {
  const [visible, setVisible] = useState(true);
  useEffect(() => {
    const sync = () => setVisible(document.visibilityState === "visible");
    sync();
    document.addEventListener("visibilitychange", sync);
    return () => document.removeEventListener("visibilitychange", sync);
  }, []);
  return visible ? ms : 0;
}
