package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// NewReverseProxy создает новый ReverseProxy для целевого URL.
func NewReverseProxy(target string) (*httputil.ReverseProxy, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		log.Printf("ERROR: Failed to parse target URL %s: %v", target, err)
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Модифицируем Director для корректной пересылки запроса.
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = targetURL.Scheme
		req.URL.Host = targetURL.Host
		req.Host = targetURL.Host
	}

	return proxy, nil
}
