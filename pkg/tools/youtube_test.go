package tools

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sipeed/picoclaw/pkg/config"
)

func TestYouTubeTranscriptToolRequiresURL(t *testing.T) {
	tool := NewYouTubeTranscriptTool(config.ToolConfig{})
	res := tool.Execute(context.Background(), map[string]any{})
	assert.True(t, res.IsError)
	assert.Contains(t, res.ForLLM, "url is required")
}

func TestYouTubeTranscriptToolRealVideo(t *testing.T) {
	url := os.Getenv("YOUTUBE_TEST_URL")
	if url == "" {
		t.Skip("set YOUTUBE_TEST_URL to run the live YouTube transcript test")
	}
	tool := NewYouTubeTranscriptTool(config.ToolConfig{})
	res := tool.Execute(context.Background(), map[string]any{
		"url":        url,
		"max_chars":  20000,
		"timestamps": true,
	})
	require.False(t, res.IsError, res.ForLLM)
	assert.Contains(t, res.ForLLM, "Title:")
	assert.Contains(t, res.ForLLM, "Caption language:")
	assert.Greater(t, len(res.ForLLM), 200)
}

func TestChooseCaptionLanguage(t *testing.T) {
	tracks := []ytCaptionTrack{
		{LanguageCode: "de-DE"},
		{LanguageCode: "en"},
		{LanguageCode: "pt-BR"},
		{LanguageCode: "pt-PT"},
	}
	assert.Equal(t, "en", chooseCaptionTrack(tracks, "en").LanguageCode)
	assert.Equal(t, "pt-BR", chooseCaptionTrack(tracks, "pt").LanguageCode)
	assert.Equal(t, "pt-BR", chooseCaptionTrack(tracks, "").LanguageCode)
}
