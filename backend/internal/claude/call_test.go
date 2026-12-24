package claude

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/gio-del/sumisura/backend/internal/generation"
)

// stoppingServer answers its first `complete` requests normally and every
// later one with stopReason and a partial tool_use block that would decode.
func stoppingServer(t *testing.T, complete int32, stopReason, toolName string) *httptest.Server {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reason := stopReason
		if requests.Add(1) <= complete {
			reason = "end_turn"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant",
			"model": "claude-sonnet-5", "stop_reason": reason,
			"content": []any{
				map[string]any{"type": "text", "text": "notes"},
				map[string]any{"type": "tool_use", "id": "toolu_1", "name": toolName, "input": map[string]any{
					"entries": []any{map[string]any{"entryId": "a"}}, "body": "Dear", "found": true,
					"min": 1, "max": 2, "kind": "portal", "company": "Acme",
				}},
			},
			"usage": map[string]any{"input_tokens": 10, "output_tokens": 5},
		})
	}))
	t.Cleanup(server.Close)
	return server
}

func TestEveryCallSite_CutOffOrRefused_ErrorsAndRecordsUsage(t *testing.T) {
	ctx := context.Background()
	req := generation.SelectionRequest{JobDescription: "a role"}
	sites := []struct {
		name     string
		step     string
		complete int32 // calls that succeed before the one under test
		tool     string
		call     func(*Client) (any, error)
	}{
		{"SelectAndRewrite", "CV selection and rewrite", 0, selectAndRewriteToolName,
			func(c *Client) (any, error) { return c.SelectAndRewrite(ctx, req) }},
		{"SelectOnly", "the Selection preview", 0, selectOnlyToolName,
			func(c *Client) (any, error) { return c.SelectOnly(ctx, req) }},
		{"DraftCoverLetter", "Cover Letter drafting", 0, draftCoverLetterToolName,
			func(c *Client) (any, error) { return c.DraftCoverLetter(ctx, generation.CoverLetterRequest{}) }},
		{"EstimateRAL research", "salary range research", 0, extractRALToolName,
			func(c *Client) (any, error) { return c.EstimateRAL(ctx, "a role") }},
		{"EstimateRAL extraction", "salary range extraction", 1, extractRALToolName,
			func(c *Client) (any, error) { return c.EstimateRAL(ctx, "a role") }},
		{"InferApplicationMethod", "application method detection", 0, inferApplicationMethodToolName,
			func(c *Client) (any, error) { return c.InferApplicationMethod(ctx, "a role") }},
		{"SuggestCaptureHints", "company and job title detection", 0, suggestCaptureHintsToolName,
			func(c *Client) (any, error) { return c.SuggestCaptureHints(ctx, "a role") }},
		{"SuggestContact research", "contact research", 0, extractContactToolName,
			func(c *Client) (any, error) { return c.SuggestContact(ctx, "Acme", "a role") }},
		{"SuggestContact extraction", "contact extraction", 1, extractContactToolName,
			func(c *Client) (any, error) { return c.SuggestContact(ctx, "Acme", "a role") }},
		{"ProposeEntries", "the CV import", 0, importMasterDataToolName,
			func(c *Client) (any, error) { return c.ProposeEntries(ctx, "a CV") }},
	}
	reasons := []struct {
		reason  string
		refused bool
		message string
	}{
		{"max_tokens", false, "cut off"},
		{"refusal", true, "refused"},
	}

	clearModelEnv(t)
	for _, site := range sites {
		for _, r := range reasons {
			t.Run(site.name+"/"+r.reason, func(t *testing.T) {
				server := stoppingServer(t, site.complete, r.reason, site.tool)
				c := NewWithOptions(option.WithBaseURL(server.URL), option.WithAPIKey("test-key"))

				result, err := site.call(c)

				var stopped *generation.StopError
				if !errors.As(err, &stopped) {
					t.Fatalf("error = %v, want a *generation.StopError", err)
				}
				if stopped.Refused != r.refused || stopped.Step != site.step {
					t.Errorf("StopError = %+v, want step %q, refused %v", stopped, site.step, r.refused)
				}
				for _, want := range []string{r.message, site.step, stopped.Input} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q does not mention %q", err, want)
					}
				}
				if !reflect.ValueOf(result).IsZero() {
					t.Errorf("result = %+v, want the zero value", result)
				}
				if got, want := len(c.DrainUsage()), int(site.complete)+1; got != want {
					t.Errorf("recorded %d calls, want %d", got, want)
				}
			})
		}
	}
}

// A call that bypasses send would skip the stop reason check.
func TestOnlySendCallsTheMessagesAPI(t *testing.T) {
	var found []string
	fset := token.NewFileSet()
	err := filepath.WalkDir("../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			method, ok := n.(*ast.SelectorExpr)
			if !ok || !strings.HasPrefix(method.Sel.Name, "New") {
				return true
			}
			if service, ok := method.X.(*ast.SelectorExpr); ok && service.Sel.Name == "Messages" {
				found = append(found, filepath.ToSlash(path))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"../../internal/claude/call.go"}; !reflect.DeepEqual(found, want) {
		t.Errorf("Messages API calls in %v, want only the one in send (%v): use Client.send", found, want)
	}
}
