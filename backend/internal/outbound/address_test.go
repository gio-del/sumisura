package outbound_test

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/outbound"
)

func TestBlocked(t *testing.T) {
	for _, ip := range []string{
		"127.0.0.1", "127.8.8.8", "10.0.0.1", "172.16.0.1", "192.168.1.1", "169.254.169.254",
		"0.0.0.0", "0.1.2.3", "100.64.0.1", "100.127.255.254", "224.0.0.1", "255.255.255.255",
		"::1", "::", "fe80::1", "fe80::1%eth0", "fc00::1", "fd7a:115c:a1e0::1", "fec0::1", "ff02::1",
		"::ffff:127.0.0.1", "::ffff:192.168.1.1", "::127.0.0.1", "64:ff9b::7f00:1", "64:ff9b:1::1",
	} {
		if !outbound.Blocked(netip.MustParseAddr(ip)) {
			t.Errorf("%s: not blocked", ip)
		}
	}
	for _, ip := range []string{
		"93.184.216.34", "8.8.8.8", "100.63.255.255", "100.128.0.1", "172.32.0.1",
		"2606:4700:4700::1111", "::ffff:8.8.8.8", "64:ff9b::808:808",
	} {
		if outbound.Blocked(netip.MustParseAddr(ip)) {
			t.Errorf("%s: blocked", ip)
		}
	}
}

func TestClient_BlockedAddressIsNeverReached(t *testing.T) {
	for _, tc := range []struct{ network, address, host string }{
		{"tcp4", "127.0.0.1:0", "127.0.0.1"},
		{"tcp4", "127.0.0.1:0", "localhost"}, // a name resolving to a blocked address
		{"tcp6", "[::1]:0", "::1"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			listener, err := net.Listen(tc.network, tc.address)
			if err != nil {
				t.Skipf("cannot listen on %s: %v", tc.address, err)
			}
			var hits atomic.Int32
			site := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				hits.Add(1)
			}))
			_ = site.Listener.Close()
			site.Listener = listener
			site.Start()
			defer site.Close()

			_, port, _ := net.SplitHostPort(listener.Addr().String())
			resp, err := outbound.Client.Get("http://" + net.JoinHostPort(tc.host, port))
			if err == nil {
				_ = resp.Body.Close()
			}
			if !errors.Is(err, outbound.ErrBlockedAddress) {
				t.Errorf("err = %v, want ErrBlockedAddress", err)
			}
			if n := hits.Load(); n != 0 {
				t.Errorf("%d requests reached the site", n)
			}
		})
	}
}

// A public site redirecting into the private network: the first hop is served
// by a stand-in transport, the second goes through the real one.
func TestClient_BlockedRedirect(t *testing.T) {
	for _, target := range []string{"http://127.0.0.1:1/", "http://[::1]:1/", "http://192.168.1.1/"} {
		real := outbound.Client.Transport
		outbound.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "jobs.example" {
				return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {target}}, Body: http.NoBody, Request: r}, nil
			}
			return real.RoundTrip(r)
		})
		resp, err := outbound.Client.Get("http://jobs.example/role")
		outbound.Client.Transport = real
		if err == nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(err, outbound.ErrBlockedAddress) {
			t.Errorf("%s: err = %v, want ErrBlockedAddress", target, err)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
