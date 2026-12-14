package agent

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestFormatDateLabelIncludesEnglishAndPortugueseWeekday(t *testing.T) {
	// 2026-12-14 is a Monday; the previous day (13) is a Sunday.
	monday := time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)
	if got, want := formatDateLabel(monday), "2026-12-14 (Monday / segunda-feira)"; got != want {
		t.Errorf("formatDateLabel() = %q, want %q", got, want)
	}

	sunday := monday.AddDate(0, 0, -1)
	if got, want := formatDateLabel(sunday), "2026-12-13 (Sunday / domingo)"; got != want {
		t.Errorf("formatDateLabel() = %q, want %q", got, want)
	}
}

func TestCurrentLocationLabelUsesTZEnv(t *testing.T) {
	t.Setenv("TZ", "America/Sao_Paulo")
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}

	got := currentLocationLabel(time.Date(2026, 12, 13, 22, 29, 0, 0, loc))
	if want := "America/Sao_Paulo (UTC-03:00)"; got != want {
		t.Errorf("currentLocationLabel() = %q, want %q", got, want)
	}
}

func TestBuildDynamicContextHasPrecomputedDates(t *testing.T) {
	tmpDir := setupWorkspace(t, map[string]string{
		"AGENT.md": "# Agent\nTest agent.",
	})
	defer os.RemoveAll(tmpDir)

	t.Setenv("TZ", "America/Sao_Paulo")
	cb := NewContextBuilder(tmpDir)
	got := cb.buildDynamicContext("telegram", "chat1", "", "")

	for _, want := range []string{
		"## Current Time",
		"Timezone: America/Sao_Paulo (UTC-03:00)",
		"Pre-computed dates",
		"yesterday = ",
		"today     = ",
		"tomorrow  = ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("dynamic context missing %q:\n%s", want, got)
		}
	}
}
