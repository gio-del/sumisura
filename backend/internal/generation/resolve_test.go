package generation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/generation"
)

func TestResolveJobDescription_URLDecodesEntities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body><p>R&amp;D team&#39;s&nbsp;role</p></body></html>"))
	}))
	defer server.Close()

	got, err := generation.ResolveJobDescription(context.Background(), "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if want := "R&D team's role"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestResolveJobDescription_PastedTextUnchanged(t *testing.T) {
	const pasted = "  R&amp;D <b>role</b>&nbsp;\n\n\nkept  "
	got, err := generation.ResolveJobDescription(context.Background(), pasted, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != pasted {
		t.Errorf("got %q, want %q", got, pasted)
	}
}
