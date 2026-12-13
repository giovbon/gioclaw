package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfigNotify(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	raw := `{
		"version": 3,
		"tools": {
			"notify": {
				"enabled": true,
				"url": "https://ntfy.example.com",
				"topic": "alerts",
				"token": "tok",
				"priority": 4,
				"default_tags": ["robot"]
			}
		}
	}`
	require.NoError(t, os.WriteFile(configPath, []byte(raw), 0o644))

	cfg, err := LoadConfig(configPath)
	require.NoError(t, err)

	assert.True(t, cfg.Tools.Notify.Enabled)
	assert.Equal(t, "https://ntfy.example.com", cfg.Tools.Notify.URL)
	assert.Equal(t, "alerts", cfg.Tools.Notify.Topic)
	assert.Equal(t, "tok", cfg.Tools.Notify.Token.String())
	assert.Equal(t, 4, cfg.Tools.Notify.Priority)
	assert.Equal(t, []string{"robot"}, cfg.Tools.Notify.DefaultTags)
}

func TestLoadConfigNotifyEnvOverride(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	require.NoError(t, os.WriteFile(configPath, []byte(`{"version": 3}`), 0o644))

	t.Setenv("PICOCLAW_TOOLS_NOTIFY_ENABLED", "true")
	t.Setenv("PICOCLAW_TOOLS_NOTIFY_TOPIC", "from-env")

	cfg, err := LoadConfig(configPath)
	require.NoError(t, err)

	assert.True(t, cfg.Tools.Notify.Enabled)
	assert.Equal(t, "from-env", cfg.Tools.Notify.Topic)
}

func TestDefaultChannelsOnlyCompiledChannels(t *testing.T) {
	cfg := DefaultConfig()
	names := make([]string, 0, len(cfg.Channels))
	for name := range cfg.Channels {
		names = append(names, name)
	}
	assert.ElementsMatch(t, []string{"telegram", "mqtt", "pico"}, names)
}
