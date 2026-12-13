package onboard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyEmbeddedToTargetUsesStructuredAgentFiles(t *testing.T) {
	targetDir := t.TempDir()

	if err := copyEmbeddedToTarget(targetDir); err != nil {
		t.Fatalf("copyEmbeddedToTarget() error = %v", err)
	}

	agentPath := filepath.Join(targetDir, "AGENT.md")
	if _, err := os.Stat(agentPath); err != nil {
		t.Fatalf("expected %s to exist: %v", agentPath, err)
	}

	// Soul and user context are consolidated into AGENT.md; the standalone
	// files must not be recreated by onboarding.
	for _, mergedName := range []string{"SOUL.md", "USER.md"} {
		mergedPath := filepath.Join(targetDir, mergedName)
		if _, err := os.Stat(mergedPath); !os.IsNotExist(err) {
			t.Fatalf("expected consolidated file %s to be absent, got err=%v", mergedPath, err)
		}
	}

	for _, legacyName := range []string{"AGENTS.md", "IDENTITY.md"} {
		legacyPath := filepath.Join(targetDir, legacyName)
		if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
			t.Fatalf("expected legacy file %s to be absent, got err=%v", legacyPath, err)
		}
	}
}
