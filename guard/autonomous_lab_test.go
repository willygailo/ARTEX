package guard

import "testing"

func TestAutonomousAndStrictGuardFlags(t *testing.T) {
	t.Setenv("ARTEX_AUTONOMOUS_LAB_MODE", "")
	t.Setenv("ARTEX_LLM_STRICT_NO_FALLBACK", "")
	if AutonomousLabModeEnabled() || StrictFallbackJudgeDisabled() {
		t.Fatalf("expected flags disabled by default when env unset")
	}

	t.Setenv("ARTEX_LLM_STRICT_NO_FALLBACK", "true")
	if !StrictFallbackJudgeDisabled() {
		t.Fatalf("expected StrictFallbackJudgeDisabled=true when ARTEX_LLM_STRICT_NO_FALLBACK=true")
	}
	if AutonomousLabModeEnabled() {
		t.Fatalf("expected AutonomousLabModeEnabled=false when only strict no-fallback is set")
	}

	t.Setenv("ARTEX_AUTONOMOUS_LAB_MODE", "1")
	if !AutonomousLabModeEnabled() || !StrictFallbackJudgeDisabled() {
		t.Fatalf("expected both AutonomousLabModeEnabled and StrictFallbackJudgeDisabled=true")
	}
}
