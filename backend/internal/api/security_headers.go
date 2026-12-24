package api

import "net/http"

// securityHeaders sets, on every response, the headers that stop a browser
// guessing a content type and another site showing the app in a frame (a
// click there is same-origin, so guardOrigin cannot catch it). Same-origin
// framing stays allowed: the CV preview is an iframe.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Content-Security-Policy", "frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}
