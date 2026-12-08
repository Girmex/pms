package realtime

import (
	"encoding/json"
	"net/http"
	"net/url"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/ports"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 45 * time.Second
)

type wsClient struct {
	hub     *Hub
	conn    *websocket.Conn
	userID  int
	isAdmin bool
	send    chan []byte
}

// Hub maintains active authenticated WebSocket connections and fans out real-time domain events.
type Hub struct {
	mu       sync.RWMutex
	clients  map[int]map[*wsClient]struct{}
	upgrader websocket.Upgrader
	log      *zap.Logger
	closed   bool
}

func NewHub(frontendURL string, log *zap.Logger) *Hub {
	if log == nil {
		log = zap.L()
	}
	allowedOriginHost := ""
	if u, err := url.Parse(strings.TrimSpace(frontendURL)); err == nil {
		allowedOriginHost = strings.ToLower(u.Host)
	}

	h := &Hub{
		clients: make(map[int]map[*wsClient]struct{}),
		log:     log,
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if origin == "" {
				return true
			}
			parsed, err := url.Parse(origin)
			if err != nil {
				return false
			}
			host := strings.ToLower(parsed.Host)
			hostname := strings.ToLower(parsed.Hostname())
			return host == strings.ToLower(r.Host) ||
				(allowedOriginHost != "" && host == allowedOriginHost) ||
				hostname == "localhost" ||
				hostname == "127.0.0.1"
		},
	}
	return h
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	if u == nil {
		respond.WriteError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("websocket upgrade failed", zap.Error(err), zap.Int("user_id", u.ID))
		return
	}

	c := &wsClient{
		hub:     h,
		conn:    conn,
		userID:  u.ID,
		isAdmin: u.IsAdmin(),
		send:    make(chan []byte, 64),
	}
	h.register(c)

	go c.writePump()
	c.readPump()
}

func (h *Hub) register(c *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(c.send)
		return
	}
	if h.clients[c.userID] == nil {
		h.clients[c.userID] = make(map[*wsClient]struct{})
	}
	h.clients[c.userID][c] = struct{}{}
	h.log.Debug("websocket connected", zap.Int("user_id", c.userID), zap.Bool("is_admin", c.isAdmin))
}

func (h *Hub) unregister(c *wsClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[c.userID]; ok {
		if _, exists := set[c]; exists {
			delete(set, c)
			close(c.send)
			if len(set) == 0 {
				delete(h.clients, c.userID)
			}
			h.log.Debug("websocket disconnected", zap.Int("user_id", c.userID))
		}
	}
}

func (h *Hub) PublishToUser(userID int, eventType string, payload interface{}) {
	if userID <= 0 {
		return
	}
	h.PublishToUsers([]int{userID}, eventType, payload)
}

func (h *Hub) PublishToUsers(userIDs []int, eventType string, payload interface{}) {
	raw := marshalEvent(eventType, payload)
	if raw == nil {
		return
	}
	seen := make(map[int]struct{}, len(userIDs))
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.closed {
		return
	}
	for _, uid := range userIDs {
		if uid <= 0 {
			continue
		}
		if _, dup := seen[uid]; dup {
			continue
		}
		seen[uid] = struct{}{}
		for c := range h.clients[uid] {
			select {
			case c.send <- raw:
			default:
			}
		}
	}
}

func (h *Hub) PublishToAdmins(eventType string, payload interface{}) {
	raw := marshalEvent(eventType, payload)
	if raw == nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.closed {
		return
	}
	for _, set := range h.clients {
		for c := range set {
			if !c.isAdmin {
				continue
			}
			select {
			case c.send <- raw:
			default:
			}
		}
	}
}

func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for uid, set := range h.clients {
		for c := range set {
			_ = c.conn.Close()
			close(c.send)
		}
		delete(h.clients, uid)
	}
}

func marshalEvent(eventType string, payload interface{}) []byte {
	b, err := json.Marshal(ports.RealtimeEvent{
		Type:      eventType,
		Payload:   payload,
		Timestamp: time.Now().UnixMilli(),
	})
	if err != nil {
		return nil
	}
	return b
}

func (c *wsClient) readPump() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(4096)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		if strings.Contains(string(msg), `"ping"`) {
			if pong := marshalEvent("pong", nil); pong != nil {
				select {
				case c.send <- pong:
				default:
				}
			}
		}
	}
}

func (c *wsClient) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
