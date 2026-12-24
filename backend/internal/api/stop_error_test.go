package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/gio-del/sumisura/backend/internal/api"
	"github.com/gio-del/sumisura/backend/internal/claude"
)

// claudeStub answers each Messages API request with the stop reason and tool
// input chosen by answer, from the request body.
func claudeStub(t *testing.T, answer func(request string) (stopReason, toolName string, input any)) *claude.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reason, name, input := answer(string(body))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant",
			"model": "claude-sonnet-5", "stop_reason": reason,
			"content": []any{map[string]any{"type": "tool_use", "id": "toolu_1", "name": name, "input": input}},
			"usage":   map[string]any{"input_tokens": 10, "output_tokens": 5},
		})
	}))
	t.Cleanup(server.Close)
	return claude.NewWithOptions(option.WithBaseURL(server.URL), option.WithAPIKey("test-key"))
}

func postToStub(t *testing.T, client *claude.Client, dataDir, path, body string) (int, string) {
	t.Helper()
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: client}))
	defer server.Close()
	resp, err := http.Post(server.URL+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading response: %v", err)
	}
	return resp.StatusCode, string(got)
}

func TestCutOffClaudeAnswer_IsReportedAndItsUsageLogged(t *testing.T) {
	cutOff := func(string) (string, string, any) {
		return "max_tokens", "select_and_rewrite", map[string]any{"entries": []any{}}
	}
	for path, step := range map[string]string{
		"/api/generations":                "CV selection and rewrite",
		"/api/generations/preview":        "the Selection preview",
		"/api/master-data/import/preview": "the CV import",
	} {
		t.Run(path, func(t *testing.T) {
			dataDir := t.TempDir()
			status, body := postToStub(t, claudeStub(t, cutOff), dataDir, path, `{"jobDescription":"a role","text":"a CV"}`)

			if status != http.StatusBadGateway || !strings.HasPrefix(body, "Claude's answer was cut off during "+step) {
				t.Errorf("got %d %q, want 502 naming %q", status, body, step)
			}
			log, err := os.ReadFile(filepath.Join(dataDir, "usage-log.json"))
			if err != nil || !strings.Contains(string(log), `"inputTokens": 10`) {
				t.Errorf("usage log = %q (%v), want the cut-off call", log, err)
			}
		})
	}
}

func TestCreateGeneration_CutOffSalaryEstimate_StillSucceeds(t *testing.T) {
	client := claudeStub(t, func(request string) (string, string, any) {
		switch {
		case strings.Contains(request, `"select_and_rewrite"`):
			return "tool_use", "select_and_rewrite", map[string]any{"entries": []any{}}
		case strings.Contains(request, `"draft_cover_letter"`):
			return "tool_use", "draft_cover_letter", map[string]any{"body": "Dear team"}
		default:
			return "max_tokens", "", map[string]any{}
		}
	})

	status, body := postToStub(t, client, t.TempDir(), "/api/generations", `{"jobDescription":"a role"}`)

	if status != http.StatusOK || !strings.Contains(body, `"source":"unresolved"`) {
		t.Errorf("got %d %q, want 200 with an unresolved salary range", status, body)
	}
}
