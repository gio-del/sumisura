package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

const (
	// maxBodyBytes bounds every request body: far above a long job page or
	// approved CV content, far below what could exhaust a small server.
	maxBodyBytes = 2 << 20
	// maxSignInBodyBytes bounds the sign-in body, which is open before
	// sign-in and only ever holds a token or a username and password.
	maxSignInBodyBytes = 4 << 10
)

// limitRequestBody refuses a body that declares itself over the limit
// before any handler runs, and caps the rest (a chunked body declares no
// length) so decodeJSON fails on the first byte too many.
func limitRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(maxBodyBytes)
		if r.Method == http.MethodPost && r.URL.Path == "/api/auth/session" {
			limit = maxSignInBodyBytes
		}
		if r.ContentLength > limit {
			// So the browser extension can read the refusal too.
			allowExtensionCORS(w, r)
			writeBodyTooLarge(w, limit)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

// decodeJSON decodes the request body into v. When it can't, it answers
// the request (413 over the body limit, 400 otherwise) and returns false.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(r.Body).Decode(v)
	if err == nil {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeBodyTooLarge(w, tooLarge.Limit)
		return false
	}
	http.Error(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
	return false
}

func writeBodyTooLarge(w http.ResponseWriter, limit int64) {
	http.Error(w, fmt.Sprintf("request body is too large (limit %d KiB)", limit>>10), http.StatusRequestEntityTooLarge)
}
