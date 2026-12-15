package runtimekv

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	numUserBusShards   = 64
	pubSubChannelBuf   = 4096
	pubSubWorkerCount  = 4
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

func invalChannelName(prefix string) string {
	return fmt.Sprintf("%s:bus:inval:v1", SanitizeKeyPrefix(prefix))
}

func userShardChannelName(prefix, userID string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(userID))
	shard := h.Sum32() % numUserBusShards
	return fmt.Sprintf("%s:bus:user:v1:%02d", SanitizeKeyPrefix(prefix), shard)
}

func allUserShardChannels(prefix string) []string {
	clean := SanitizeKeyPrefix(prefix)
	channels := make([]string, numUserBusShards)
	for i := 0; i < numUserBusShards; i++ {
		channels[i] = fmt.Sprintf("%s:bus:user:v1:%02d", clean, i)
	}
	return channels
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

func (m *Manager) publishInvalidationOnState(st *activeRedisState, topic, key string) {
	if st == nil || st.isCircuitOpen() {
		return
	}
	raw, err := json.Marshal(busEnvelope{
		Origin: m.nodeID,
		Kind:   "inval",
		Topic:  topic,
		Key:    key,
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
	pErr := st.client.Publish(ctx, invalChannelName(st.keyPrefix), raw).Err()
	cancel()
	st.recordRedisResult(pErr)
}

func (m *Manager) PublishInvalidation(topic, key string) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return
	}
	m.dispatchInvalidationLocal(topic, key)
	if st := m.usableRedisState(); st != nil {
		m.publishInvalidationOnState(st, topic, key)
	}
}

func (m *Manager) PublishUserEvent(userID, action string, payload []byte) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return
	}
	m.dispatchUserEventLocal(userID, action, payload)
	if st := m.usableRedisState(); st != nil {
		raw, err := json.Marshal(busEnvelope{
			Origin:  m.nodeID,
			Kind:    "user",
			UserID:  userID,
			Action:  action,
			Payload: payload,
		})
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), redisHotOpTimeout)
			pErr := st.client.Publish(ctx, userShardChannelName(st.keyPrefix, userID), raw).Err()
			cancel()
			st.recordRedisResult(pErr)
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

// runInvalPubSubLoop runs on a dedicated Redis Pub/Sub connection with a 4096-message buffer and worker pool
// so security cache invalidations are completely isolated from user SSE event traffic.
func (m *Manager) runInvalPubSubLoop(ctx context.Context, client *redis.Client, prefix string) {
	m.runDedicatedPubSub(ctx, client, []string{invalChannelName(prefix)})
}

// runUserPubSubLoop runs on a separate Redis Pub/Sub connection across the 64 sharded user event channels.
func (m *Manager) runUserPubSubLoop(ctx context.Context, client *redis.Client, prefix string) {
	m.runDedicatedPubSub(ctx, client, allUserShardChannels(prefix))
}

func (m *Manager) runDedicatedPubSub(ctx context.Context, client *redis.Client, channels []string) {
	workCh := make(chan string, pubSubChannelBuf)
	for w := 0; w < pubSubWorkerCount; w++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case payload, ok := <-workCh:
					if !ok {
						return
					}
					var env busEnvelope
					if err := json.Unmarshal([]byte(payload), &env); err != nil || env.Origin == m.nodeID {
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
		}()
	}
	defer close(workCh)

	backoff := 500 * time.Millisecond
	for {
		if ctx.Err() != nil {
			return
		}
		pubsub := client.Subscribe(ctx, channels...)
		ch := pubsub.Channel(redis.WithChannelSize(pubSubChannelBuf))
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
				select {
				case workCh <- msg.Payload:
				default:
					// If workers are momentarily saturated, process inline rather than dropping invalidations.
					var env busEnvelope
					if err := json.Unmarshal([]byte(msg.Payload), &env); err == nil && env.Origin != m.nodeID {
						if env.Kind == "inval" {
							m.dispatchInvalidationLocal(env.Topic, env.Key)
						} else if env.Kind == "user" {
							m.dispatchUserEventLocal(env.UserID, env.Action, env.Payload)
						}
					}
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
