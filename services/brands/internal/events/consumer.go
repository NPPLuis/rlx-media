package events

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// TopicUsers is the auth service's account topic.
const TopicUsers = "auth.users"

// Account event types published by the auth service.
const (
	TypeUserRegistered = "user.registered"
	TypeUserUpdated    = "user.updated"
	TypeUserDeleted    = "user.deleted"
)

const consumerGroup = "brands"

// ErrMalformed marks an event that can never be applied. The consumer logs
// and skips it instead of retrying forever.
var ErrMalformed = errors.New("malformed event")

// Incoming is a consumed event with its data still encoded.
type Incoming struct {
	ID         uuid.UUID       `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

// UserData is the account snapshot of user.registered and user.updated.
type UserData struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserDeletedData is the data of user.deleted.
type UserDeletedData struct {
	ID uuid.UUID `json:"id"`
}

// Handler applies one event. It must ignore an event ID it already applied.
type Handler interface {
	HandleUserEvent(ctx context.Context, event Incoming) error
}

// Consumer reads the auth account events. An offset is committed only after
// the handler applied the event, so a crash repeats an event instead of
// losing it.
type Consumer struct {
	reader  *kafka.Reader
	handler Handler
}

// NewConsumer reads TopicUsers from its first offset, as the consumer group
// "brands".
func NewConsumer(brokers []string, handler Handler) *Consumer {
	return &Consumer{
		handler: handler,
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:     brokers,
			GroupID:     consumerGroup,
			Topic:       TopicUsers,
			StartOffset: kafka.FirstOffset,
			MaxWait:     time.Second,
			// The reader retries on its own while the topic does not exist
			// yet; these logs say why nothing arrives.
			ErrorLogger: kafka.LoggerFunc(func(msg string, args ...any) {
				slog.Debug("kafka reader", "message", msg, "args", args)
			}),
		}),
	}
}

// Run consumes until the context ends.
func (c *Consumer) Run(ctx context.Context) {
	defer c.reader.Close()
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("could not fetch an account event, will retry", "error", err)
			if !sleep(ctx, 5*time.Second) {
				return
			}
			continue
		}
		if !c.apply(ctx, msg) {
			return
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil && ctx.Err() == nil {
			// The event will be delivered again and skipped as processed.
			slog.Warn("could not commit an account event offset", "error", err)
		}
	}
}

// apply hands the message to the handler, retrying with backoff until it
// succeeds. It returns false when the context ended first.
func (c *Consumer) apply(ctx context.Context, msg kafka.Message) bool {
	var event Incoming
	if err := json.Unmarshal(msg.Value, &event); err != nil || event.ID == uuid.Nil {
		slog.Error("skipped an account event that is not a valid envelope", "offset", msg.Offset, "partition", msg.Partition)
		return true
	}
	backoff := time.Second
	for {
		err := c.handler.HandleUserEvent(ctx, event)
		if err == nil {
			return true
		}
		if errors.Is(err, ErrMalformed) {
			slog.Error("skipped a malformed account event", "id", event.ID, "type", event.Type, "error", err)
			return true
		}
		if ctx.Err() != nil {
			return false
		}
		slog.Warn("could not apply an account event, will retry", "id", event.ID, "type", event.Type, "error", err)
		if !sleep(ctx, backoff) {
			return false
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
