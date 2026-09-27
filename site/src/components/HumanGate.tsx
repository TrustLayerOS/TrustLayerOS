"use client";

import { useEffect, useRef, useState } from "react";

const GATE_KEY = "trustlayer.gate";
export function HumanGate({ children }: { children: React.ReactNode }) {
  const [passed, setPassed] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [warnTick, setWarnTick] = useState(0);
  const stageRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (document.documentElement.dataset.gate === "passed") setPassed(true);
  }, []);

  useEffect(() => {
    if (passed) document.documentElement.classList.remove("gate-lock");
    else document.documentElement.classList.add("gate-lock");
    return () => document.documentElement.classList.remove("gate-lock");
  }, [passed]);

  function enter() {
    if (leaving || passed) return;
    setLeaving(true);
    try {
      sessionStorage.setItem(GATE_KEY, "1");
    } catch {
      /* private mode */
    }
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    window.setTimeout(() => {
      document.documentElement.dataset.gate = "passed";
      setPassed(true);
    }, reduce ? 220 : 1100);
  }

  function refuse() {
    if (leaving) return;
    setWarnTick((tick) => tick + 1);
  }

  function onMove(event: React.PointerEvent<HTMLDivElement>) {
    const el = stageRef.current;
    if (!el || leaving) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const rect = el.getBoundingClientRect();
    const x = (event.clientX - rect.left) / rect.width - 0.5;
    const y = (event.clientY - rect.top) / rect.height - 0.5;
    el.style.setProperty("--ry", `${x * 8}deg`);
    el.style.setProperty("--rx", `${y * -5}deg`);
  }

  const warning = warnTick > 0;

  return (
    <>
      {children}
      {!passed && (
        <div className={`human-gate ${leaving ? "is-leaving" : ""} ${warning && !leaving ? "is-warning" : ""}`}>
          <div ref={stageRef} className="gate-panel" onPointerMove={onMove}>
            <div className="gate-aperture" aria-hidden="true" />
            <div key={warnTick} className="gate-stack">
              <span className="gate-sheet gate-sheet-a" aria-hidden="true" />
              <span className="gate-sheet gate-sheet-b" aria-hidden="true" />
              <div className="gate-plate">
                <span className="gate-scan" aria-hidden="true" />
                <p className={`gate-kicker ${warning && !leaving ? "is-stop" : ""}`}>
                  <span className="gate-dot" />
                  {warning && !leaving ? "Check stopped" : "Session check"}
                </p>
                <h1 className="gate-question">Are you human?</h1>
                <ul className="gate-signals">
                  <li>Bots<i /></li>
                  <li>Deepfake<i /></li>
                  <li>Voice<i /></li>
                  <li>Agents<i /></li>
                </ul>
                <div className="gate-choices">
                  <button type="button" className="gate-choice gate-yes" onClick={enter} disabled={leaving}>
                    Yes
                  </button>
                  <button type="button" className={`gate-choice gate-no ${warning && !leaving ? "is-error" : ""}`} onClick={refuse} disabled={leaving}>
                    No
                  </button>
                </div>
                {warning && !leaving && (
                  <p className="gate-alert" role="alert">
                    That answer does not enter.
                  </p>
                )}
              </div>
            </div>
            {warning && !leaving && <div key={`flash-${warnTick}`} className="gate-flash" aria-hidden="true" />}
          </div>
        </div>
      )}
    </>
  );
}
