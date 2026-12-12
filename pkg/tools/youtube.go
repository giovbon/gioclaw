package tools

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sipeed/picoclaw/pkg/config"
)

const youtubeTranscriptToolName = "youtube_transcript"

const defaultYouTubeMaxChars = 60000

const (
	youtubePlayerAPIKey  = "AIzaSyA8eiZmM1FaDVjRy-df2KTyQ_vz_yYM39w"
	youtubeAndroidUA     = "com.google.android.youtube/20.10.38 (Linux; U; Android 11) gzip"
	youtubePlayerVersion = "20.10.38"
)

var youtubeIDPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:youtube\.com/watch\?(?:[^#]*&)?v=)([A-Za-z0-9_-]{11})`),
	regexp.MustCompile(`youtu\.be/([A-Za-z0-9_-]{11})`),
	regexp.MustCompile(`youtube\.com/shorts/([A-Za-z0-9_-]{11})`),
	regexp.MustCompile(`youtube\.com/live/([A-Za-z0-9_-]{11})`),
	regexp.MustCompile(`youtube\.com/embed/([A-Za-z0-9_-]{11})`),
}

// YouTubeTranscriptTool extracts video metadata and captions from YouTube
// using the InnerTube Android client, which does not require a PoToken for
// captions and does not need a JavaScript runtime.
type YouTubeTranscriptTool struct {
	client *http.Client
}

// NewYouTubeTranscriptTool builds the YouTube transcript tool.
func NewYouTubeTranscriptTool(_ config.ToolConfig) *YouTubeTranscriptTool {
	return &YouTubeTranscriptTool{client: &http.Client{Timeout: 45 * time.Second}}
}

func (t *YouTubeTranscriptTool) Name() string { return youtubeTranscriptToolName }

func (t *YouTubeTranscriptTool) Description() string {
	return "Extract the transcript/captions and metadata from a YouTube video. " +
		"Returns compact plain text with optional timestamps. Use it before summarizing a YouTube link."
}

func (t *YouTubeTranscriptTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"url": map[string]any{
				"type":        "string",
				"description": "YouTube URL (watch, youtu.be, shorts, live or embed).",
			},
			"lang": map[string]any{
				"type":        "string",
				"description": "Preferred caption language code, e.g. pt-BR or en. Defaults to pt, then en, then the first track.",
			},
			"timestamps": map[string]any{
				"type":        "boolean",
				"description": "Include [mm:ss] timestamps for each line (default false).",
			},
			"max_chars": map[string]any{
				"type":        "integer",
				"description": "Maximum transcript characters to return (default 60000).",
				"minimum":     1000,
			},
		},
		"required": []string{"url"},
	}
}

type ytCaptionTrack struct {
	BaseURL      string `json:"baseUrl"`
	LanguageCode string `json:"languageCode"`
	Kind         string `json:"kind"`
	Name         struct {
		SimpleText string `json:"simpleText"`
	} `json:"name"`
}

type ytPlayerResponse struct {
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
	VideoDetails struct {
		Title         string `json:"title"`
		Author        string `json:"author"`
		LengthSeconds string `json:"lengthSeconds"`
	} `json:"videoDetails"`
	Captions struct {
		Renderer struct {
			Tracks []ytCaptionTrack `json:"captionTracks"`
		} `json:"playerCaptionsTracklistRenderer"`
	} `json:"captions"`
}

type ytTimedText struct {
	Paragraphs []ytParagraph `xml:"body>p"`
}

type ytSegment struct {
	Text string `xml:",chardata"`
}

type ytParagraph struct {
	Start    int64       `xml:"t,attr"`
	Duration int64       `xml:"d,attr"`
	Text     string      `xml:",chardata"`
	Segments []ytSegment `xml:"s"`
}

func (t *YouTubeTranscriptTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	rawURL, err := requireString(args, "url")
	if err != nil {
		return ErrorResult("youtube_transcript: " + err.Error())
	}
	videoID := extractYouTubeID(rawURL)
	if videoID == "" {
		return ErrorResult("youtube_transcript: could not extract a YouTube video ID from the URL")
	}

	player, err := t.fetchPlayer(ctx, videoID)
	if err != nil {
		return ErrorResult(fmt.Sprintf("youtube_transcript: failed to load video: %v", err))
	}
	if player.PlayabilityStatus.Status != "" && player.PlayabilityStatus.Status != "OK" {
		reason := strings.TrimSpace(player.PlayabilityStatus.Reason)
		if reason == "" {
			reason = player.PlayabilityStatus.Status
		}
		return ErrorResult("youtube_transcript: video is not playable: " + reason)
	}

	tracks := player.Captions.Renderer.Tracks
	if len(tracks) == 0 {
		return ErrorResult("youtube_transcript: this video has no captions available")
	}

	track := chooseCaptionTrack(tracks, strings.TrimSpace(stringArg(args, "lang")))
	if track == nil {
		return ErrorResult("youtube_transcript: no caption track matched the requested language")
	}

	transcript, err := t.fetchTranscript(ctx, track.BaseURL)
	if err != nil {
		return ErrorResult(fmt.Sprintf("youtube_transcript: failed to fetch transcript: %v", err))
	}
	if len(transcript) == 0 {
		return ErrorResult("youtube_transcript: transcript is empty")
	}

	withTimestamps, _ := boolArg(args, "timestamps")
	maxChars := defaultYouTubeMaxChars
	if v, ok := intArg(args, "max_chars"); ok && v >= 1000 {
		maxChars = v
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Title: %s\n", strings.TrimSpace(player.VideoDetails.Title))
	if strings.TrimSpace(player.VideoDetails.Author) != "" {
		fmt.Fprintf(&b, "Channel: %s\n", strings.TrimSpace(player.VideoDetails.Author))
	}
	if secs, err := strconv.Atoi(player.VideoDetails.LengthSeconds); err == nil && secs > 0 {
		fmt.Fprintf(&b, "Duration: %s\n", (time.Duration(secs) * time.Second).String())
	}
	fmt.Fprintf(&b, "URL: https://www.youtube.com/watch?v=%s\n", videoID)
	fmt.Fprintf(&b, "Caption language: %s\n", track.LanguageCode)
	b.WriteString("---\n")

	truncated := false
	for _, p := range transcript {
		text := strings.Join(strings.Fields(captionParagraphText(p.Text, p.Segments)), " ")
		if text == "" {
			continue
		}
		line := text
		if withTimestamps {
			line = fmt.Sprintf("[%s] %s", formatTimestamp(p.Start), text)
		}
		if b.Len()+len(line)+1 > maxChars {
			truncated = true
			break
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	if truncated {
		fmt.Fprintf(&b, "\n...[truncated at %d characters]\n", maxChars)
	}

	return SilentResult(b.String())
}

func (t *YouTubeTranscriptTool) fetchPlayer(ctx context.Context, videoID string) (*ytPlayerResponse, error) {
	body := map[string]any{
		"context": map[string]any{
			"client": map[string]any{
				"clientName":       "ANDROID",
				"clientVersion":    youtubePlayerVersion,
				"hl":               "en",
				"gl":               "US",
				"userAgent":        youtubeAndroidUA,
				"timeZone":         "UTC",
				"utcOffsetMinutes": 0,
			},
		},
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	endpoint := "https://www.youtube.com/youtubei/v1/player?key=" + youtubePlayerAPIKey + "&prettyPrint=false"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(payload)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", youtubeAndroidUA)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("player API returned HTTP %d", resp.StatusCode)
	}

	var out ytPlayerResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("invalid player response: %w", err)
	}
	return &out, nil
}

func (t *YouTubeTranscriptTool) fetchTranscript(ctx context.Context, baseURL string) ([]ytParagraph, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("fmt", "srv3")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", youtubeAndroidUA)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("timedtext returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return nil, err
	}

	var doc ytTimedText
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid timedtext response: %w", err)
	}

	return doc.Paragraphs, nil
}

func extractYouTubeID(raw string) string {
	for _, re := range youtubeIDPatterns {
		if m := re.FindStringSubmatch(raw); len(m) == 2 {
			return m[1]
		}
	}
	return ""
}

func chooseCaptionTrack(tracks []ytCaptionTrack, preferred string) *ytCaptionTrack {
	if preferred != "" {
		if tr := findTrack(tracks, preferred, false); tr != nil {
			return tr
		}
		if tr := findTrack(tracks, preferred, true); tr != nil {
			return tr
		}
	}
	for _, want := range []string{"pt", "en"} {
		if tr := findTrack(tracks, want, false); tr != nil {
			return tr
		}
		if tr := findTrack(tracks, want, true); tr != nil {
			return tr
		}
	}
	// Any manual track first, then any track.
	for i := range tracks {
		if tracks[i].Kind != "asr" {
			return &tracks[i]
		}
	}
	return &tracks[0]
}

func findTrack(tracks []ytCaptionTrack, lang string, asr bool) *ytCaptionTrack {
	lang = strings.ToLower(lang)
	var matches []int
	for i := range tracks {
		isASR := strings.EqualFold(tracks[i].Kind, "asr")
		if isASR != asr {
			continue
		}
		if strings.HasPrefix(strings.ToLower(tracks[i].LanguageCode), lang) {
			matches = append(matches, i)
		}
	}
	if len(matches) == 0 {
		return nil
	}
	sort.Slice(matches, func(i, j int) bool {
		return tracks[matches[i]].LanguageCode < tracks[matches[j]].LanguageCode
	})
	return &tracks[matches[0]]
}

func captionParagraphText(text string, segments []ytSegment) string {
	if strings.TrimSpace(text) != "" {
		return text
	}
	var b strings.Builder
	for _, s := range segments {
		b.WriteString(s.Text)
	}
	return b.String()
}

func formatTimestamp(ms int64) string {
	secs := ms / 1000
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}
