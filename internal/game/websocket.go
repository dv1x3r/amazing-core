package game

import (
	"net"
	"net/http"

	"github.com/dv1x3r/amazing-core/internal/lib/webserver/middleware"

	"github.com/coder/websocket"
)

// webSocketHandler accepts a WebSocket and serves it until the client disconnects.
func webSocketHandler(serve func(net.Conn)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// The page of the web client can be on any address.
		// Another site gets nothing here without a password,
		// the browser does not keep a login for this server.
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return // Accept has written the error response
		}
		serve(&webSocketConn{
			Conn:     websocket.NetConn(r.Context(), ws, websocket.MessageText),
			ws:       ws,
			remoteIP: r.Context().Value(middleware.IPExtractorKey).(string),
		})
	}
}

// webSocketConn lets the server use a WebSocket like a TCP connection.
type webSocketConn struct {
	net.Conn
	ws       *websocket.Conn
	remoteIP string
}

// Close does not wait for the answer of the client, World can call it under its lock.
func (c *webSocketConn) Close() error {
	return c.ws.CloseNow()
}

// RemoteAddr is the address of the client, the connection itself can be from a reverse proxy.
func (c *webSocketConn) RemoteAddr() net.Addr {
	return webSocketAddr(c.remoteIP)
}

type webSocketAddr string

func (webSocketAddr) Network() string {
	return "websocket"
}

func (a webSocketAddr) String() string {
	return net.JoinHostPort(string(a), "0")
}
