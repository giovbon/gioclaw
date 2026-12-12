package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfigNotifyAndEmail(t *testing.T) {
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
			},
			"email": {
				"enabled": true,
				"imap": {
					"host": "imap.example.com",
					"port": 993,
					"username": "bot@example.com",
					"password": "secret",
					"tls": true
				},
				"smtp": {
					"host": "smtp.example.com",
					"port": 587,
					"username": "bot@example.com",
					"password": "secret",
					"starttls": true,
					"from": "bot@example.com"
				},
				"mailbox": "INBOX",
				"max_body_bytes": 1024,
				"read_only": true,
				"allowed_recipients": ["user@example.com"]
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

	assert.True(t, cfg.Tools.Email.Enabled)
	assert.Equal(t, "imap.example.com", cfg.Tools.Email.IMAP.Host)
	assert.Equal(t, 993, cfg.Tools.Email.IMAP.Port)
	assert.Equal(t, "secret", cfg.Tools.Email.IMAP.Password.String())
	assert.True(t, cfg.Tools.Email.SMTP.StartTLS)
	assert.Equal(t, "bot@example.com", cfg.Tools.Email.SMTP.From)
	assert.Equal(t, 1024, cfg.Tools.Email.MaxBodyBytes)
	assert.True(t, cfg.Tools.Email.ReadOnly)
	assert.Equal(t, []string{"user@example.com"}, cfg.Tools.Email.AllowedRecipients)
}

func TestLoadConfigNotifyEnvOverride(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	require.NoError(t, os.WriteFile(configPath, []byte(`{"version": 3}`), 0o644))

	t.Setenv("PICOCLAW_TOOLS_NOTIFY_ENABLED", "true")
	t.Setenv("PICOCLAW_TOOLS_NOTIFY_TOPIC", "from-env")
	t.Setenv("PICOCLAW_TOOLS_EMAIL_IMAP_HOST", "imap.env")

	cfg, err := LoadConfig(configPath)
	require.NoError(t, err)

	assert.True(t, cfg.Tools.Notify.Enabled)
	assert.Equal(t, "from-env", cfg.Tools.Notify.Topic)
	assert.Equal(t, "imap.env", cfg.Tools.Email.IMAP.Host)
}

func TestDefaultChannelsOnlyCompiledChannels(t *testing.T) {
	cfg := DefaultConfig()
	names := make([]string, 0, len(cfg.Channels))
	for name := range cfg.Channels {
		names = append(names, name)
	}
	assert.ElementsMatch(t, []string{"telegram", "mqtt", "pico"}, names)
}
