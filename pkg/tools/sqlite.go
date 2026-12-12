package tools

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const sqliteToolName = "sqlite"

// SQLiteTool manages and queries SQLite databases (.db files).
type SQLiteTool struct {
	workspace  string
	restrict   bool
	allowPaths []*regexp.Regexp
	binaryPath string
}

// NewSQLiteTool creates a new SQLite management tool.
func NewSQLiteTool(workspace string, restrict bool, allowPaths []*regexp.Regexp) *SQLiteTool {
	return &SQLiteTool{
		workspace:  workspace,
		restrict:   restrict,
		allowPaths: allowPaths,
		binaryPath: "sqlite3",
	}
}

// SetBinaryPath allows overriding the sqlite3 executable path (used in tests).
func (t *SQLiteTool) SetBinaryPath(path string) {
	t.binaryPath = path
}

func (t *SQLiteTool) Name() string { return sqliteToolName }

func (t *SQLiteTool) Description() string {
	return "Create, manage, and query SQLite databases (.db files). " +
		"Actions: 'execute' for DDL/DML (CREATE, INSERT, UPDATE, DELETE), " +
		"'query' for SELECT (returns JSON array), " +
		"'tables' to list tables in the database, and " +
		"'schema' to view table definitions. " +
		"The .db file and parent directories are created automatically if they do not exist."
}

func (t *SQLiteTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"action": map[string]any{
				"type":        "string",
				"description": "Operation to perform: 'execute', 'query', 'tables', or 'schema'.",
				"enum":        []string{"execute", "query", "tables", "schema"},
			},
			"path": map[string]any{
				"type":        "string",
				"description": "Path to the SQLite .db file (e.g. 'app.db' or 'database/mydb.db'). Created automatically if absent.",
			},
			"query": map[string]any{
				"type":        "string",
				"description": "SQL statement to run. Required for 'execute' and 'query'. Supports multi-statement DDL/DML.",
			},
			"table": map[string]any{
				"type":        "string",
				"description": "Optional table name for the 'schema' action.",
			},
		},
		"required": []string{"action", "path"},
	}
}

func (t *SQLiteTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	action := strings.ToLower(stringArg(args, "action"))
	if action == "" {
		return ErrorResult("sqlite: action is required ('execute', 'query', 'tables', 'schema')")
	}

	rawPath := stringArg(args, "path")
	if rawPath == "" {
		return ErrorResult("sqlite: path is required (e.g. 'mydb.db')")
	}

	resolvedPath, err := validatePathWithAllowPaths(rawPath, t.workspace, t.restrict, t.allowPaths)
	if err != nil {
		return ErrorResult("sqlite: invalid path: " + err.Error())
	}

	// Ensure parent directory exists so sqlite3 can create the .db file
	if err := os.MkdirAll(filepath.Dir(resolvedPath), 0o755); err != nil {
		return ErrorResult("sqlite: failed to create parent directory: " + err.Error())
	}

	bin := t.binaryPath
	if bin == "" {
		bin = "sqlite3"
	}

	var cmdArgs []string
	switch action {
	case "execute":
		q := stringArg(args, "query")
		if q == "" {
			return ErrorResult("sqlite: query is required for 'execute'")
		}
		cmdArgs = []string{resolvedPath, q}

	case "query":
		q := stringArg(args, "query")
		if q == "" {
			return ErrorResult("sqlite: query is required for 'query'")
		}
		cmdArgs = []string{"-json", resolvedPath, q}

	case "tables":
		cmdArgs = []string{resolvedPath, ".tables"}

	case "schema":
		table := stringArg(args, "table")
		if table != "" {
			cmdArgs = []string{resolvedPath, fmt.Sprintf(".schema %s", table)}
		} else {
			cmdArgs = []string{resolvedPath, ".schema"}
		}

	default:
		return ErrorResult(fmt.Sprintf("sqlite: unknown action %q (use 'execute', 'query', 'tables', or 'schema')", action))
	}

	out, err := t.runCommand(ctx, bin, cmdArgs...)
	if err != nil {
		return ErrorResult(fmt.Sprintf("sqlite error: %v\nOutput: %s", err, out))
	}

	trimmed := strings.TrimSpace(out)
	if action == "query" && trimmed == "" {
		trimmed = "[]"
	} else if trimmed == "" {
		trimmed = "OK"
	}

	return SilentResult(trimmed)
}

func (t *SQLiteTool) runCommand(ctx context.Context, bin string, cmdArgs ...string) (string, error) {
	execCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(execCtx, bin, cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	outStr := stdout.String()
	errStr := stderr.String()

	if err != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("command timed out after 30s")
		}
		if errStr != "" {
			return errStr, fmt.Errorf("%s", strings.TrimSpace(errStr))
		}
		return outStr, err
	}
	return outStr, nil
}
