package tools

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sipeed/picoclaw/pkg/config"
)

func TestNotifyToolSendsMessage(t *testing.T) {
	var gotAuth, gotTitle, gotPriority, gotTags, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotTitle = r.Header.Get("Title")
		gotPriority = r.Header.Get("Priority")
		gotTags = r.Header.Get("Tags")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		assert.Equal(t, "/alerts", r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := config.NotifyToolsConfig{
		URL:      srv.URL,
		Topic:    "alerts",
		Token:    *config.NewSecureString("secret"),
		Priority: 3,
	}
	tool := NewNotifyTool(cfg)

	res := tool.Execute(context.Background(), map[string]any{
		"message":  "tank empty",
		"title":    "Sensor",
		"priority": 5,
		"tags":     []any{"warning"},
	})

	require.False(t, res.IsError, res.ForLLM)
	assert.Equal(t, "tank empty", gotBody)
	assert.Equal(t, "Bearer secret", gotAuth)
	assert.Equal(t, "Sensor", gotTitle)
	assert.Equal(t, "5", gotPriority)
	assert.Equal(t, "warning", gotTags)
}

func TestNotifyToolRequiresTopic(t *testing.T) {
	tool := NewNotifyTool(config.NotifyToolsConfig{})
	res := tool.Execute(context.Background(), map[string]any{"message": "hi"})
	assert.True(t, res.IsError)
}
