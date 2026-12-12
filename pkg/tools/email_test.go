package tools

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractTextBodyPlain(t *testing.T) {
	raw := strings.Join([]string{
		"From: alice@example.com",
		"To: bob@example.com",
		"Subject: =?utf-8?q?Ol=C3=A1?=",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: quoted-printable",
		"",
		"Ol=C3=A1, mundo!",
		"",
	}, "\r\n")

	assert.Equal(t, "Olá, mundo!\r\n", extractTextBody([]byte(raw)))
}

func TestExtractTextBodyMultipart(t *testing.T) {
	raw := strings.Join([]string{
		"From: alice@example.com",
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=abc123",
		"",
		"--abc123",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"plain version",
		"--abc123",
		"Content-Type: text/html; charset=utf-8",
		"",
		"<p>html version</p>",
		"--abc123--",
		"",
	}, "\r\n")

	assert.Contains(t, extractTextBody([]byte(raw)), "plain version")
}

func TestExtractTextBodyHTMLFallback(t *testing.T) {
	raw := strings.Join([]string{
		"From: alice@example.com",
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=utf-8",
		"",
		"<html><body><h1>Hello</h1><p>World</p></body></html>",
		"",
	}, "\r\n")

	body := extractTextBody([]byte(raw))
	assert.Contains(t, body, "Hello")
	assert.Contains(t, body, "World")
	assert.NotContains(t, body, "<")
}

func TestConvertCharsetLatin1(t *testing.T) {
	// "Olá" in ISO-8859-1.
	out := string(convertCharset([]byte{'O', 'l', 0xE1}, "iso-8859-1"))
	assert.Equal(t, "Olá", out)
}

func TestBuildEmailMessageHasHeaders(t *testing.T) {
	msg, err := buildEmailMessage(
		"bot@example.com",
		[]string{"user@example.com"},
		nil, nil, "",
		"Assunto", "corpo",
	)
	assert.NoError(t, err)
	text := string(msg)
	assert.Contains(t, text, "From: bot@example.com")
	assert.Contains(t, text, "To: user@example.com")
	assert.Contains(t, text, "Content-Transfer-Encoding: quoted-printable")
	assert.Contains(t, text, "corpo")
}
