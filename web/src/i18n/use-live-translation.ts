"use client";

import { useMemo } from "react";

import { useTranslation } from "react-i18next";

// Keep react-i18next's reactive t for rendering (including React Compiler caches).
// Lifecycle callbacks can use liveT without refetching editable settings on a
// language change; it reads the current language when each callback runs.
export function useLiveTranslation() {
  const translation = useTranslation();
  const { t, i18n } = translation;
  const liveT = useMemo(() => i18n.t.bind(i18n), [i18n]);
  // Read reactive `t` so React Compiler invalidates memo caches on language switches.
  const raw = t.length >= 0 ? (i18n.resolvedLanguage ?? i18n.language ?? "") : "";
  const isZh = /^zh(?:-(?:CN|Hans))?$/i.test(raw);
  const isFil = /^(?:fil|tl)(?:-|$)/i.test(raw);
  const locale = isFil ? "fil" : isZh ? "zh-CN" : "en";
  const isEn = !isZh;
  return { ...translation, liveT, locale, isEn };
}
