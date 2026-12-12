package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteToolValidation(t *testing.T) {
	ws := t.TempDir()
	tool := NewSQLiteTool(ws, true, nil)

	// Missing action
	res := tool.Execute(context.Background(), map[string]any{"path": "test.db"})
	assert.True(t, res.IsError)
	assert.Contains(t, res.ForLLM, "action is required")

	// Missing path
	res = tool.Execute(context.Background(), map[string]any{"action": "query", "query": "SELECT 1"})
	assert.True(t, res.IsError)
	assert.Contains(t, res.ForLLM, "path is required")

	// Escaping workspace path restriction
	res = tool.Execute(context.Background(), map[string]any{
		"action": "execute",
		"path":   "../../etc/escaped.db",
		"query":  "CREATE TABLE t (id INT)",
	})
	assert.True(t, res.IsError)
	assert.Contains(t, res.ForLLM, "invalid path")

	// Missing query on execute
	res = tool.Execute(context.Background(), map[string]any{
		"action": "execute",
		"path":   "test.db",
	})
	assert.True(t, res.IsError)
	assert.Contains(t, res.ForLLM, "query is required for 'execute'")

	// Missing query on query
	res = tool.Execute(context.Background(), map[string]any{
		"action": "query",
		"path":   "test.db",
	})
	assert.True(t, res.IsError)
	assert.Contains(t, res.ForLLM, "query is required for 'query'")
}

func TestSQLiteToolMockScript(t *testing.T) {
	ws := t.TempDir()
	mockBin := filepath.Join(ws, "mock_sqlite3.sh")
	script := `#!/bin/sh
if [ "$1" = "-json" ]; then
    echo '[{"id":1,"name":"alice"}]'
elif [ "$2" = ".tables" ]; then
    echo 'users'
elif [ "$2" = ".schema" ]; then
    echo 'CREATE TABLE users (id INT, name TEXT);'
else
    echo ""
fi
`
	require.NoError(t, os.WriteFile(mockBin, []byte(script), 0o755))

	tool := NewSQLiteTool(ws, true, nil)
	tool.SetBinaryPath(mockBin)

	// Test execute
	res := tool.Execute(context.Background(), map[string]any{
		"action": "execute",
		"path":   "app.db",
		"query":  "CREATE TABLE users (id INT, name TEXT);",
	})
	assert.False(t, res.IsError)
	assert.Equal(t, "OK", res.ForLLM)

	// Test query
	res = tool.Execute(context.Background(), map[string]any{
		"action": "query",
		"path":   "app.db",
		"query":  "SELECT * FROM users;",
	})
	assert.False(t, res.IsError)
	assert.Equal(t, `[{"id":1,"name":"alice"}]`, res.ForLLM)

	// Test tables
	res = tool.Execute(context.Background(), map[string]any{
		"action": "tables",
		"path":   "app.db",
	})
	assert.False(t, res.IsError)
	assert.Equal(t, "users", res.ForLLM)

	// Test schema
	res = tool.Execute(context.Background(), map[string]any{
		"action": "schema",
		"path":   "app.db",
	})
	assert.False(t, res.IsError)
	assert.Equal(t, "CREATE TABLE users (id INT, name TEXT);", res.ForLLM)
}
