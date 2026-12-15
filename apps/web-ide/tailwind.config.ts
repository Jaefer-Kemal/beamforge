import type { Config } from "tailwindcss";

const NEUTRAL = {
  50: "#f6f7f3", 100: "#eceee8", 200: "#dde1d9", 300: "#c6ccc2", 400: "#9aa59d",
  500: "#66716a", 600: "#515b55", 700: "#3a433e", 800: "#26302b", 900: "#1a2420", 950: "#121915",
};
const SIGNAL = {
  50: "rgb(var(--sig-50) / <alpha-value>)",
  100: "rgb(var(--sig-100) / <alpha-value>)",
  200: "rgb(var(--sig-200) / <alpha-value>)",
  300: "rgb(var(--sig-300) / <alpha-value>)",
  400: "rgb(var(--sig-400) / <alpha-value>)",
  500: "rgb(var(--sig-500) / <alpha-value>)",
  600: "rgb(var(--sig-600) / <alpha-value>)",
  700: "rgb(var(--sig-700) / <alpha-value>)",
  800: "rgb(var(--sig-800) / <alpha-value>)",
  900: "rgb(var(--sig-900) / <alpha-value>)",
  950: "rgb(var(--sig-950) / <alpha-value>)",
};
const ERROR = {
  50: "#fdf3f1", 100: "#fbe4df", 200: "#f6c5bc", 300: "#f4a294", 400: "#f0705f",
  500: "#c4321f", 600: "#b42318", 700: "#912018", 800: "#731c17", 900: "#551510", 950: "#330b07",
};
const SUCCESS = {
  50: "#eff8f2", 100: "#dbefe2", 200: "#b7dfc5", 300: "#8dd3a9", 400: "#62c08a",
  500: "#2f7d4f", 600: "#276b43", 700: "#20573a", 800: "#1a4630", 900: "#143624", 950: "#0b2216",
};
const WARNING = {
  50: "#fbf6ea", 100: "#f6ead0", 200: "#ecd49f", 300: "#e3bd6e", 400: "#d9a441",
  500: "#8a5a00", 600: "#734b00", 700: "#5e3d00", 800: "#4a3000", 900: "#362300", 950: "#211500",
};

const config: Config = {
  content: [
    "./src/pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/components/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  darkMode: ["class", ".theme-dark"],
  theme: {
    extend: {
      colors: {
        // One palette for the whole app, shared with the landing page.
        // Scale names are kept so existing utility classes resolve to it:
        //   slate/gray  -> green-gray neutral
        //   amber       -> Erlang red (the single accent)
        //   rose/red    -> error
        //   emerald     -> success
        //   orange      -> warning
        //   blue, sky, cyan, indigo, violet, purple, teal, pink -> neutral ink (no decorative hues)
        slate: NEUTRAL,
        gray: NEUTRAL,
        blue: NEUTRAL,
        sky: NEUTRAL,
        cyan: NEUTRAL,
        indigo: NEUTRAL,
        violet: NEUTRAL,
        purple: NEUTRAL,
        teal: NEUTRAL,
        pink: NEUTRAL,
        amber: SIGNAL,
        rose: ERROR,
        red: ERROR,
        emerald: SUCCESS,
        green: SUCCESS,
        orange: WARNING,
        yellow: WARNING,
        white: "#fbfbf9",
        ios: {
          blue: NEUTRAL[700],
          "blue-hover": NEUTRAL[800],
          slate: "#18212b",
          muted: NEUTRAL[500],
          dim: NEUTRAL[400],
          emerald: SUCCESS[600],
          amber: SIGNAL[500],
          "amber-hover": SIGNAL[600],
          violet: NEUTRAL[600],
          crimson: ERROR[600],
          surface: "var(--bf-surface)",
          border: "var(--bf-rule)",
        },
        glass: {
          "panel-bg": "var(--bf-surface)",
          "panel-border": "var(--bf-rule)",
          "popover-bg": "var(--bf-surface)",
          "popover-border": "var(--bf-rule-strong)",
          "dark-panel-bg": "var(--bf-surface)",
          "dark-panel-border": "var(--bf-rule)",
          "dark-popover-bg": "var(--bf-surface)",
          "dark-popover-border": "var(--bf-rule-strong)",
        },
        bf: {
          bg: "var(--bf-bg)",
          surface: "var(--bf-surface)",
          "surface-2": "var(--bf-surface-2)",
          rule: "var(--bf-rule)",
          "rule-strong": "var(--bf-rule-strong)",
          ink: "var(--bf-text-primary)",
          "ink-2": "var(--bf-text-secondary)",
          muted: "var(--bf-text-muted)",
          accent: "var(--bf-accent)",
          "accent-hover": "var(--bf-accent-hover)",
          "on-accent": "var(--bf-on-accent)",
          pass: "var(--bf-pass)",
          fail: "var(--bf-fail)",
          warn: "var(--bf-warn)",
          submit: "var(--bf-accent)",
          "submit-hover": "var(--bf-accent-hover)",
          run: NEUTRAL[700],
          "run-hover": NEUTRAL[800],
          hint: NEUTRAL[600],
        },
      },
      fontFamily: {
        sans: ["var(--font-inter)", "system-ui", "sans-serif"],
        mono: [
          "var(--font-jetbrains-mono)",
          "JetBrains Mono",
          "Fira Code",
          "ui-monospace",
          "monospace",
        ],
      },
      boxShadow: {
        "glass-panel": "none",
        "glass-popover": "var(--bf-shadow-pop)",
        "glass-float": "var(--bf-shadow-pop)",
        "glass-pill": "none",
        "obsidian-card": "none",
        "obsidian-popover": "var(--bf-shadow-pop)",
        "obsidian-glow": "none",
        "emerald-glow": "none",
        "amber-glow": "none",
        "crimson-glow": "none",
        "blue-glow": "none",
      },
      backdropBlur: {
        xs: "4px",
        sm: "8px",
        md: "16px",
        lg: "24px",
        xl: "28px",
        "2xl": "40px",
        "3xl": "64px",
      },
      animation: {
        "progress-pulse": "none",
        "stage-spin": "stage-spinner 0.9s linear infinite",
        "xp-glow": "none",
        "pulse-packet": "pulse-packet 1.5s infinite ease-in-out",
        "slide-down": "slide-down 0.2s cubic-bezier(0.16, 1, 0.3, 1)",
        "fade-in": "fade-in 0.18s ease-out",
      },
      keyframes: {
        "progress-pulse": {
          "0%, 100%": { boxShadow: "0 0 0 0 rgba(16, 185, 129, 0.50)" },
          "50%": { boxShadow: "0 0 0 5px rgba(16, 185, 129, 0)" },
        },
        "stage-spinner": {
          to: { transform: "rotate(360deg)" },
        },
        "xp-glow": {
          "0%, 100%": { boxShadow: "0 0 8px rgba(245, 158, 11, 0.30)" },
          "50%": { boxShadow: "0 0 20px rgba(245, 158, 11, 0.65)" },
        },
        "pulse-packet": {
          "0%": { transform: "scale(0.95)", opacity: "0.85" },
          "50%": { transform: "scale(1.15)", opacity: "1" },
          "100%": { transform: "scale(0.95)", opacity: "0.85" },
        },
        "slide-down": {
          from: { opacity: "0", transform: "translateY(-8px)" },
          to: { opacity: "1", transform: "translateY(0)" },
        },
        "fade-in": {
          from: { opacity: "0" },
          to: { opacity: "1" },
        },
      },
    },
  },
  plugins: [],
};

export default config;
