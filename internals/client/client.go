package client

import (
	"fmt"

	"github.com/gorilla/websocket"
)

type Client struct {
	Ws       *websocket.Conn
	Received chan []byte
}

// broadcasting messages are panding
func (c *Client) Sendmsg() {
	defer c.Ws.Close()
	for {
		_, msg, err := c.Ws.ReadMessage()
		if err != nil {
			break
		}
		fmt.Println(msg)

	}
}

func (c *Client) Receivemsg() {
	defer c.Ws.Close()
	for msgs := range c.Received {
		err := c.Ws.WriteMessage(websocket.TextMessage, msgs)
		if err != nil {
			return
		}
	}

}
