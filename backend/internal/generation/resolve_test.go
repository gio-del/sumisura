package generation_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/generation"
	"github.com/gio-del/sumisura/backend/internal/outbound"
)

func TestResolveJobDescription_URLDecodesEntities(t *testing.T) {
	allowLoopback(t)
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

func TestResolveJobDescription_URLTooLarge(t *testing.T) {
	allowLoopback(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("a"), 10<<20+1))
	}))
	defer server.Close()

	_, err := generation.ResolveJobDescription(context.Background(), "", server.URL)
	if !errors.Is(err, outbound.ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

// allowLoopback lets the shared client reach a fake site served by httptest.
func allowLoopback(t *testing.T) {
	previous := outbound.Client.Transport
	outbound.Client.Transport = http.DefaultTransport
	t.Cleanup(func() { outbound.Client.Transport = previous })
}

func TestResolveJobDescription_BlockedURL(t *testing.T) {
	_, err := generation.ResolveJobDescription(context.Background(), "", "http://127.0.0.1:1/job")
	if !errors.Is(err, outbound.ErrBlockedAddress) || !strings.Contains(err.Error(), "paste the job description text") {
		t.Fatalf("err = %v", err)
	}
}
