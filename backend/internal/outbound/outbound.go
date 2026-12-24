// Package outbound bounds the requests Sumisura makes to third-party sites
// (job pages, ATS boards, freshness checks, Company Logos): a site that
// never answers, or answers with far too much, must not hang the server or
// exhaust its memory, and a link must not reach the server's own network
// (issue #370). The Claude API client is separate and not affected.
package outbound

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// Timeout bounds one outbound request, redirects and body included.
const Timeout = 30 * time.Second

// Client is the shared HTTP client for requests to third-party sites. It
// refuses to connect to the addresses Blocked reports. Tests that serve a
// fake site on loopback swap its Transport.
var Client = &http.Client{Timeout: Timeout, Transport: newTransport()}

// ErrBlockedAddress is wrapped by the error of a request that would have
// connected to a blocked address.
var ErrBlockedAddress = errors.New("private or local network address, not fetched")

// newTransport is http.DefaultTransport with the address check. It ignores
// HTTP_PROXY and friends: a proxy resolves the target name itself, out of
// reach of the check.
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	// Control runs on the resolved IP just before connecting, so it covers
	// redirects and names that resolve (or re-resolve) to a blocked address.
	dialer := &net.Dialer{Timeout: Timeout, KeepAlive: 30 * time.Second, Control: checkAddress}
	t.DialContext = dialer.DialContext
	return t
}

func checkAddress(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || Blocked(ap.Addr()) {
		return fmt.Errorf("%w (%s)", ErrBlockedAddress, address)
	}
	return nil
}

var (
	// blockedPrefixes adds to the categories netip.Addr already knows.
	blockedPrefixes = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),          // "this network"
		netip.MustParsePrefix("100.64.0.0/10"),      // carrier-grade NAT, Tailscale
		netip.MustParsePrefix("255.255.255.255/32"), // broadcast
		netip.MustParsePrefix("::/96"),              // deprecated IPv4-compatible
		netip.MustParsePrefix("64:ff9b:1::/48"),     // local-use NAT64
		netip.MustParsePrefix("fec0::/10"),          // deprecated site-local
	}
	// nat64 carries an IPv4 address in its last four bytes (DNS64 on
	// IPv6-only networks), so that address decides.
	nat64 = netip.MustParsePrefix("64:ff9b::/96")
)

// Blocked reports whether ip is loopback, private, link-local, multicast,
// unspecified, 100.64.0.0/10 or another address no public site has.
func Blocked(ip netip.Addr) bool {
	ip = ip.WithZone("").Unmap()
	if nat64.Contains(ip) {
		b := ip.As16()
		ip = netip.AddrFrom4([4]byte(b[12:]))
	}
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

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
