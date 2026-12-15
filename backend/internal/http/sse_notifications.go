package http

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const (
	maxSSEConnectionsPerUser = 8
	maxGlobalSSEConnections  = 4096
	sseClientChannelBuffer   = 8
	sseHeartbeatInterval     = 25 * time.Second
)

type NotificationEvent struct {
	Type      string `json:"type"`
	OrgID     string `json:"org_id,omitempty"`
	OrgName   string `json:"org_name,omitempty"`
	CreatedAt string `json:"created_at"`
}

type sseClient struct {
	ch   chan []byte
	done chan struct{}
	once sync.Once
}

func (c *sseClient) close() {
	c.once.Do(func() {
		close(c.done)
	})
}

type NotificationHub struct {
	mu      sync.RWMutex
	clients map[string][]*sseClient
	total   int
}

func newNotificationHub() *NotificationHub {
	hub := &NotificationHub{
		clients: make(map[string][]*sseClient),
	}
	runtimekv.Default().SubscribeUserEvents(func(userID, action string, payload []byte) {
		switch action {
		case "notification":
			if len(payload) > 0 {
				hub.publishLocalRaw(userID, payload)
			}
		case "session_logout", "auth_invalidated":
			hub.disconnectUserLocal(userID)
		}
	})
	return hub
}

func (h *NotificationHub) Subscribe(userID string) (*sseClient, func()) {
	client := &sseClient{
		ch:   make(chan []byte, sseClientChannelBuffer),
		done: make(chan struct{}),
	}

	h.mu.Lock()
	list := h.clients[userID]
	if len(list) < maxSSEConnectionsPerUser && h.total >= maxGlobalSSEConnections {
		h.mu.Unlock()
		return nil, nil
	}
	for len(list) >= maxSSEConnectionsPerUser {
		oldest := list[0]
		list = list[1:]
		h.total--
		oldest.close()
	}
	list = append(list, client)
	h.clients[userID] = list
	h.total++
	h.mu.Unlock()

	var unsubOnce sync.Once
	unsubscribe := func() {
		unsubOnce.Do(func() {
			h.mu.Lock()
			cur := h.clients[userID]
			for i, c := range cur {
				if c == client {
					cur = append(cur[:i], cur[i+1:]...)
					h.total--
					break
				}
			}
			if h.total < 0 {
				h.total = 0
			}
			if len(cur) == 0 {
				delete(h.clients, userID)
			} else {
				h.clients[userID] = cur
			}
			h.mu.Unlock()
			client.close()
		})
	}

	return client, unsubscribe
}

func (h *NotificationHub) disconnectUserLocal(userID string) {
	userID = strings.TrimSpace(userID)
	if h == nil || userID == "" {
		return
	}
	h.mu.Lock()
	targets := h.clients[userID]
	if len(targets) > 0 {
		delete(h.clients, userID)
		h.total -= len(targets)
		if h.total < 0 {
			h.total = 0
		}
	}
	h.mu.Unlock()
	for _, c := range targets {
		c.close()
	}
}

func (h *NotificationHub) publishLocalRaw(userID string, payload []byte) {
	userID = strings.TrimSpace(userID)
	if h == nil || userID == "" || len(payload) == 0 {
		return
	}
	h.mu.RLock()
	targets := h.clients[userID]
	copied := make([]*sseClient, len(targets))
	copy(copied, targets)
	h.mu.RUnlock()

	for _, c := range copied {
		select {
		case c.ch <- payload:
		default:
			// Drop if client buffer is full so slow consumers never block producers.
		}
	}
}

func (h *NotificationHub) Publish(userID string, ev NotificationEvent) {
	userID = strings.TrimSpace(userID)
	if h == nil || userID == "" {
		return
	}
	if ev.CreatedAt == "" {
		ev.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	payload, err := json.Marshal(ev)
	if err != nil {
		return
	}
	runtimekv.Default().PublishUserEvent(userID, "notification", payload)
}

func (s *Server) notifyUser(userID string, ev NotificationEvent) {
	if s == nil || s.notifHub == nil {
		return
	}
	s.notifHub.Publish(userID, ev)
}

func (s *Server) notifyUserByEmail(email string, ev NotificationEvent) {
	if s == nil || s.notifHub == nil || s.services == nil {
		return
	}
	if uid := s.services.Org.FindUserIDByEmail(email); uid != "" {
		s.notifHub.Publish(uid, ev)
	}
}

func (s *Server) isNotificationTypeEnabled(notifType string) bool {
	if s == nil || s.services == nil || s.services.Settings == nil {
		return true
	}
	return s.services.Settings.IsUserNotificationEnabled(notifType)
}

func (s *Server) emitUserNotification(userID, category, notifType, orgID, orgName, title, body, payload string) {
	if !s.isNotificationTypeEnabled(notifType) {
		return
	}
	if s.services != nil && s.services.User != nil {
		_, _ = s.services.User.CreateNotification(userID, category, notifType, orgID, orgName, title, body, payload)
	}
	s.notifyUser(userID, NotificationEvent{
		Type:    notifType,
		OrgID:   orgID,
		OrgName: orgName,
	})
}

func (s *Server) handleNotificationStream(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	sessionVal, _ := c.Get("session")
	session, _ := sessionVal.(domain.Session)
	sessionToken := s.extractSessionToken(c)
	if s.notifHub == nil || sessionToken == "" {
		c.Status(http.StatusServiceUnavailable)
		return
	}

	client, unsubscribe := s.notifHub.Subscribe(user.ID)
	if client == nil {
		c.Header("Retry-After", "30")
		c.Status(http.StatusServiceUnavailable)
		return
	}
	defer unsubscribe()

	// Disable HTTP write deadline for this long-lived SSE stream only.
	rc := http.NewResponseController(c.Writer)
	_ = rc.SetWriteDeadline(time.Time{})

	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return
	}

	_, _ = c.Writer.Write([]byte(": connected\n\n"))
	flusher.Flush()

	heartbeat := time.NewTicker(sseHeartbeatInterval)
	defer heartbeat.Stop()

	ctxDone := c.Request.Context().Done()
	for {
		select {
		case <-ctxDone:
			return
		case <-client.done:
			return
		case payload := <-client.ch:
			if _, err := c.Writer.Write([]byte("event: notification\ndata: ")); err != nil {
				return
			}
			if _, err := c.Writer.Write(payload); err != nil {
				return
			}
			if _, err := c.Writer.Write([]byte("\n\n")); err != nil {
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			if !session.ExpiresAt.IsZero() && time.Now().UTC().After(session.ExpiresAt) {
				return
			}
			if _, err := c.Writer.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
