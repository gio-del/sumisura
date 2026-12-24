package masterdata

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListSnippetsWithProblems_BrokenFile_IsSkippedReportedAndKept(t *testing.T) {
	dataDir := t.TempDir()
	dir := filepath.Join(dataDir, snippetDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const broken = "---\nkind: \"opening\n---\nHello.\n"
	for name, content := range map[string]string{
		"broken.md":  broken,
		"closing.md": "---\nkind: closing\n---\nThanks.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	snippets, problems, err := ListSnippetsWithProblems(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(snippets) != 1 || snippets[0].ID != "closing" {
		t.Fatalf("snippets = %+v, want only closing", snippets)
	}
	if len(problems) != 1 || problems[0].File != "cover-letter-snippets/broken.md" || problems[0].Reason == "" {
		t.Fatalf("problems = %+v, want broken.md with a reason", problems)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "broken.md")); err != nil || string(got) != broken {
		t.Fatalf("broken file changed: %q, %v", got, err)
	}
}
