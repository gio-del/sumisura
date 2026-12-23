// Package htmltext turns job-posting HTML into the plain text stored and sent
// to Claude as a Job Description.
package htmltext

import (
	"html"
	"regexp"
	"strings"
)

var (
	scriptOrStyleRe = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	// Tags that sit inside a sentence: they must not break its line.
	emphasisTagRe = regexp.MustCompile(`(?i)</?(b|strong|i|em|u)(\s[^<>]*)?>`)
	inlineTagRe   = regexp.MustCompile(`(?i)</?(a|span)(\s[^<>]*)?>`)
	tagRe         = regexp.MustCompile(`(?s)<[^>]+>`)
	whitespaceRe  = regexp.MustCompile("[ \t\u00a0]+")
)

// FromHTML strips an HTML document or fragment down to its visible text, with
// entities decoded and one line per block (paragraph, list item, ...). Good
// enough for a job posting, not a general HTML renderer.
func FromHTML(s string) string {
	text := scriptOrStyleRe.ReplaceAllString(s, "\n")
	text = emphasisTagRe.ReplaceAllString(text, "")
	text = inlineTagRe.ReplaceAllString(text, " ")
	text = tagRe.ReplaceAllString(text, "\n")
	// Only after the tags are gone, so an encoded "&lt;T&gt;" stays as text.
	text = html.UnescapeString(text)
	text = whitespaceRe.ReplaceAllString(text, " ")
	var kept []string
	for _, l := range strings.Split(text, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			kept = append(kept, t)
		}
	}
	return strings.Join(kept, "\n")
}
