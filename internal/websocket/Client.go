package websocket

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second    // max time to wait
	pongWait       = 60 * time.Second    // max time to inactive
	pingPeriod     = (pongWait * 9) / 10 // frecuence to send a ping
	maxMessageSize = 512
)

type Client struct {
	hub      *Hub
	id       string
	socket   *websocket.Conn
	outbound chan []byte
}

func NewClient(hub *Hub, socket *websocket.Conn) *Client {
	return &Client{
		hub:      hub,
		socket:   socket,
		outbound: make(chan []byte),
	}
}

func (c *Client) Write() {
	ticker := time.NewTicker(pingPeriod) // tempo to send ping

	for {
		select {
		case message, ok := <-c.outbound:
			c.socket.SetWriteDeadline(time.Now().Add(writeWait)) // limit time to write
			if !ok {
				c.socket.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.socket.NextWriter(websocket.TextMessage) // get writer to write message
			if err != nil {
				return
			}
			w.Write(message)
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.socket.SetWriteDeadline(time.Now().Add(writeWait)) // send ping, and virify if the client is disconeted
			if err := c.socket.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) Read() {
	defer func() {
		c.hub.unregister <- c // send to chan the client close
		c.socket.Close()      // close conection
	}()
	c.socket.SetReadLimit(maxMessageSize)
	c.socket.SetReadDeadline(time.Now().Add(pongWait))                                                             // limit time of inactive
	c.socket.SetPongHandler(func(string) error { c.socket.SetReadDeadline(time.Now().Add(pongWait)); return nil }) // when the client response this function keep the conection

	for {
		_, _, err := c.socket.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) { //  if the client is disconnect this end the for
				log.Printf("error de lectura: %v", err)
			}
			break
		}
	}
}
