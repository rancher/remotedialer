package remotedialer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// TestControlFramesDoNotRaceWithWrites must be run with -race. The peer sends ping and pong
// frames while this side writes data, as startPings does on a live tunnel.
func TestControlFramesDoNotRaceWithWrites(t *testing.T) {
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		peer, err := upgrader.Upgrade(rw, req, nil)
		if err != nil {
			return
		}
		defer peer.Close()
		go func() {
			for {
				if _, _, err := peer.NextReader(); err != nil {
					return
				}
			}
		}()
		for i := 0; i < 200; i++ {
			frame := websocket.PingMessage
			if i%2 == 1 {
				frame = websocket.PongMessage
			}
			if err := peer.WriteControl(frame, nil, time.Now().Add(time.Second)); err != nil {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}))
	defer server.Close()

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	ws := newWSConn(conn)
	defer ws.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := ws.NextReader(); err != nil { // runs the ping and pong handlers
				return
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			if err := ws.WriteMessage(websocket.BinaryMessage, time.Time{}, []byte("data")); err != nil {
				<-done
				return
			}
		}
	}
}
