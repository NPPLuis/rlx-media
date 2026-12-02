package events

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
)

const (
	relayInterval = time.Second
	relayBatch    = 100
)

// Relay publishes outbox rows to Kafka. A row is marked published only after
// the broker acknowledged it, so a crash in between repeats the message
// instead of losing it.
type Relay struct {
	store    *repositories.Store
	writer   *kafka.Writer
	client   *kafka.Client
	hasTopic bool
}

// NewRelay publishes the outbox of store to brokers.
func NewRelay(store *repositories.Store, brokers []string) *Relay {
	return &Relay{
		store:  store,
		client: &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: 10 * time.Second},
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
			BatchTimeout: 10 * time.Millisecond,
		},
	}
}

// Run relays until the context ends.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(relayInterval)
	defer ticker.Stop()
	defer r.writer.Close()

	failing := false
	for {
		for {
			n, err := r.publishBatch(ctx)
			if err != nil {
				if ctx.Err() == nil && !failing {
					slog.Warn("event relay is failing, will keep retrying", "error", err)
				}
				failing = true
				break
			}
			if failing {
				slog.Info("event relay recovered")
				failing = false
			}
			if n < relayBatch {
				break
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// ensureTopic creates the topics with the broker's default partition count
// and replication factor, unless they already exist.
func (r *Relay) ensureTopic(ctx context.Context) error {
	if r.hasTopic {
		return nil
	}
	configs := make([]kafka.TopicConfig, len(Topics))
	for i, topic := range Topics {
		configs[i] = kafka.TopicConfig{Topic: topic, NumPartitions: -1, ReplicationFactor: -1}
	}
	resp, err := r.client.CreateTopics(ctx, &kafka.CreateTopicsRequest{Topics: configs})
	if err != nil {
		return err
	}
	for _, topic := range Topics {
		if err := resp.Errors[topic]; err != nil && !errors.Is(err, kafka.TopicAlreadyExists) {
			return err
		}
	}
	r.hasTopic = true
	return nil
}

func (r *Relay) publishBatch(ctx context.Context) (int, error) {
	if err := r.ensureTopic(ctx); err != nil {
		return 0, err
	}
	published := 0
	err := r.store.Transaction(ctx, func(tx *repositories.Store) error {
		pending, err := tx.Outbox.LockUnpublished(ctx, relayBatch)
		if err != nil || len(pending) == 0 {
			return err
		}

		messages := make([]kafka.Message, len(pending))
		ids := make([]uuid.UUID, len(pending))
		for i, event := range pending {
			ids[i] = event.ID
			messages[i] = kafka.Message{
				Topic: event.Topic,
				Key:   []byte(event.Key),
				Value: event.Payload,
				Headers: []kafka.Header{
					{Key: "event-id", Value: []byte(event.ID.String())},
					{Key: "event-type", Value: []byte(event.Type)},
				},
			}
		}
		if err := r.writer.WriteMessages(ctx, messages...); err != nil {
			return err
		}
		published = len(pending)
		return tx.Outbox.MarkPublished(ctx, ids, time.Now().UTC())
	})
	return published, err
}
