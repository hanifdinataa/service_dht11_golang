package handler

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // izinkan semua origin
}

// hub menyimpan seluruh koneksi WS aktif
type hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]struct{}
}

var wsHub = &hub{clients: make(map[*websocket.Conn]struct{})}

// WSHandler: Flutter connect ke `ws://<ip>:8080/ws`
func WSHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	wsHub.mu.Lock()
	wsHub.clients[conn] = struct{}{}
	wsHub.mu.Unlock()
}

// broadcast dipanggil tiap ada data baru
func broadcast(v interface{}) {
	msg, _ := json.Marshal(v)
	wsHub.mu.Lock()
	defer wsHub.mu.Unlock()
	for c := range wsHub.clients {
		if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
			c.Close()
			delete(wsHub.clients, c)
		}
	}
}
