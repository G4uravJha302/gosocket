package go_socket

import (
	"fmt"
	"net/http"

	"github.com/G4uravJha302/gosock/internals/client"
	"github.com/gorilla/websocket"
)

type Socket struct {
	clients map[*client.Client]bool
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func New() *Socket {
	return &Socket{
		clients: make(map[*client.Client]bool),
	}
}

func (s *Socket) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		fmt.Println("error", err)
		return
	}

	client := &client.Client{
		Ws: conn,
	}

	s.clients[client] = true
}


