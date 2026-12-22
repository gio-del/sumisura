package api

import (
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

// guardOrigin is the always-on defence against web pages a user visits
// reaching the local API (ADR-0052). It is not authentication: a client that
// sends no Origin (the tailor-cv skill, an iOS Shortcut, curl) passes.
//
// Every request must name a known Host, which defeats DNS rebinding. A
// request that can change data must also not carry a foreign Origin, which
// defeats cross-site request forgery, including the "simple" requests a
// browser sends without a preflight.
func guardOrigin(allowedHosts []string, next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, h := range allowedHosts {
		if h = hostName(strings.TrimSpace(h)); h != "" {
			allowed[h] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !knownHost(r.Host, allowed) {
			http.Error(w, "forbidden: unknown Host header (add the name to ALLOWED_HOSTS if it is yours)", http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if !allowedOrigin(r) {
				http.Error(w, "forbidden: cross-origin request", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// hostName reduces a Host header or an ALLOWED_HOSTS entry to its bare,
// lower-case name: no port, no IPv6 brackets, no trailing dot.
func hostName(hostport string) string {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.TrimSuffix(strings.TrimPrefix(hostport, "["), "]")
	}
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// knownHost accepts localhost, any IP address (a rebinding attack needs a
// name it controls), Tailscale's *.ts.net names and the configured extras.
func knownHost(hostport string, allowed map[string]bool) bool {
	host := hostName(hostport)
	if host == "localhost" || strings.HasSuffix(host, ".ts.net") || allowed[host] {
		return true
	}
	_, err := netip.ParseAddr(host)
	return err == nil
}

// allowedOrigin reports whether r's Origin may change data: absent, the
// browser extension, or the app's own.
func allowedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || isExtensionOrigin(origin) {
		return true
	}
	// A browser sets Sec-Fetch-Site itself and no page can forge it. It
	// keeps the web app working behind a proxy that rewrites Host.
	if r.Header.Get("Sec-Fetch-Site") == "same-origin" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false // includes "null", a sandboxed or privacy-stripped page
	}
	// The scheme itself is not compared: behind a TLS-terminating proxy the
	// backend sees plain HTTP for an https page.
	defaultPort := ":80"
	if u.Scheme == "https" {
		defaultPort = ":443"
	}
	return strings.EqualFold(strings.TrimSuffix(u.Host, defaultPort), strings.TrimSuffix(r.Host, defaultPort))
}

func isExtensionOrigin(origin string) bool {
	return strings.HasPrefix(origin, "moz-extension://") || strings.HasPrefix(origin, "chrome-extension://")
}

// allowExtensionCORS lets the browser extension, and no web page, read the
// response of the routes it calls cross-origin.
func allowExtensionCORS(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Vary", "Origin")
	if origin := r.Header.Get("Origin"); isExtensionOrigin(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
}
