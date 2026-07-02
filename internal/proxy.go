package internal

import (
	"io"
	"net/http"
	"time"
)

// Client -> Proxy handler (copies and fowards client request) send its to backend -> backend -> backend sends response back to me, i fowrad it to client
func ProxyHandler(w http.ResponseWriter, r *http.Request) {

	targetURL := "http://localhost:8081" + r.URL.Path
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	req, _ := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	req.Header = r.Header.Clone()

	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Bad Gateway", 502)
		return
	}
	defer resp.Body.Close()

	for k, v := range r.Header {
		w.Header()[k] = v
	}

	w.WriteHeader(resp.StatusCode)

	io.Copy(w, resp.Body)
}
