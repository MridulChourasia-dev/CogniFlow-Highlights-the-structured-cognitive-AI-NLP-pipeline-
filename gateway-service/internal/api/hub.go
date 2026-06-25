package api

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
)

type WebSocketClient struct {
	conn net.Conn
	send chan []byte
}

type Hub struct {
	clients    map[*WebSocketClient]bool
	broadcast  chan []byte
	register   chan *WebSocketClient
	unregister chan *WebSocketClient
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*WebSocketClient]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *WebSocketClient),
		unregister: make(chan *WebSocketClient),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Println("[WebSocket Hub] Client connected")
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Println("[WebSocket Hub] Client disconnected")
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) Broadcast(msg []byte) {
	h.broadcast <- msg
}

// Upgrade upgrades the HTTP connection to WebSocket protocol.
func (h *Hub) Upgrade(w http.ResponseWriter, r *http.Request) (*WebSocketClient, error) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, fmt.Errorf("webserver doesn't support hijacking")
	}
	conn, bufrw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	key := r.Header.Get("Sec-WebSocket-Key")
	// SEC-WEBSOCKET SHA-1 magic string calculation
	hash := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	respKey := base64.StdEncoding.EncodeToString(hash[:])

	// Send HTTP switching protocols response
	bufrw.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	bufrw.WriteString("Upgrade: websocket\r\n")
	bufrw.WriteString("Connection: Upgrade\r\n")
	bufrw.WriteString("Sec-WebSocket-Accept: " + respKey + "\r\n\r\n")
	bufrw.Flush()

	client := &WebSocketClient{
		conn: conn,
		send: make(chan []byte, 256),
	}

	h.register <- client

	// Start write pump in a separate goroutine
	go client.writePump()
	// Start read pump to clean up on close
	go client.readPump(h)

	return client, nil
}

func (c *WebSocketClient) writePump() {
	defer func() {
		c.conn.Close()
	}()
	for {
		message, ok := <-c.send
		if !ok {
			// The hub closed the channel. Send close frame.
			_ = writeFrame(c.conn, 0x08, []byte{}) // Close control frame
			return
		}

		if err := writeFrame(c.conn, 0x01, message); err != nil {
			log.Printf("[WebSocket] Write frame error: %v", err)
			return
		}
	}
}

func (c *WebSocketClient) readPump(h *Hub) {
	defer func() {
		h.unregister <- c
		c.conn.Close()
	}()

	// Keep reading frames until an error occurs (socket closes)
	buf := make([]byte, 1024)
	for {
		_, err := c.conn.Read(buf)
		if err != nil {
			break
		}
		// Discard incoming messages (one-way server-to-client updates)
	}
}

// writeFrame writes a basic WebSocket frame without mask (server to client frames must not be masked)
func writeFrame(w io.Writer, opcode byte, payload []byte) error {
	length := len(payload)

	var header []byte
	// FIN set (0x80), Opcode (opcode)
	firstByte := 0x80 | opcode

	if length <= 125 {
		header = []byte{firstByte, byte(length)}
	} else if length <= 65535 {
		header = []byte{firstByte, 126, byte(length >> 8), byte(length & 0xff)}
	} else {
		// Large payload (8 bytes length)
		header = make([]byte, 10)
		header[0] = firstByte
		header[1] = 127
		for i := 0; i < 8; i++ {
			header[2+i] = byte(length >> (56 - i*8))
		}
	}

	if _, err := w.Write(header); err != nil {
		return err
	}
	if length > 0 {
		if _, err := w.Write(payload); err != nil {
			return err
		}
	}
	return nil
}
