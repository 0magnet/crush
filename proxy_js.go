//go:build js

package main

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/0magnet/bottle/vnet"
	"golang.org/x/net/http/httpproxy"

	// A page has no system certificate store, so TLS needs roots of its own.
	_ "golang.org/x/crypto/x509roots/fallback"
)

// proxyDialTimeout bounds a dial to the proxy on the page's loopback.
const proxyDialTimeout = 20 * time.Second

// proxyInstall runs before main, so every transport cloned from the
// default one later carries the proxy.
var _ = proxyInstall()

// proxyInstall sends HTTP through the proxy the environment names, when it
// names one. In a page Go's transport otherwise uses fetch, which CORS
// stops for most APIs. The proxy listens on the page's loopback, bottle's
// vnet, which is where the default transport now dials. ALL_PROXY counts,
// as the wasm visor's desk exports it (socks5h://127.0.0.1:4445).
func proxyInstall() bool {
	cfg := proxyConfig(os.Getenv)
	if cfg.HTTPProxy == "" && cfg.HTTPSProxy == "" {
		return false
	}
	pf := cfg.ProxyFunc()
	t := http.DefaultTransport.(*http.Transport)
	t.Proxy = func(r *http.Request) (*url.URL, error) { return pf(r.URL) }
	t.DialContext = func(_ context.Context, network, address string) (net.Conn, error) {
		return vnet.DialTimeout(network, address, proxyDialTimeout)
	}
	return true
}

// proxyConfig reads the proxy settings from getenv: HTTPS_PROXY and
// HTTP_PROXY, either falling back to ALL_PROXY, and NO_PROXY, in upper or
// lower case.
func proxyConfig(getenv func(string) string) *httpproxy.Config {
	first := func(names ...string) string {
		for _, n := range names {
			if v := getenv(n); v != "" {
				return v
			}
		}
		return ""
	}
	return &httpproxy.Config{
		HTTPProxy:  first("HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"),
		HTTPSProxy: first("HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy"),
		NoProxy:    first("NO_PROXY", "no_proxy"),
	}
}
