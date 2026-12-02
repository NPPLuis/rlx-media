package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
)

func audioFile(brandID, id uuid.UUID, name string, durationMS int64) events.ResourceData {
	return events.ResourceData{
		BrandID: brandID, ResourceID: id, Name: name, ContentType: "audio/mpeg", SizeBytes: 1 << 20,
		DurationMS: &durationMS, HasVideo: ptr(false), HasAudio: ptr(true),
	}
}

func imageFile(brandID, id uuid.UUID, name string) events.ResourceData {
	return events.ResourceData{
		BrandID: brandID, ResourceID: id, Name: name, ContentType: "image/png", SizeBytes: 40 << 10,
		Width: ptr(512), Height: ptr(512),
	}
}

func (f *fixture) listMedia(t *testing.T, c Caller, brandID uuid.UUID, filter repositories.MediaFilter) ([]string, int64) {
	t.Helper()
	if filter.PerPage == 0 {
		filter.Page = repositories.Page{Page: 1, PerPage: 20}
	}
	if filter.Sort == "" {
		filter.Sort = "name"
	}
	list, total, err := f.library.List(context.Background(), c, brandID, filter)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(list))
	for i, m := range list {
		names[i] = m.Name
	}
	return names, total
}

func TestMediaSync(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ana := caller()
	b := f.brand(t, ana, nil)
	other := f.brand(t, ana, nil)

	roast, song, logo, doc, vector, old := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	f.addMedia(t, video(b, roast, "roast.mp4", 12000))
	f.addMedia(t, audioFile(b, song, "theme.mp3", 30000))
	f.addMedia(t, imageFile(b, logo, "logo.png"))
	f.addMedia(t, events.ResourceData{BrandID: b, ResourceID: doc, Name: "brief.pdf", ContentType: "application/pdf", SizeBytes: 900})
	f.addMedia(t, events.ResourceData{BrandID: b, ResourceID: vector, Name: "mark.svg", ContentType: "image/svg+xml", SizeBytes: 900})
	f.addMedia(t, events.ResourceData{BrandID: b, ResourceID: old, Name: "before probing.mp4", ContentType: "video/mp4", SizeBytes: 900})
	f.addMedia(t, video(other, uuid.New(), "elsewhere.mp4", 5000))

	found, err := f.store.Media.FindForBrand(ctx, b, []uuid.UUID{roast, song, logo, doc, vector, old})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 4 || found[doc].Name != "" || found[vector].Name != "" {
		t.Fatalf("stored media = %v; documents and SVG must be left out", found)
	}
	if m := found[roast]; m.Kind != models.MediaVideo || *m.DurationMS != 12000 || *m.Width != 1920 || !*m.HasAudio || !m.HasThumbnail || m.SizeBytes != 2<<20 {
		t.Fatalf("roast = %+v", m)
	}

	// The list holds only what a timeline can use, and only of this brand.
	if names, total := f.listMedia(t, ana, b, repositories.MediaFilter{}); total != 3 || !slices.Equal(names, []string{"logo.png", "roast.mp4", "theme.mp3"}) {
		t.Fatalf("list = %v (%d)", names, total)
	}

	// A rename arrives as brand.resource_updated and keeps when it was added.
	addedAt := found[roast].AddedAt
	renamed := video(b, roast, "roast, final.mp4", 12000)
	f.applyMedia(t, brandEvent(t, events.TypeResourceUpdated, renamed))
	m, _ := f.store.Media.FindForBrand(ctx, b, []uuid.UUID{roast})
	if m[roast].Name != "roast, final.mp4" || !m[roast].AddedAt.Equal(addedAt) {
		t.Fatalf("after rename: %+v (added %v)", m[roast], addedAt)
	}

	// A removed file is gone, and a redelivered add does not bring it back.
	added := brandEvent(t, events.TypeResourceAdded, imageFile(b, uuid.New(), "badge.png"))
	var addedData events.ResourceData
	_ = json.Unmarshal(added.Data, &addedData)
	f.applyMedia(t, added, brandEvent(t, events.TypeResourceRemoved, events.ResourceRemovedData{BrandID: b, ResourceID: addedData.ResourceID}), added)
	if m, _ := f.store.Media.FindForBrand(ctx, b, []uuid.UUID{addedData.ResourceID}); len(m) != 0 {
		t.Fatalf("a redelivered add restored a removed file: %v", m)
	}

	// The membership consumer group recorded nothing, so it handles the same
	// event IDs on its own.
	if fresh, err := f.store.Processed.Record(ctx, events.GroupMembers, added.ID, time.Now().UTC()); err != nil || !fresh {
		t.Fatalf("the media group's record leaked into the members group: %v, %v", fresh, err)
	}

	// Deleting the brand removes its files and leaves the other brand's.
	f.applyMedia(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: b}))
	if m, _ := f.store.Media.FindForBrand(ctx, b, []uuid.UUID{roast, song, logo, old}); len(m) != 0 {
		t.Fatalf("media of a deleted brand survived: %v", m)
	}
	if _, total := f.listMedia(t, ana, other, repositories.MediaFilter{}); total != 1 {
		t.Fatalf("other brand's media = %d", total)
	}

	t.Run("malformed events are rejected and not recorded", func(t *testing.T) {
		for _, e := range []events.Incoming{
			brandEvent(t, events.TypeResourceAdded, map[string]any{"brand_id": b}),
			brandEvent(t, events.TypeResourceAdded, events.ResourceData{BrandID: b, ResourceID: uuid.New(), ContentType: "video/mp4", SizeBytes: -1}),
			brandEvent(t, events.TypeResourceUpdated, events.ResourceData{BrandID: b, ResourceID: uuid.New(), ContentType: "image/png", Width: ptr(0)}),
			brandEvent(t, events.TypeResourceRemoved, map[string]any{"brand_id": b}),
			brandEvent(t, events.TypeBrandDeleted, map[string]any{}),
		} {
			if err := f.media.HandleBrandEvent(ctx, e); !errors.Is(err, events.ErrMalformed) {
				t.Fatalf("%s: err = %v, want ErrMalformed", e.Type, err)
			}
			if fresh, err := f.store.Processed.Record(ctx, events.GroupMedia, e.ID, time.Now().UTC()); err != nil || !fresh {
				t.Fatalf("%s was recorded as processed (%v)", e.Type, err)
			}
		}
	})
}

// applyMedia hands events to the media consumer.
func (f *fixture) applyMedia(t *testing.T, evs ...events.Incoming) {
	t.Helper()
	for _, e := range evs {
		if err := f.media.HandleBrandEvent(context.Background(), e); err != nil {
			t.Fatalf("apply %s: %v", e.Type, err)
		}
	}
}

func TestListMedia(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ana, vic := caller(), caller()
	b := f.brand(t, ana, map[Caller]string{vic: models.RoleViewer})
	f.addMedia(t, video(b, uuid.New(), "Roast reel.mp4", 12000))
	f.addMedia(t, video(b, uuid.New(), "Pour over.mov", 45000))
	f.addMedia(t, audioFile(b, uuid.New(), "Theme 50%.mp3", 30000))
	f.addMedia(t, imageFile(b, uuid.New(), "Logo.png"))

	tests := []struct {
		name   string
		filter repositories.MediaFilter
		want   []string
		total  int64
	}{
		{"by name", repositories.MediaFilter{}, []string{"Logo.png", "Pour over.mov", "Roast reel.mp4", "Theme 50%.mp3"}, 4},
		{"videos", repositories.MediaFilter{Kind: models.MediaVideo}, []string{"Pour over.mov", "Roast reel.mp4"}, 2},
		{"images", repositories.MediaFilter{Kind: models.MediaImage}, []string{"Logo.png"}, 1},
		{"search", repositories.MediaFilter{Query: "ROAST"}, []string{"Roast reel.mp4"}, 1},
		{"search matches a percent sign literally", repositories.MediaFilter{Query: "50%"}, []string{"Theme 50%.mp3"}, 1},
		{"longest first, images last", repositories.MediaFilter{Sort: "-duration"}, []string{"Pour over.mov", "Theme 50%.mp3", "Roast reel.mp4", "Logo.png"}, 4},
		{"largest first", repositories.MediaFilter{Sort: "-size_bytes", Kind: models.MediaAudio}, []string{"Theme 50%.mp3"}, 1},
		{"second page", repositories.MediaFilter{Sort: "name", Page: repositories.Page{Page: 2, PerPage: 3}}, []string{"Theme 50%.mp3"}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names, total := f.listMedia(t, vic, b, tt.filter)
			if total != tt.total || !slices.Equal(names, tt.want) {
				t.Fatalf("list = %v (%d), want %v (%d)", names, total, tt.want, tt.total)
			}
		})
	}

	_, _, err := f.library.List(ctx, caller(), b, repositories.MediaFilter{Sort: "name", Page: repositories.Page{Page: 1, PerPage: 20}})
	wantErr(t, err, ErrBrandNotFound)
	if _, total := f.listMedia(t, Caller{ID: uuid.New(), Admin: true}, b, repositories.MediaFilter{}); total != 4 {
		t.Fatalf("admin sees %d files", total)
	}
}

func TestTimelineChecksMedia(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ana := caller()
	b := f.brand(t, ana, nil)
	other := f.brand(t, ana, nil)
	f.addMedia(t, video(b, sampleClip, "roast.mp4", 10000))
	foreign := uuid.New()
	f.addMedia(t, video(other, foreign, "elsewhere.mp4", 10000))

	invalid := func(t *testing.T, err error, path, message string) {
		t.Helper()
		var de *DocumentError
		if !errors.As(err, &de) || de.Fields[path] != message {
			t.Fatalf("err = %v, want %s: %s", err, path, message)
		}
	}
	const clipPath = "document.tracks[0].items[0]"

	// A clip longer than its file is refused on create.
	_, err := f.projects.Create(ctx, ana, b, ProjectInput{Name: "Too long", Width: 1920, Height: 1080, Document: json.RawMessage(timelineOf(10001))})
	invalid(t, err, clipPath+".end", "goes past the end of the file: offset plus length must be at most 10000")

	// So is a file of another brand.
	foreignDoc := json.RawMessage(`{"tracks":[{"id":"main","kind":"video","name":"Main","items":[{"id":"a","type":"clip","resource_id":"` + foreign.String() + `","media":"video","start":0,"end":1000}]}]}`)
	_, err = f.projects.Create(ctx, ana, b, ProjectInput{Name: "Borrowed", Width: 1920, Height: 1080, Document: foreignDoc})
	invalid(t, err, clipPath+".resource_id", "must be a video, audio or image file of the brand's media library")
	f.wantEvents(t)

	p, err := f.projects.Create(ctx, ana, b, ProjectInput{Name: "Reel", Width: 1920, Height: 1080, Document: json.RawMessage(timelineOf(10000))})
	if err != nil {
		t.Fatal(err)
	}
	f.drain(t)

	// The file is deleted from the library. Saving the same timeline again,
	// or renaming the project, still works.
	f.applyMedia(t, brandEvent(t, events.TypeResourceRemoved, events.ResourceRemovedData{BrandID: b, ResourceID: sampleClip}))
	same := json.RawMessage(timelineOf(10000))
	name := "Reel, final"
	got, err := f.projects.Update(ctx, ana, p.ID, ProjectUpdate{Version: 1, Name: &name, Document: &same})
	if err != nil || got.Version != 2 || got.Name != name {
		t.Fatalf("rename with an unchanged timeline: %+v, %v", got, err)
	}

	// A changed timeline must not use the deleted file.
	shorter := json.RawMessage(timelineOf(5000))
	_, err = f.projects.Update(ctx, ana, p.ID, ProjectUpdate{Version: 2, Document: &shorter})
	invalid(t, err, clipPath+".resource_id", "must be a video, audio or image file of the brand's media library")
	if stored, _ := f.store.Projects.Find(ctx, p.ID); stored.Version != 2 || stored.Duration != 10000 {
		t.Fatalf("a refused save changed the project: %+v", stored)
	}

	// Uploaded again under the same ID (as a redelivery would), it can be
	// used once more.
	f.addMedia(t, video(b, sampleClip, "roast.mp4", 10000))
	if got, err = f.projects.Update(ctx, ana, p.ID, ProjectUpdate{Version: 2, Document: &shorter}); err != nil || got.Duration != 5000 {
		t.Fatalf("save after the file is back: %+v, %v", got, err)
	}
	f.wantEvents(t, events.TypeProjectUpdated, events.TypeProjectUpdated)
}
