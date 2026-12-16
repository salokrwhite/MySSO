package http

import (
	"encoding/json"
	"hash/fnv"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
)

const (
	maxSSEConnectionsPerUser = 4
	defaultMaxGlobalSSEConns = 8192
	sseClientChannelBuffer   = 8
	sseHeartbeatInterval     = 25 * time.Second
	sseWriteTimeout          = 10 * time.Second
	sseHubShardCount         = 64
)

var maxGlobalSSEConnections = loadMaxGlobalSSEConnections()

func loadMaxGlobalSSEConnections() int64 {
	if raw := strings.TrimSpace(os.Getenv("SSE_MAX_CONNECTIONS")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed >= 64 {
			return parsed
		}
	}
	return defaultMaxGlobalSSEConns
}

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

type sseHubShard struct {
	mu      sync.RWMutex
	clients map[string][]*sseClient
}

type NotificationHub struct {
	shards [sseHubShardCount]sseHubShard
	total  atomic.Int64
}

func newNotificationHub() *NotificationHub {
	hub := &NotificationHub{}
	for i := range hub.shards {
		hub.shards[i].clients = make(map[string][]*sseClient)
	}
	runtimekv.Default().SubscribeUserEvents(func(userID, action string, payload []byte) {
		switch action {
		case "notification":
			if len(payload) > 0 {
				hub.publishLocalRaw(userID, payload)
			}
		case "session_revoked":
			revokedPayload, _ := json.Marshal(NotificationEvent{
				Type:      "session_revoked",
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			})
			hub.publishLocalRaw(userID, revokedPayload)
		case "session_logout", "auth_invalidated":
			invalPayload, _ := json.Marshal(NotificationEvent{
				Type:      action,
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			})
			hub.disconnectUserLocalWithPayload(userID, invalPayload)
		}
	})
	return hub
}

func (h *NotificationHub) shardFor(userID string) *sseHubShard {
	fnvHash := fnv.New32a()
	_, _ = fnvHash.Write([]byte(userID))
	return &h.shards[fnvHash.Sum32()%sseHubShardCount]
}

func (h *NotificationHub) Subscribe(userID string) (*sseClient, func()) {
	client := &sseClient{
		ch:   make(chan []byte, sseClientChannelBuffer),
		done: make(chan struct{}),
	}

	sh := h.shardFor(userID)
	sh.mu.Lock()
	list := sh.clients[userID]
	if len(list) < maxSSEConnectionsPerUser && h.total.Load() >= maxGlobalSSEConnections {
		sh.mu.Unlock()
		return nil, nil
	}
	var evicted []*sseClient
	for len(list) >= maxSSEConnectionsPerUser {
		oldest := list[0]
		list = list[1:]
		h.total.Add(-1)
		evicted = append(evicted, oldest)
	}
	list = append(list, client)
	sh.clients[userID] = list
	h.total.Add(1)
	sh.mu.Unlock()

	for _, old := range evicted {
		old.close()
	}

	var unsubOnce sync.Once
	unsubscribe := func() {
		unsubOnce.Do(func() {
			sh.mu.Lock()
			cur := sh.clients[userID]
			for i, c := range cur {
				if c == client {
					cur = append(cur[:i], cur[i+1:]...)
					if next := h.total.Add(-1); next < 0 {
						h.total.Store(0)
					}
					break
				}
			}
			if len(cur) == 0 {
				delete(sh.clients, userID)
			} else {
				sh.clients[userID] = cur
			}
			sh.mu.Unlock()
			client.close()
		})
	}

	return client, unsubscribe
}

func (h *NotificationHub) disconnectUserLocal(userID string) {
	h.disconnectUserLocalWithPayload(userID, nil)
}

func (h *NotificationHub) disconnectUserLocalWithPayload(userID string, finalPayload []byte) {
	userID = strings.TrimSpace(userID)
	if h == nil || userID == "" {
		return
	}
	sh := h.shardFor(userID)
	sh.mu.Lock()
	targets := sh.clients[userID]
	if len(targets) > 0 {
		delete(sh.clients, userID)
		if next := h.total.Add(-int64(len(targets))); next < 0 {
			h.total.Store(0)
		}
	}
	sh.mu.Unlock()
	for _, c := range targets {
		if len(finalPayload) > 0 {
			select {
			case c.ch <- finalPayload:
			default:
			}
		}
		c.close()
	}
}

func (h *NotificationHub) publishLocalRaw(userID string, payload []byte) {
	userID = strings.TrimSpace(userID)
	if h == nil || userID == "" || len(payload) == 0 {
		return
	}
	sh := h.shardFor(userID)
	sh.mu.RLock()
	targets := sh.clients[userID]
	copied := make([]*sseClient, len(targets))
	copy(copied, targets)
	sh.mu.RUnlock()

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

	writeSSE := func(chunks ...[]byte) bool {
		_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
		for _, chunk := range chunks {
			if _, err := c.Writer.Write(chunk); err != nil {
				return false
			}
		}
		flusher.Flush()
		return true
	}

	if !writeSSE([]byte(": connected\n\n")) {
		return
	}

	heartbeat := time.NewTicker(sseHeartbeatInterval)
	defer heartbeat.Stop()

	ctxDone := c.Request.Context().Done()
	heartbeatTicks := 0
	for {
		select {
		case <-ctxDone:
			return
		case <-client.done:
			for {
				select {
				case payload := <-client.ch:
					_ = writeSSE([]byte("event: notification\ndata: "), payload, []byte("\n\n"))
				default:
					return
				}
			}
		case payload := <-client.ch:
			if !writeSSE([]byte("event: notification\ndata: "), payload, []byte("\n\n")) {
				return
			}
		case <-heartbeat.C:
			if !session.ExpiresAt.IsZero() && time.Now().UTC().After(session.ExpiresAt) {
				return
			}
			heartbeatTicks++
			if heartbeatTicks%2 == 0 && s.services != nil && s.services.Auth != nil {
				curUser, _, err := s.services.Auth.CurrentUser(sessionToken)
				if err != nil || curUser.ID != user.ID || curUser.AuthVersion != user.AuthVersion || curUser.Status != domain.UserActive {
					invalPayload, _ := json.Marshal(NotificationEvent{
						Type:      "auth_invalidated",
						CreatedAt: time.Now().UTC().Format(time.RFC3339),
					})
					_ = writeSSE([]byte("event: notification\ndata: "), invalPayload, []byte("\n\n"))
					return
				}
			}
			if !writeSSE([]byte(": ping\n\n")) {
				return
			}
		}
	}
}
