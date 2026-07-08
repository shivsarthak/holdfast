package server

import (
	"net/http"
	"net/url"
	"strings"
)

func normalizeForwardedRequest(r *http.Request) *http.Request {
	proto := firstForwardedValue(r.Header.Get("X-Forwarded-Proto"))
	host := firstForwardedValue(r.Header.Get("X-Forwarded-Host"))

	if proto == "" && host == "" {
		if r.URL.Scheme == "" {
			clone := r.Clone(r.Context())
			clone.URL.Scheme = schemeFromTLS(r)
			return clone
		}
		return r
	}

	clone := r.Clone(r.Context())
	if proto != "" {
		clone.URL.Scheme = strings.ToLower(proto)
	}
	if clone.URL.Scheme == "" {
		clone.URL.Scheme = schemeFromTLS(r)
	}
	if host != "" {
		clone.Host = host
		clone.URL.Host = host
	}
	return clone
}

func requestBaseURL(r *http.Request, fallback *url.URL) *url.URL {
	if r == nil {
		return cloneURL(fallback)
	}

	scheme := r.URL.Scheme
	if scheme == "" {
		scheme = schemeFromTLS(r)
	}
	host := r.Host
	if r.URL.Host != "" {
		host = r.URL.Host
	}
	if host == "" {
		return cloneURL(fallback)
	}
	return &url.URL{Scheme: scheme, Host: host}
}

func firstForwardedValue(header string) string {
	if header == "" {
		return ""
	}
	value := strings.TrimSpace(strings.Split(header, ",")[0])
	if strings.ContainsAny(value, "\r\n") {
		return ""
	}
	return value
}

func schemeFromTLS(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func cloneURL(input *url.URL) *url.URL {
	if input == nil {
		return nil
	}
	clone := *input
	return &clone
}
