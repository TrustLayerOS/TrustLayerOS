import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./src/**/*.{js,ts,jsx,tsx}"],
  theme: {
    extend: {
      colors: {
        paper: "var(--paper)",
        "paper-2": "var(--paper-2)",
        ink: "var(--ink)",
        "ink-soft": "var(--ink-soft)",
        line: "var(--line)",
        terra: "var(--terra)",
        "terra-deep": "var(--terra-deep)",
        pine: "var(--pine)",
        "pine-soft": "var(--pine-soft)",
        gold: "var(--gold)",
        "gold-soft": "var(--gold-soft)",
        risk: "var(--risk)",
        "risk-soft": "var(--risk-soft)",
        night: "var(--night)",
        track: "var(--track)",
        "on-accent": "var(--on-accent)",
        "on-pine": "var(--on-pine)",
        band: "var(--band)",
        "band-fg": "var(--band-fg)",
        "band-muted": "var(--band-muted)",
      },
      fontFamily: {
        sans: ["var(--font-sans)", "ui-sans-serif", "system-ui", "sans-serif"],
        display: ["var(--font-display)", "ui-sans-serif", "sans-serif"],
        mono: ["var(--font-mono)", "ui-monospace", "monospace"],
      },
      boxShadow: {
        card: "0 1px 0 color-mix(in srgb, var(--ink) 6%, transparent), 0 24px 60px color-mix(in srgb, var(--ink) 8%, transparent)",
      },
    },
  },
  plugins: [],
};

export default config;
