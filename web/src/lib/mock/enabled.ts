// Strict No-Fallback Mode: Mock demo responses are disabled in all Docker dev and
// production builds unless explicitly unlocked for offline static UI tests.
export const MOCK =
  process.env.NEXT_PUBLIC_MOCK === "1" && process.env.NEXT_PUBLIC_ALLOW_MOCK_FALLBACK === "1";
