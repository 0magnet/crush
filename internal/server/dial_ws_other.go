//go:build !js

package server

import (
	"context"
	"net/http"

	"github.com/coder/websocket"
)

// dialTunnelWS dials the websocket at url through client, sending header.
func dialTunnelWS(ctx context.Context, url string, client *http.Client, header http.Header) (*websocket.Conn, *http.Response, error) {
	return websocket.Dial(ctx, url, &websocket.DialOptions{ //nolint:wrapcheck
		HTTPClient: client,
		HTTPHeader: header,
	})
}
