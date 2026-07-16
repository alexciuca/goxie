// Package proxy builds the reverse proxy handler on top of the standard
package proxy

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"time"

	"goxie/internal/balancer"
)

// New returns a handler that forwards every request to an upstream chosen by
// the balancer.
func New(b balancer.Balancer) http.Handler {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}

	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			target := b.Next()
			pr.SetURL(target)
			pr.SetXForwarded()
		},
		Transport: transport,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("upstream error", "method", r.Method, "path", r.URL.Path, "err", err)
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
		},
	}
}
