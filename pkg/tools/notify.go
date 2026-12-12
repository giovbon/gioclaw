package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sipeed/picoclaw/pkg/config"
)

const notifyToolName = "notify"

// NotifyTool publishes push notifications to an ntfy server.
// ntfy works with ntfy.sh or any self-hosted instance.
type NotifyTool struct {
	baseURL  string
	topic    string
	token    string
	priority int
	tags     []string
	client   *http.Client
}

// NewNotifyTool builds the ntfy notification tool from config.
func NewNotifyTool(cfg config.NotifyToolsConfig) *NotifyTool {
	base := strings.TrimRight(strings.TrimSpace(cfg.URL), "/")
	if base == "" {
		base = "https://ntfy.sh"
	}
	return &NotifyTool{
		baseURL:  base,
		topic:    strings.Trim(strings.TrimSpace(cfg.Topic), "/"),
		token:    cfg.Token.String(),
		priority: cfg.Priority,
		tags:     cfg.DefaultTags,
		client:   &http.Client{Timeout: 15 * time.Second},
	}
}

func (t *NotifyTool) Name() string { return notifyToolName }

func (t *NotifyTool) Description() string {
	return "Send a push notification through an ntfy topic. Use for alerts, reminders and sensor events."
}

func (t *NotifyTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"message": map[string]any{
				"type":        "string",
				"description": "Notification body (required).",
			},
			"title": map[string]any{
				"type":        "string",
				"description": "Optional notification title.",
			},
			"priority": map[string]any{
				"type":        "integer",
				"description": "Optional priority from 1 (min) to 5 (max).",
				"minimum":     1,
				"maximum":     5,
			},
			"tags": map[string]any{
				"type":        "array",
				"description": "Optional ntfy tags, e.g. [\"warning\", \"robot\"].",
				"items":       map[string]any{"type": "string"},
			},
			"topic": map[string]any{
				"type":        "string",
				"description": "Optional topic override; defaults to the configured topic.",
			},
		},
		"required": []string{"message"},
	}
}

func (t *NotifyTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	if t.topic == "" {
		return ErrorResult("notify: no topic configured (tools.notify.topic)")
	}

	message := strings.TrimSpace(stringArg(args, "message"))
	if message == "" {
		return ErrorResult("notify: message is required")
	}

	topic := strings.Trim(strings.TrimSpace(stringArg(args, "topic")), "/")
	if topic == "" {
		topic = t.topic
	}

	priority := t.priority
	if v, ok := intArg(args, "priority"); ok && v >= 1 && v <= 5 {
		priority = v
	}
	tags := t.tags
	if v, ok := args["tags"].([]any); ok {
		tags = make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				tags = append(tags, strings.TrimSpace(s))
			}
		}
	}

	endpoint := t.baseURL + "/" + url.PathEscape(topic)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(message))
	if err != nil {
		return ErrorResult(fmt.Sprintf("notify: build request: %v", err))
	}
	if title := strings.TrimSpace(stringArg(args, "title")); title != "" {
		req.Header.Set("Title", title)
	}
	if priority > 0 {
		req.Header.Set("Priority", fmt.Sprintf("%d", priority))
	}
	if len(tags) > 0 {
		req.Header.Set("Tags", strings.Join(tags, ","))
	}
	if t.token != "" {
		req.Header.Set("Authorization", "Bearer "+t.token)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return ErrorResult(fmt.Sprintf("notify: request failed: %v", err))
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ErrorResult(fmt.Sprintf(
			"notify: ntfy returned HTTP %d: %s",
			resp.StatusCode,
			strings.TrimSpace(string(body)),
		))
	}

	return SilentResult(fmt.Sprintf("Notification sent to ntfy topic %q.", topic))
}
