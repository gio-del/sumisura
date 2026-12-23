package htmltext_test

import (
	"testing"

	"github.com/gio-del/sumisura/backend/internal/htmltext"
)

func TestFromHTML(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"entities", "<p>R&amp;D, we&#39;re&nbsp;&nbsp;hiring</p>", "R&D, we're hiring"},
		{"blocks", "<p>About</p><ul><li>Go</li><li>SQL</li></ul>", "About\nGo\nSQL"},
		{"inline tags", `<p>We use <strong>Go</strong>, <a href="/x">daily</a>.</p>`, "We use Go, daily ."},
		{"encoded angle brackets stay text", "<p>List&lt;T&gt;</p>", "List<T>"},
		{"script and style", "<style>a{}</style><p>Hi</p><script>x()</script>", "Hi"},
	} {
		if got := htmltext.FromHTML(tc.in); got != tc.want {
			t.Errorf("%s: FromHTML(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}
