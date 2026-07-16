package middleware

import (
	"net/http"
)

// Authorization rejects requests that don't carry the shared secret in the
// X-Proxy-Auth header.
func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secretToken := "my-local-secret"
		incomingToken := r.Header.Get("X-Proxy-Auth")

		if secretToken != incomingToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
