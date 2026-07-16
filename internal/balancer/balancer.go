// Package balancer decides which upstream server each request goes to.
package balancer

import (
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"
)

// Balancer picks the upstream for the next request
type Balancer interface {
	Next() *url.URL
}

// RoundRobin cycles through upstreams in order. The counter is atomic because
// the HTTP server calls Next from many goroutines at once.
type RoundRobin struct {
	upstreams []*url.URL
	counter   atomic.Uint64
}

func NewRoundRobin(rawURLs []string) (*RoundRobin, error) {
	if len(rawURLs) == 0 {
		return nil, fmt.Errorf("balancer: at least one upstream is required")
	}

	upstreams := make([]*url.URL, 0, len(rawURLs))
	for _, raw := range rawURLs {
		raw = strings.TrimSpace(raw)
		u, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("balancer: invalid upstream %q: %w", raw, err)
		}
		if u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("balancer: upstream %q must include scheme and host, e.g. http://localhost:8081", raw)
		}
		upstreams = append(upstreams, u)
	}

	return &RoundRobin{upstreams: upstreams}, nil
}

func (rr *RoundRobin) Next() *url.URL {
	// Add returns the incremented value, so subtract 1 to start at upstream 0.
	n := rr.counter.Add(1) - 1
	return rr.upstreams[n%uint64(len(rr.upstreams))]
}
