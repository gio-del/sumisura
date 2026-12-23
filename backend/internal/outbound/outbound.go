// Package outbound bounds the requests Sumisura makes to third-party sites
// (job pages, ATS boards, freshness checks, Company Logos): a site that
// never answers, or answers with far too much, must not hang the server or
// exhaust its memory. The Claude API client is separate and not affected.
package outbound

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Timeout bounds one outbound request, redirects and body included.
const Timeout = 30 * time.Second

// Client is the shared HTTP client for requests to third-party sites.
var Client = &http.Client{Timeout: Timeout}

// ErrTooLarge is wrapped by the error a LimitReader returns once a response
// body exceeds its limit.
var ErrTooLarge = errors.New("response is too large")

// LimitReader reads from r up to limit bytes. Unlike io.LimitReader, a
// longer body is an ErrTooLarge error rather than a silent truncation.
func LimitReader(r io.Reader, limit int64) io.Reader {
	return &limitedReader{r: r, left: limit, limit: limit}
}

type limitedReader struct {
	r           io.Reader
	left, limit int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	// Ask for one byte past the limit, to tell "exactly at" from "over".
	if int64(len(p)) > l.left+1 {
		p = p[:l.left+1]
	}
	n, err := l.r.Read(p)
	if int64(n) > l.left {
		n, l.left = int(l.left), 0
		return n, fmt.Errorf("%w (limit %d MB)", ErrTooLarge, l.limit>>20)
	}
	l.left -= int64(n)
	return n, err
}
