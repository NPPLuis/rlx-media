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

const consumerGroup = "gallery"

// Handler applies one event from topic. It must ignore an event ID it
// already applied.
type Handler interface {
	HandleEvent(ctx context.Context, topic string, event Incoming) error
}

// Consumer reads the account, brand and design events. An offset is
// committed only after the handler applied the event, so a crash repeats an
// event instead of losing it.
type Consumer struct {
	reader  *kafka.Reader
	handler Handler
}

// NewConsumer reads ConsumedTopics from their first offset, as the consumer
// group "gallery". Messages of one partition arrive in order, so the events
// of one account, brand or design are applied in the order they happened.
func NewConsumer(brokers []string, handler Handler) *Consumer {
	return &Consumer{
		handler: handler,
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:     brokers,
			GroupID:     consumerGroup,
			GroupTopics: ConsumedTopics,
			StartOffset: kafka.FirstOffset,
			MaxWait:     time.Second,
			// The reader retries on its own while a topic does not exist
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
			slog.Warn("could not fetch an event, will retry", "error", err)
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
			slog.Warn("could not commit an event offset", "topic", msg.Topic, "error", err)
		}
	}
}

// apply hands the message to the handler, retrying with backoff until it
// succeeds. It returns false when the context ended first.
func (c *Consumer) apply(ctx context.Context, msg kafka.Message) bool {
	var event Incoming
	if err := json.Unmarshal(msg.Value, &event); err != nil || event.ID == uuid.Nil {
		slog.Error("skipped an event that is not a valid envelope", "topic", msg.Topic, "offset", msg.Offset, "partition", msg.Partition)
		return true
	}
	backoff := time.Second
	for {
		err := c.handler.HandleEvent(ctx, msg.Topic, event)
		if err == nil {
			return true
		}
		if errors.Is(err, ErrMalformed) {
			slog.Error("skipped a malformed event", "topic", msg.Topic, "id", event.ID, "type", event.Type, "error", err)
			return true
		}
		if ctx.Err() != nil {
			return false
		}
		slog.Warn("could not apply an event, will retry", "topic", msg.Topic, "id", event.ID, "type", event.Type, "error", err)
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
