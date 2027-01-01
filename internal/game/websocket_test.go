package game

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dv1x3r/amazing-core/internal/lib/webserver/middleware"

	"github.com/coder/websocket"
)

func TestWebSocketHandler(t *testing.T) {
	handler := webSocketHandler(func(conn net.Conn) {
		defer conn.Close()
		line, _ := bufio.NewReader(conn).ReadString('\n')
		conn.Write([]byte(line + conn.RemoteAddr().Network() + " " + conn.RemoteAddr().String()))
	})
	server := httptest.NewServer(middleware.IPExtractor()(handler))
	defer server.Close()

	// The page is on another address than the game server, and there is a proxy between them.
	ws, _, err := websocket.Dial(t.Context(), server.URL, &websocket.DialOptions{HTTPHeader: http.Header{
		"Origin":          {"https://play.example.com"},
		"X-Forwarded-For": {"203.0.113.7"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	if err := ws.Write(t.Context(), websocket.MessageText, []byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	_, got, err := ws.Read(t.Context())
	if want := "hello\nwebsocket 203.0.113.7:0"; err != nil || string(got) != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
