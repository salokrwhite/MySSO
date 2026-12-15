package runtimekv

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type busEnvelope struct {
	Origin  string `json:"origin"`
	Kind    string `json:"kind"` // "inval" or "user"
	Topic   string `json:"topic,omitempty"`
	Key     string `json:"key,omitempty"`
	UserID  string `json:"user_id,omitempty"`
	Action  string `json:"action,omitempty"`
	Payload []byte `json:"payload,omitempty"`
}

func busChannelName(prefix string) string {
	return fmt.Sprintf("%s:bus:v1", SanitizeKeyPrefix(prefix))
}

func (m *Manager) SubscribeInvalidation(topic string, fn func(key string)) {
	topic = strings.TrimSpace(topic)
	if topic == "" || fn == nil {
		return
	}
	m.subMu.Lock()
	m.invalSubs[topic] = append(m.invalSubs[topic], fn)
	m.subMu.Unlock()
}

func (m *Manager) SubscribeUserEvents(fn func(userID, action string, payload []byte)) {
	if fn == nil {
		return
	}
	m.subMu.Lock()
	m.userEvtSubs = append(m.userEvtSubs, fn)
	m.subMu.Unlock()
}

func (m *Manager) PublishInvalidation(topic, key string) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return
	}
	m.dispatchInvalidationLocal(topic, key)
	if st := m.redisState.Load(); st != nil {
		raw, err := json.Marshal(busEnvelope{
			Origin: m.nodeID,
			Kind:   "inval",
			Topic:  topic,
			Key:    key,
		})
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			_ = st.client.Publish(ctx, busChannelName(st.keyPrefix), raw).Err()
			cancel()
		}
	}
}

func (m *Manager) PublishUserEvent(userID, action string, payload []byte) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return
	}
	m.dispatchUserEventLocal(userID, action, payload)
	if st := m.redisState.Load(); st != nil {
		raw, err := json.Marshal(busEnvelope{
			Origin:  m.nodeID,
			Kind:    "user",
			UserID:  userID,
			Action:  action,
			Payload: payload,
		})
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			_ = st.client.Publish(ctx, busChannelName(st.keyPrefix), raw).Err()
			cancel()
		}
	}
}

func (m *Manager) dispatchInvalidationLocal(topic, key string) {
	m.subMu.RLock()
	handlers := append([]func(string){}, m.invalSubs[topic]...)
	m.subMu.RUnlock()
	for _, fn := range handlers {
		fn(key)
	}
}

func (m *Manager) dispatchUserEventLocal(userID, action string, payload []byte) {
	m.subMu.RLock()
	handlers := append([]func(string, string, []byte){}, m.userEvtSubs...)
	m.subMu.RUnlock()
	for _, fn := range handlers {
		fn(userID, action, payload)
	}
}

func (m *Manager) runPubSubLoop(ctx context.Context, client *redis.Client, prefix string) {
	channel := busChannelName(prefix)
	backoff := 500 * time.Millisecond
	for {
		if ctx.Err() != nil {
			return
		}
		pubsub := client.Subscribe(ctx, channel)
		ch := pubsub.Channel()
		loopBroken := false
		for !loopBroken {
			select {
			case <-ctx.Done():
				_ = pubsub.Close()
				return
			case msg, ok := <-ch:
				if !ok {
					loopBroken = true
					break
				}
				backoff = 500 * time.Millisecond
				var env busEnvelope
				if err := json.Unmarshal([]byte(msg.Payload), &env); err != nil {
					continue
				}
				if env.Origin == m.nodeID {
					continue
				}
				switch env.Kind {
				case "inval":
					m.dispatchInvalidationLocal(env.Topic, env.Key)
				case "user":
					m.dispatchUserEventLocal(env.UserID, env.Action, env.Payload)
				}
			}
		}
		_ = pubsub.Close()
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
			if backoff < 10*time.Second {
				backoff *= 2
			}
		}
	}
}
