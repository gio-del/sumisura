package generation

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gio-del/sumisura/backend/internal/htmltext"
)

// ErrNotAPosting marks a downloaded page that clearly holds no job posting.
var ErrNotAPosting = errors.New("job description URL: the page has no readable job posting (very little text, or it needs JavaScript); paste the job description text instead")

const (
	// minPostingRunes is below any real posting: a title, a menu, a notice.
	minPostingRunes = 200
	// A JavaScript notice only condemns a page with little else on it: a
	// full server-rendered posting can carry one too.
	maxShellRunes = 1000
)

var (
	// Text that says nothing about whether the posting itself is there.
	hiddenTextRe = regexp.MustCompile(`(?is)<title[^>]*>.*?</title>|<noscript[^>]*>.*?</noscript>`)
	jsNoticeRe   = regexp.MustCompile(`(?i)(enable|turn on|activate) javascript|javascript (is )?(disabled|not enabled)|(requires?|need) javascript`)
)

// looksLikePosting judges a downloaded page. Only the verdict ignores the
// title and noscript text; what gets stored is unchanged.
func looksLikePosting(page string) bool {
	visible := htmltext.FromHTML(hiddenTextRe.ReplaceAllString(page, "\n"))
	length := utf8.RuneCountInString(visible)
	if length < minPostingRunes {
		return false
	}
	return length >= maxShellRunes || !jsNoticeRe.MatchString(strings.Join(strings.Fields(visible), " "))
}
