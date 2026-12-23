// Supported locales and the default. English is the out-of-box language; Vietnamese,
// Korean, Chinese, Spanish and Japanese can be switched from Settings. Chinese ("zh") is
// also kept so the upstream original can be compared.
export const LOCALES = ["en", "vi", "ko", "zh", "es", "ja"] as const;
export type Locale = (typeof LOCALES)[number];

// Default display language is English. NEXT_PUBLIC_LOCALE can override it at build time;
// at runtime the value the user picks in Settings (cookie / localStorage) wins.
export const DEFAULT_LOCALE: Locale = "en";

// Native label for each locale shown in the language picker. A language name is always
// written in its own language, so these are fixed strings, not translation targets.
export const LOCALE_LABELS: Record<Locale, string> = {
  en: "English",
  vi: "Tiếng Việt",
  ko: "한국어",
  zh: "中文",
  es: "Español",
  ja: "日本語",
};

// Key under which the user's chosen display language is stored. The UI reads
// localStorage; the cookie carries the same value for a future server-side read.
export const LOCALE_COOKIE = "artex_locale";
export const LOCALE_STORAGE_KEY = "artex_locale";

// Narrows an arbitrary string to a supported locale.
export function isLocale(raw: unknown): raw is Locale {
  return typeof raw === "string" && (LOCALES as readonly string[]).includes(raw);
}

// Resolves the active locale at build time. This has to work with the static export
// (next.config `output: "export"`), so it reads an env var instead of cookies()/headers().
// An empty or unsupported NEXT_PUBLIC_LOCALE falls back to the default. The value only
// feeds the prerendered HTML; the client overrides it from the cookie.
export function resolveLocale(): Locale {
  const raw = process.env.NEXT_PUBLIC_LOCALE;
  return isLocale(raw) ? raw : DEFAULT_LOCALE;
}
