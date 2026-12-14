export const DEFAULT_LOCALE = "en";
export const SUPPORTED_LOCALES = ["en", "fil", "zh-CN"] as const;
export type AppLocale = (typeof SUPPORTED_LOCALES)[number];
export const LOCALE_STORAGE_KEY = "artex_locale";

export function resolveLocale(value: string | null | undefined): AppLocale {
  const raw = (value ?? "").trim();
  if (/^(?:fil|tl)(?:-|$)/i.test(raw)) return "fil";
  if (/^zh(?:-(?:CN|Hans))?$/i.test(raw)) return "zh-CN";
  if (/^en(?:-|$)/i.test(raw)) return "en";
  return DEFAULT_LOCALE;
}
