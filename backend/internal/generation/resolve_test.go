package generation_test

import (
	"bytes"
	"context"
	"errors"
	"io"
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
		_, _ = w.Write([]byte("<html><body><p>R&amp;D team&#39;s&nbsp;role</p><p>" + filler + "</p></body></html>"))
	}))
	defer server.Close()

	got, err := generation.ResolveJobDescription(context.Background(), "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if want := "R&D team's role\n" + filler; got != want {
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

// filler makes a test page long enough to pass as a posting.
var filler = strings.TrimSpace(strings.Repeat("We build reliable services in Go. ", 10))

type fakeSite map[string]string

func (f fakeSite) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := f[r.URL.String()]
	status := http.StatusOK
	if !ok {
		status = http.StatusNotFound
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

// useFakeSite answers the shared client's requests from site.
func useFakeSite(t *testing.T, site fakeSite) {
	previous := outbound.Client.Transport
	outbound.Client.Transport = site
	t.Cleanup(func() { outbound.Client.Transport = previous })
}

func TestResolveJobDescription_BoardAPI(t *testing.T) {
	const id = "0f8b6c1e-1111-2222-3333-444455556666"
	menu := "<nav>Cookie settings</nav><p>" + filler + "</p>"
	for name, tc := range map[string]struct{ link, apiURL, apiBody, want string }{
		"greenhouse": {
			link:    "https://boards.greenhouse.io/Acme/jobs/1234",
			apiURL:  "https://boards-api.greenhouse.io/v1/boards/Acme/jobs/1234",
			apiBody: `{"content":"&lt;p&gt;Greenhouse role&lt;/p&gt;"}`,
			want:    "Greenhouse role",
		},
		"lever": {
			link:    "https://jobs.lever.co/acme/" + id + "/apply",
			apiURL:  "https://api.lever.co/v0/postings/acme?mode=json",
			apiBody: `[{"hostedUrl":"https://jobs.lever.co/acme/` + id + `","descriptionPlain":"Lever role"}]`,
			want:    "Lever role",
		},
		"ashby": {
			link:    "https://jobs.ashbyhq.com/acme/" + id,
			apiURL:  "https://api.ashbyhq.com/posting-api/job-board/acme",
			apiBody: `{"jobs":[{"jobUrl":"https://jobs.ashbyhq.com/acme/` + id + `","descriptionPlain":"Ashby role"}]}`,
			want:    "Ashby role",
		},
	} {
		t.Run(name, func(t *testing.T) {
			useFakeSite(t, fakeSite{tc.link: menu, tc.apiURL: tc.apiBody})
			got, err := generation.ResolveJobDescription(context.Background(), "", tc.link)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
		t.Run(name+" API unavailable", func(t *testing.T) {
			useFakeSite(t, fakeSite{tc.link: menu})
			got, err := generation.ResolveJobDescription(context.Background(), "", tc.link)
			if err != nil || !strings.Contains(got, filler) {
				t.Fatalf("got %q, %v; want the page text", got, err)
			}
		})
	}
}

func TestResolveJobDescription_NotAPosting(t *testing.T) {
	const link = "https://example.com/job"
	menu := strings.Repeat("<li>Products and pricing</li>", 15)
	for name, page := range map[string]string{
		"noscript shell":      `<title>Engineer</title><noscript>You need to enable JavaScript to run this app.</noscript><div id="root"></div>`,
		"notice beside menus": "<ul>" + menu + "</ul><p>Please enable JavaScript to view this job.</p>",
		"very short":          "<h1>Engineer</h1>",
	} {
		t.Run(name, func(t *testing.T) {
			useFakeSite(t, fakeSite{link: page})
			_, err := generation.ResolveJobDescription(context.Background(), "", link)
			if !errors.Is(err, generation.ErrNotAPosting) || !strings.Contains(err.Error(), "paste the job description text") {
				t.Fatalf("err = %v, want ErrNotAPosting", err)
			}
		})
	}
}

func TestResolveJobDescription_PostingMentioningJavaScript(t *testing.T) {
	const link = "https://example.com/job"
	for name, page := range map[string]string{
		"skill":              "<p>Experience with JavaScript is required.</p><p>" + filler + "</p>",
		"noscript on a page": "<noscript>Please enable JavaScript.</noscript><p>" + filler + "</p>",
		"long with a notice": "<p>Please enable JavaScript.</p><p>" + strings.Repeat(filler, 4) + "</p>",
	} {
		t.Run(name, func(t *testing.T) {
			useFakeSite(t, fakeSite{link: page})
			if _, err := generation.ResolveJobDescription(context.Background(), "", link); err != nil {
				t.Fatal(err)
			}
		})
	}
}
