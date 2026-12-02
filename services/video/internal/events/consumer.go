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

// TopicBrands is the brands service's topic.
const TopicBrands = "brands.brands"

// Brand event types this service applies. The others are skipped.
const (
	TypeBrandCreated        = "brand.created"
	TypeBrandDeleted        = "brand.deleted"
	TypeCollaboratorAdded   = "brand.collaborator_added"
	TypeCollaboratorUpdated = "brand.collaborator_updated"
	TypeCollaboratorRemoved = "brand.collaborator_removed"
	TypeResourceAdded       = "brand.resource_added"
	TypeResourceUpdated     = "brand.resource_updated"
	TypeResourceRemoved     = "brand.resource_removed"
)

// Consumer groups of the service. Each reads every brand event from the
// start and records the events it handled on its own.
const (
	// GroupMembers keeps the brand memberships.
	GroupMembers = "video"
	// GroupMedia keeps the copy of the brands' media files.
	GroupMedia = "video-media"
)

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

// BrandData is the part of the brand.created snapshot this service needs.
type BrandData struct {
	BrandID uuid.UUID `json:"brand_id"`
	OwnerID uuid.UUID `json:"owner_id"`
}

// BrandDeletedData is the data of brand.deleted.
type BrandDeletedData struct {
	BrandID uuid.UUID `json:"brand_id"`
}

// CollaboratorData is the data of the brand.collaborator_* events.
type CollaboratorData struct {
	BrandID uuid.UUID `json:"brand_id"`
	UserID  uuid.UUID `json:"user_id"`
	Role    string    `json:"role"`
}

// ResourceData is the data of brand.resource_added and
// brand.resource_updated: the file after the change, with what FFprobe found
// in it (nil when not probed).
type ResourceData struct {
	BrandID      uuid.UUID `json:"brand_id"`
	ResourceID   uuid.UUID `json:"resource_id"`
	Name         string    `json:"name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	DurationMS   *int64    `json:"duration_ms"`
	Width        *int      `json:"width"`
	Height       *int      `json:"height"`
	HasVideo     *bool     `json:"has_video"`
	HasAudio     *bool     `json:"has_audio"`
	HasThumbnail bool      `json:"has_thumbnail"`
}

// ResourceRemovedData is the data of brand.resource_removed.
type ResourceRemovedData struct {
	BrandID    uuid.UUID `json:"brand_id"`
	ResourceID uuid.UUID `json:"resource_id"`
}

// Handler applies one event. It must ignore an event ID it already applied.
type Handler interface {
	HandleBrandEvent(ctx context.Context, event Incoming) error
}

// Consumer reads the brand events. An offset is committed only after
// the handler applied the event, so a crash repeats an event instead of
// losing it.
type Consumer struct {
	group   string
	reader  *kafka.Reader
	handler Handler
}

// NewConsumer reads TopicBrands from its first offset, as the consumer group
// group.
func NewConsumer(brokers []string, group string, handler Handler) *Consumer {
	return &Consumer{
		group:   group,
		handler: handler,
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:     brokers,
			GroupID:     group,
			Topic:       TopicBrands,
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
			slog.Warn("could not fetch a brand event, will retry", "group", c.group, "error", err)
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
			slog.Warn("could not commit a brand event offset", "group", c.group, "error", err)
		}
	}
}

// apply hands the message to the handler, retrying with backoff until it
// succeeds. It returns false when the context ended first.
func (c *Consumer) apply(ctx context.Context, msg kafka.Message) bool {
	var event Incoming
	if err := json.Unmarshal(msg.Value, &event); err != nil || event.ID == uuid.Nil {
		slog.Error("skipped a brand event that is not a valid envelope", "offset", msg.Offset, "partition", msg.Partition, "group", c.group)
		return true
	}
	backoff := time.Second
	for {
		err := c.handler.HandleBrandEvent(ctx, event)
		if err == nil {
			return true
		}
		if errors.Is(err, ErrMalformed) {
			slog.Error("skipped a malformed brand event", "id", event.ID, "type", event.Type, "group", c.group, "error", err)
			return true
		}
		if ctx.Err() != nil {
			return false
		}
		slog.Warn("could not apply a brand event, will retry", "id", event.ID, "type", event.Type, "group", c.group, "error", err)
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
