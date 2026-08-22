package notification

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

const redisChannel = "preloved:notifications"

type Broker interface {
	Publish(Item)
	Sync(uuid.UUID)
	Subscribe(uuid.UUID) (<-chan LiveEvent, func())
}

type LiveEvent struct {
	RecipientUserID uuid.UUID `json:"recipient_user_id"`
	Notification    *Item     `json:"notification,omitempty"`
}

// Hub uses bounded subscriber buffers so a suspended browser tab cannot grow
// API memory. Missing live hints are harmless because notification rows remain durable.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[uuid.UUID]map[chan LiveEvent]struct{}
}

func NewHub() *Hub {
	return &Hub{subscribers: make(map[uuid.UUID]map[chan LiveEvent]struct{})}
}

func (h *Hub) Publish(item Item) {
	h.broadcast(LiveEvent{RecipientUserID: item.RecipientUserID, Notification: &item})
}

func (h *Hub) Sync(userID uuid.UUID) {
	h.broadcast(LiveEvent{RecipientUserID: userID})
}

func (h *Hub) broadcast(event LiveEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for subscriber := range h.subscribers[event.RecipientUserID] {
		select {
		case subscriber <- event:
		default:
		}
	}
}

func (h *Hub) Subscribe(userID uuid.UUID) (<-chan LiveEvent, func()) {
	stream := make(chan LiveEvent, 8)
	h.mu.Lock()
	if h.subscribers[userID] == nil {
		h.subscribers[userID] = make(map[chan LiveEvent]struct{})
	}
	h.subscribers[userID][stream] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	return stream, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subscribers[userID], stream)
			if len(h.subscribers[userID]) == 0 {
				delete(h.subscribers, userID)
			}
			close(stream)
			h.mu.Unlock()
		})
	}
}

type RedisBroker struct {
	client *redis.Client
	hub    *Hub
	log    *slog.Logger
	queue  chan LiveEvent
}

func OpenRedisBroker(ctx context.Context, rawURL string, log *slog.Logger) (*RedisBroker, error) {
	options, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}
	// The local and managed Redis targets do not use Redis Enterprise moving-endpoint
	// notifications; disabling the auto handshake avoids an unsupported command per connection.
	options.MaintNotificationsConfig = &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}
	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	broker := &RedisBroker{client: client, hub: NewHub(), log: log, queue: make(chan LiveEvent, 256)}
	go broker.publish(ctx)
	go broker.consume(ctx)
	return broker, nil
}

func (b *RedisBroker) Close() error { return b.client.Close() }

func (b *RedisBroker) Publish(item Item) {
	b.enqueue(LiveEvent{RecipientUserID: item.RecipientUserID, Notification: &item})
}

func (b *RedisBroker) Sync(userID uuid.UUID) {
	b.enqueue(LiveEvent{RecipientUserID: userID})
}

func (b *RedisBroker) enqueue(event LiveEvent) {
	select {
	case b.queue <- event:
	default:
		b.log.Warn("notification live queue full", slog.String("recipient_user_id", event.RecipientUserID.String()))
	}
}

func (b *RedisBroker) Subscribe(userID uuid.UUID) (<-chan LiveEvent, func()) {
	return b.hub.Subscribe(userID)
}

func (b *RedisBroker) publish(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-b.queue:
			payload, err := json.Marshal(event)
			if err == nil {
				err = b.client.Publish(ctx, redisChannel, payload).Err()
			}
			if err != nil && ctx.Err() == nil {
				b.log.Warn("publish notification hint", slog.Any("error", err))
			}
		}
	}
}

func (b *RedisBroker) consume(ctx context.Context) {
	subscription := b.client.Subscribe(ctx, redisChannel)
	defer func() { _ = subscription.Close() }()
	for message := range subscription.Channel() {
		var event LiveEvent
		if err := json.Unmarshal([]byte(message.Payload), &event); err != nil {
			b.log.Warn("decode notification hint", slog.Any("error", err))
			continue
		}
		b.hub.broadcast(event)
	}
}
