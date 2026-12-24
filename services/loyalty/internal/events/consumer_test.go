package events

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/segmentio/kafka-go"
)

const validEvent = `{"id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","type":"brand.deleted","occurred_at":"2026-11-29T14:02:11Z",` +
	`"data":{"brand_id":"01a226f8-6a08-7c32-a783-403cff4dc1f2"}}`

var errDown = errors.New("the database is away")

// answers is a handler that gives its errors one after the other, and the
// last one from then on.
type answers struct {
	errs  []error
	calls int
	last  Incoming
}

func (a *answers) HandleBrandEvent(_ context.Context, event Incoming) error {
	a.last = event
	a.calls++
	return a.errs[min(a.calls, len(a.errs))-1]
}

func TestApply(t *testing.T) {
	tests := []struct {
		name  string
		value string
		errs  []error
		calls int
		took  time.Duration
	}{
		{"applied", validEvent, []error{nil}, 1, 0},
		{"not JSON", `{`, []error{nil}, 0, 0},
		{"empty", ``, []error{nil}, 0, 0},
		{"without an ID", `{"type":"brand.deleted","data":{}}`, []error{nil}, 0, 0},
		{"can never apply", validEvent, []error{fmt.Errorf("%w: no brand", ErrMalformed)}, 1, 0},
		{"applied on the fourth try", validEvent, []error{errDown, errDown, errDown, nil}, 4, 7 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := &answers{errs: tt.errs}
				ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
				defer cancel()
				start := time.Now()
				if !(&Consumer{handler: h}).apply(ctx, kafka.Message{Value: []byte(tt.value)}) {
					t.Fatal("apply gave up")
				}
				if took := time.Since(start); h.calls != tt.calls || took != tt.took {
					t.Fatalf("%d tries in %s, want %d in %s", h.calls, took, tt.calls, tt.took)
				}
				if h.calls > 0 && (h.last.Type != TypeBrandDeleted || len(h.last.Data) == 0) {
					t.Fatalf("event = %+v", h.last)
				}
			})
		})
	}
}

// An event that keeps failing is tried until the service stops, at most every
// 30 seconds, and is then left for the next start.
func TestApplyUntilStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := &answers{errs: []error{errDown}}
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Second)
		defer cancel()
		if (&Consumer{handler: h}).apply(ctx, kafka.Message{Value: []byte(validEvent)}) {
			t.Fatal("a failed event was taken as applied, so its offset would be committed")
		}
		// After 0, 1, 3, 7, 15, 31, 61 and 91 seconds.
		if h.calls != 8 {
			t.Fatalf("%d tries in 100 seconds, want 8", h.calls)
		}
	})
}
