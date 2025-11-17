package ws

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/mairuu/sa-backend/internal/events"
	"github.com/mairuu/sa-backend/pkg/bus"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now
	},
}

// WebSocketConnection represents a client connection
type WebSocketConnection struct {
	conn      *websocket.Conn
	bookingID string
	send      chan WebSocketMessage
}

// WebSocketMessage represents a message sent to the client
type WebSocketMessage struct {
	Type      string `json:"type"`
	BookingID string `json:"booking_id"`
	Data      any    `json:"data"`
	Timestamp string `json:"timestamp"`
}

// WebSocketManager manages WebSocket connections with type-safe event handling
type WebSocketManager struct {
	connections map[string]*WebSocketConnection // bookingID -> connection
	register    chan *WebSocketConnection
	unregister  chan *WebSocketConnection
	mutex       sync.RWMutex
}

// NewWebSocketManager creates a new WebSocket manager
func NewWebSocketManager() *WebSocketManager {
	manager := &WebSocketManager{
		connections: make(map[string]*WebSocketConnection),
		register:    make(chan *WebSocketConnection),
		unregister:  make(chan *WebSocketConnection),
	}

	go manager.run()
	return manager
}

func (wsm *WebSocketManager) SubscribeToEvents(_bus *bus.Bus) {
	bus.Subscribe(_bus, wsm.createProgressHandler())
	bus.Subscribe(_bus, wsm.createBookingCompletedHandler())
	bus.Subscribe(_bus, wsm.createBookingFailedHandler())
}

// run handles connection management
func (wsm *WebSocketManager) run() {
	for {
		select {
		case conn := <-wsm.register:
			wsm.mutex.Lock()
			wsm.connections[conn.bookingID] = conn
			wsm.mutex.Unlock()
			log.Printf("WebSocket client connected for booking %s", conn.bookingID)

		case conn := <-wsm.unregister:
			wsm.mutex.Lock()
			if _, ok := wsm.connections[conn.bookingID]; ok {
				delete(wsm.connections, conn.bookingID)
				close(conn.send)
				conn.conn.Close()
			}
			wsm.mutex.Unlock()
			log.Printf("WebSocket client disconnected for booking %s", conn.bookingID)
		}
	}
}

// HandleWebSocket handles WebSocket connections
func (wsm *WebSocketManager) HandleWebSocket(c *gin.Context) {
	bookingID := c.Query("booking_id")
	if bookingID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "booking_id is required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	client := &WebSocketConnection{
		conn:      conn,
		bookingID: bookingID,
		send:      make(chan WebSocketMessage, 256),
	}

	wsm.register <- client

	go client.writePump(wsm)
	go client.readPump(wsm)
}

// writePump handles sending messages to the client
func (c *WebSocketConnection) writePump(_ *WebSocketManager) {
	defer func() {
		c.conn.Close()
	}()

	for message := range c.send {

		if err := c.conn.WriteJSON(message); err != nil {
			log.Printf("Error writing WebSocket message: %v", err)
			return
		}
	}
}

// readPump handles receiving messages from the client (keepalive)
func (c *WebSocketConnection) readPump(wsm *WebSocketManager) {
	defer func() {
		wsm.unregister <- c
		c.conn.Close()
	}()

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
	}
}

// SendToBooking sends a typed message to a specific booking's WebSocket connection
func SendToBooking[T bus.Payload](wsm *WebSocketManager, bookingID string, messageType string, data T) error {
	wsm.mutex.RLock()
	conn, exists := wsm.connections[bookingID]
	wsm.mutex.RUnlock()

	if !exists {
		return nil // Connection doesn't exist, ignore silently
	}

	message := WebSocketMessage{
		Type:      messageType,
		BookingID: bookingID,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	select {
	case conn.send <- message:
		return nil
	default:
		// Connection buffer is full, close it
		wsm.unregister <- conn
		return fmt.Errorf("connection buffer full for booking %s", bookingID)
	}
}

// createProgressHandler creates a type-safe event handler for progress updates
func (wsm *WebSocketManager) createProgressHandler() bus.Listener[events.BookingProgressPayload] {
	return bus.LisenterFunc[events.BookingProgressPayload](func(ctx context.Context, event bus.Event[events.BookingProgressPayload]) error {
		bookingID := strconv.Itoa(int(event.Payload.BookingID))
		return SendToBooking(wsm, bookingID, "progress", event.Payload)
	})
}

// createBookingCompletedHandler creates a handler for booking completion
func (wsm *WebSocketManager) createBookingCompletedHandler() bus.Listener[events.BookingConfirmedPayload] {
	return bus.LisenterFunc[events.BookingConfirmedPayload](func(ctx context.Context, event bus.Event[events.BookingConfirmedPayload]) error {
		bookingID := strconv.Itoa(int(event.Payload.BookingID))
		return SendToBooking(wsm, bookingID, "booking_confirmed", event.Payload)
	})
}

// createBookingFailedHandler creates a handler for booking failures
func (wsm *WebSocketManager) createBookingFailedHandler() bus.Listener[events.BookingFailedPayload] {
	return bus.LisenterFunc[events.BookingFailedPayload](func(ctx context.Context, event bus.Event[events.BookingFailedPayload]) error {
		bookingID := strconv.Itoa(int(event.Payload.BookingID))
		return SendToBooking(wsm, bookingID, "booking_failed", event.Payload)
	})
}
