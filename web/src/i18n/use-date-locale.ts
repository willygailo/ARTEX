"use client";

import { enUS } from "date-fns/locale/en-US";
import { zhCN } from "date-fns/locale/zh-CN";

import { useLiveTranslation } from "./use-live-translation";

export function useDateLocale() {
  const { locale } = useLiveTranslation();
  const isChinese = locale === "zh-CN";
  return {
    locale,
    dateLocale: isChinese ? zhCN : enUS,
    datePattern: isChinese ? "yyyy年M月d日" : "MMM d, yyyy",
  };
}
