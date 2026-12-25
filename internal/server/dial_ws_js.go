//go:build js

package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/coder/websocket"
)

// errNoTunnel is returned under js/wasm, where a page's websocket cannot
// send the header that carries the tunnel token.
var errNoTunnel = errors.New("a tunnel server cannot run in a browser page")

func dialTunnelWS(context.Context, string, *http.Client, http.Header) (*websocket.Conn, *http.Response, error) {
	return nil, nil, errNoTunnel
}
