package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

type fixture struct {
	store     *repositories.Store
	templates *TemplateService
	sync      *EventSync
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store := repositories.NewStore(databasetest.Open(t))
	return &fixture{store: store, templates: NewTemplateService(store), sync: NewEventSync(store)}
}

func incoming(t *testing.T, eventType string, data any) events.Incoming {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return events.Incoming{ID: uuid.Must(uuid.NewV7()), Type: eventType, OccurredAt: time.Now().UTC(), Data: raw}
}

func (f *fixture) apply(t *testing.T, topic string, evs ...events.Incoming) {
	t.Helper()
	for _, e := range evs {
		if err := f.sync.HandleEvent(context.Background(), topic, e); err != nil {
			t.Fatalf("apply %s: %v", e.Type, err)
		}
	}
}

// user makes an account known the way the auth events do.
func (f *fixture) user(t *testing.T, name string) Caller {
	t.Helper()
	c := Caller{ID: uuid.Must(uuid.NewV7())}
	f.apply(t, events.TopicUsers, incoming(t, events.TypeUserRegistered, events.UserData{ID: c.ID, Name: name, UpdatedAt: time.Now().UTC()}))
	return c
}

// brand makes a brand known the way the brands events do, with its owner
// and the given collaborators.
func (f *fixture) brand(t *testing.T, name string, owner Caller, members map[Caller]string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	f.apply(t, events.TopicBrands, incoming(t, events.TypeBrandCreated, events.BrandData{
		BrandID: id, Name: name, OwnerID: owner.ID,
		Colors: models.Colors{{Name: "Roast", Hex: "#6b3e26"}}, UpdatedAt: time.Now().UTC(),
	}))
	for c, role := range members {
		f.apply(t, events.TopicBrands, incoming(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: id, UserID: c.ID, Role: role}))
	}
	return id
}

// design makes a design known the way the designs events do.
func (f *fixture) design(t *testing.T, brandID uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	f.apply(t, events.TopicDesigns, incoming(t, events.TypeDesignCreated, events.DesignData{ID: id, BrandID: brandID, CreatedBy: uuid.New()}))
	return id
}

func publishInput(designID uuid.UUID, title, category string, tags ...string) PublishInput {
	return PublishInput{
		DesignID: designID, Title: title, Category: category, Tags: tags,
		Width: 1080, Height: 1080, Document: json.RawMessage(`{"background":"#ffffff","nodes":[]}`),
	}
}

func (f *fixture) publish(t *testing.T, caller Caller, in PublishInput) *TemplateView {
	t.Helper()
	v, err := f.templates.Publish(context.Background(), caller, in)
	if err != nil {
		t.Fatalf("publish %s: %v", in.Title, err)
	}
	return v
}

// drain returns the unpublished events, oldest first, and marks them
// published, so the next call sees only what happened in between.
func (f *fixture) drain(t *testing.T) []models.OutboxEvent {
	t.Helper()
	ctx := context.Background()
	var out []models.OutboxEvent
	err := f.store.Transaction(ctx, func(tx *repositories.Store) error {
		var err error
		if out, err = tx.Outbox.LockUnpublished(ctx, 1000); err != nil || len(out) == 0 {
			return err
		}
		ids := make([]uuid.UUID, len(out))
		for i, e := range out {
			ids[i] = e.ID
		}
		return tx.Outbox.MarkPublished(ctx, ids, time.Now().UTC())
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *fixture) wantEvents(t *testing.T, want ...string) []models.OutboxEvent {
	t.Helper()
	got := f.drain(t)
	types := make([]string, len(got))
	for i, e := range got {
		types[i] = e.Type
	}
	if !slices.Equal(types, want) {
		t.Fatalf("events = %v, want %v", types, want)
	}
	return got
}

func payload[T any](t *testing.T, e models.OutboxEvent) T {
	t.Helper()
	var env struct {
		ID   uuid.UUID `json:"id"`
		Type string    `json:"type"`
		Data T         `json:"data"`
	}
	if err := json.Unmarshal(e.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.ID != e.ID || env.Type != e.Type || e.Topic != events.TopicTemplates {
		t.Fatalf("envelope %s/%s does not match the row %s/%s/%s", env.ID, env.Type, e.ID, e.Type, e.Topic)
	}
	return env.Data
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func firstPage(sort string) repositories.TemplateFilter {
	return repositories.TemplateFilter{Sort: sort, Page: repositories.Page{Page: 1, PerPage: 20}}
}

func titles(views []TemplateView) []string {
	out := make([]string, len(views))
	for i, v := range views {
		out[i] = v.Title
	}
	return out
}

func TestPublish(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena, tom := f.user(t, "Sara Lindqvist"), f.user(t, "Elena Radu"), f.user(t, "Tom Becker")
	b := f.brand(t, "Northwind Coffee", sara, map[Caller]string{elena: models.RoleEditor, tom: models.RoleViewer})
	d := f.design(t, b)
	f.drain(t)

	in := publishInput(d, "  Autumn roast post ", "post", "Coffee", "autumn", "coffee", " Warm  tones ")
	in.Description = " A square post. "
	v := f.publish(t, elena, in)
	if v.Title != "Autumn roast post" || v.Description != "A square post." || v.AuthorID != elena.ID || v.BrandID != b ||
		v.DesignID == nil || *v.DesignID != d || v.Type != models.TypeDesign || v.Width != 1080 {
		t.Fatalf("template = %+v", v.Template)
	}
	if !slices.Equal(v.Tags, []string{"autumn", "coffee", "warm tones"}) {
		t.Fatalf("tags = %v", v.Tags)
	}
	if v.Brand == nil || v.Brand.Name != "Northwind Coffee" || len(v.Brand.Colors) != 1 || v.Author == nil || v.Author.Name != "Elena Radu" {
		t.Fatalf("brand %+v author %+v", v.Brand, v.Author)
	}
	if !v.CanEdit || v.Liked {
		t.Fatalf("can edit %v liked %v", v.CanEdit, v.Liked)
	}
	evs := f.wantEvents(t, events.TypeTemplatePublished)
	if data := payload[events.TemplateData](t, evs[0]); data.ID != v.ID || data.Title != v.Title || len(data.Tags) != 3 || evs[0].Key != v.ID.String() {
		t.Fatalf("template.published = %+v", data)
	}

	_, err := f.templates.Publish(ctx, sara, publishInput(d, "Again", "post"))
	wantErr(t, err, ErrAlreadyPublished)
	_, err = f.templates.Publish(ctx, tom, publishInput(f.design(t, b), "Viewer", "post"))
	wantErr(t, err, ErrPublishForbidden)
	outsider := f.user(t, "Ioana Stan")
	_, err = f.templates.Publish(ctx, outsider, publishInput(f.design(t, b), "Outsider", "post"))
	wantErr(t, err, ErrDesignNotFound)
	_, err = f.templates.Publish(ctx, sara, publishInput(uuid.New(), "Unknown", "post"))
	wantErr(t, err, ErrDesignNotFound)
	admin := Caller{ID: uuid.New(), Admin: true}
	f.publish(t, admin, publishInput(f.design(t, b), "By an admin", "story"))
	f.wantEvents(t, events.TypeTemplatePublished)

	// Whoever may open the design finds what it was published as.
	got, err := f.templates.PublishedFrom(ctx, tom, d)
	if err != nil || got.ID != v.ID || got.CanEdit {
		t.Fatalf("published from = %+v, %v", got, err)
	}
	_, err = f.templates.PublishedFrom(ctx, outsider, d)
	wantErr(t, err, ErrDesignNotFound)
	_, err = f.templates.PublishedFrom(ctx, sara, f.design(t, b))
	wantErr(t, err, ErrTemplateNotFound)
}

func TestGetTemplatePerCaller(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena, tom := f.user(t, "Sara"), f.user(t, "Elena"), f.user(t, "Tom")
	b := f.brand(t, "Northwind Coffee", sara, map[Caller]string{elena: models.RoleEditor, tom: models.RoleViewer})
	v := f.publish(t, sara, publishInput(f.design(t, b), "Autumn post", "post"))
	stranger := f.user(t, "Ioana")

	tests := []struct {
		name    string
		caller  Caller
		canEdit bool
	}{
		{"visitor", Visitor, false},
		{"stranger", stranger, false},
		{"viewer of the brand", tom, false},
		{"editor of the brand", elena, true},
		{"author", sara, true},
		{"administrator", Caller{ID: uuid.New(), Admin: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := f.templates.Get(ctx, tt.caller, v.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.CanEdit != tt.canEdit || len(got.Document) == 0 {
				t.Fatalf("can edit = %v, document %s", got.CanEdit, got.Document)
			}
		})
	}
	_, err := f.templates.Get(ctx, Visitor, uuid.New())
	wantErr(t, err, ErrTemplateNotFound)
}

func TestListTemplates(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, mihai := f.user(t, "Sara"), f.user(t, "Mihai")
	north := f.brand(t, "Northwind Coffee", sara, nil)
	lumen := f.brand(t, "Lumen Cycling", mihai, nil)
	a := f.publish(t, sara, publishInput(f.design(t, north), "Autumn roast", "post", "coffee", "autumn"))
	b := f.publish(t, sara, publishInput(f.design(t, north), "Barista story", "story", "coffee"))
	c := f.publish(t, mihai, publishInput(f.design(t, lumen), "Commute 100% banner", "banner", "cycling"))
	for _, liker := range []Caller{sara, mihai, f.user(t, "Elena")} {
		if _, err := f.templates.Like(ctx, liker, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.templates.Like(ctx, sara, b.ID); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		filter repositories.TemplateFilter
		want   []string
	}{
		{"newest first", firstPage("-published_at"), []string{c.Title, b.Title, a.Title}},
		{"oldest first", firstPage("published_at"), []string{a.Title, b.Title, c.Title}},
		{"by title", firstPage("title"), []string{a.Title, b.Title, c.Title}},
		{"most liked", firstPage("-likes"), []string{c.Title, b.Title, a.Title}},
		{"least liked", firstPage("likes"), []string{a.Title, b.Title, c.Title}},
		{"brand", func() repositories.TemplateFilter { f := firstPage("title"); f.BrandID = north; return f }(), []string{a.Title, b.Title}},
		{"author", func() repositories.TemplateFilter { f := firstPage("title"); f.AuthorID = mihai.ID; return f }(), []string{c.Title}},
		{"category", func() repositories.TemplateFilter { f := firstPage("title"); f.Category = "story"; return f }(), []string{b.Title}},
		{"type", func() repositories.TemplateFilter { f := firstPage("title"); f.Type = models.TypeDesign; return f }(), []string{a.Title, b.Title, c.Title}},
		{"tag", func() repositories.TemplateFilter { f := firstPage("title"); f.Tag = "coffee"; return f }(), []string{a.Title, b.Title}},
		{"search in title", func() repositories.TemplateFilter { f := firstPage("title"); f.Query = "roast"; return f }(), []string{a.Title}},
		{"search matches a tag", func() repositories.TemplateFilter { f := firstPage("title"); f.Query = "Cycling"; return f }(), []string{c.Title}},
		{"percent is literal", func() repositories.TemplateFilter { f := firstPage("title"); f.Query = "%"; return f }(), []string{c.Title}},
		{"second page", repositories.TemplateFilter{Sort: "title", Page: repositories.Page{Page: 2, PerPage: 2}}, []string{c.Title}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total, err := f.templates.List(ctx, sara, tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(titles(got), tt.want) {
				t.Fatalf("titles = %v, want %v", titles(got), tt.want)
			}
			if tt.filter.Page.Page == 1 && total != int64(len(tt.want)) {
				t.Fatalf("total = %d, want %d", total, len(tt.want))
			}
			for _, v := range got {
				if len(v.Document) != 0 {
					t.Fatal("a listing carries the document")
				}
			}
		})
	}

	got, _, err := f.templates.List(ctx, sara, firstPage("-likes"))
	if err != nil {
		t.Fatal(err)
	}
	if !got[0].Liked || !got[1].Liked || got[2].Liked || got[0].LikesCount != 3 || !got[1].CanEdit || got[0].CanEdit {
		t.Fatalf("caller state: %+v", got)
	}
	if !slices.Equal(got[2].Tags, []string{"autumn", "coffee"}) || got[0].Brand.Name != "Lumen Cycling" {
		t.Fatalf("tags %v brand %+v", got[2].Tags, got[0].Brand)
	}

	cats, err := f.templates.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != len(models.Categories) || cats[0] != (CategoryCount{"post", 1}) || cats[1] != (CategoryCount{"story", 1}) || cats[3].Count != 0 {
		t.Fatalf("categories = %v", cats)
	}
	tags, total, err := f.templates.Tags(ctx, repositories.TagFilter{Sort: "-count", Page: repositories.Page{Page: 1, PerPage: 2}})
	if err != nil || total != 3 || len(tags) != 2 || tags[0] != (repositories.TagCount{Tag: "coffee", Count: 2}) || tags[1].Tag != "autumn" {
		t.Fatalf("tags = %v, total %d, %v", tags, total, err)
	}
	tags, total, err = f.templates.Tags(ctx, repositories.TagFilter{Prefix: "cy", Sort: "name", Page: repositories.Page{Page: 1, PerPage: 10}})
	if err != nil || total != 1 || len(tags) != 1 || tags[0].Tag != "cycling" {
		t.Fatalf("tags with prefix = %v, total %d, %v", tags, total, err)
	}
}

func TestUpdateAndDeleteTemplate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena, tom, stranger := f.user(t, "Sara"), f.user(t, "Elena"), f.user(t, "Tom"), f.user(t, "Ioana")
	b := f.brand(t, "Northwind Coffee", sara, map[Caller]string{elena: models.RoleEditor, tom: models.RoleViewer})
	v := f.publish(t, sara, publishInput(f.design(t, b), "Autumn post", "post", "coffee"))
	f.drain(t)

	title, category := "Winter post", "banner"
	tags := []string{"Winter", "coffee"}
	got, err := f.templates.Update(ctx, elena, v.ID, TemplateUpdate{Title: &title, Category: &category, Tags: &tags})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != title || got.Category != category || !slices.Equal(got.Tags, []string{"coffee", "winter"}) || !got.UpdatedAt.After(v.UpdatedAt) {
		t.Fatalf("updated = %+v", got.Template)
	}
	f.wantEvents(t, events.TypeTemplateUpdated)

	// The same values again, and a document that differs only in formatting.
	doc := json.RawMessage(`{ "nodes": [], "background": "#ffffff" }`)
	width, height := 1080, 1080
	if _, err := f.templates.Update(ctx, sara, v.ID, TemplateUpdate{Title: &title, Tags: &tags, Width: &width, Height: &height, Document: &doc}); err != nil {
		t.Fatal(err)
	}
	f.wantEvents(t)

	doc = json.RawMessage(`{"nodes":[{"type":"rect"}]}`)
	height = 1920
	if got, err = f.templates.Update(ctx, sara, v.ID, TemplateUpdate{Width: &width, Height: &height, Document: &doc}); err != nil || got.Height != 1920 {
		t.Fatalf("new content: %+v, %v", got, err)
	}
	f.wantEvents(t, events.TypeTemplateUpdated)

	for _, c := range []Caller{tom, stranger} {
		_, err = f.templates.Update(ctx, c, v.ID, TemplateUpdate{Title: &title})
		wantErr(t, err, ErrForbidden)
		wantErr(t, f.templates.Delete(ctx, c, v.ID), ErrForbidden)
	}
	_, err = f.templates.Update(ctx, sara, uuid.New(), TemplateUpdate{Title: &title})
	wantErr(t, err, ErrTemplateNotFound)

	if _, err := f.templates.Like(ctx, tom, v.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if err := f.templates.Delete(ctx, elena, v.ID); err != nil {
		t.Fatal(err)
	}
	evs := f.wantEvents(t, events.TypeTemplateDeleted)
	if data := payload[events.TemplateData](t, evs[0]); data.ID != v.ID || data.LikesCount != 1 {
		t.Fatalf("template.deleted = %+v", data)
	}
	_, err = f.templates.Get(ctx, sara, v.ID)
	wantErr(t, err, ErrTemplateNotFound)
	wantErr(t, f.templates.Delete(ctx, sara, v.ID), ErrTemplateNotFound)
}

func TestLikes(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena := f.user(t, "Sara"), f.user(t, "Elena")
	v := f.publish(t, sara, publishInput(f.design(t, f.brand(t, "Northwind Coffee", sara, nil)), "Autumn post", "post"))
	f.drain(t)

	steps := []struct {
		caller Caller
		like   bool
		want   LikeState
		events []string
	}{
		{elena, true, LikeState{true, 1}, []string{events.TypeTemplateLiked}},
		{elena, true, LikeState{true, 1}, nil},
		{sara, true, LikeState{true, 2}, []string{events.TypeTemplateLiked}},
		{elena, false, LikeState{false, 1}, []string{events.TypeTemplateUnliked}},
		{elena, false, LikeState{false, 1}, nil},
	}
	for i, s := range steps {
		set := f.templates.Unlike
		if s.like {
			set = f.templates.Like
		}
		got, err := set(ctx, s.caller, v.ID)
		if err != nil || *got != s.want {
			t.Fatalf("step %d: %+v, %v; want %+v", i+1, got, err, s.want)
		}
		evs := f.wantEvents(t, s.events...)
		if len(evs) == 1 {
			if data := payload[events.LikeData](t, evs[0]); data.UserID != s.caller.ID || data.LikesCount != s.want.LikesCount {
				t.Fatalf("step %d: like event %+v", i+1, data)
			}
		}
	}
	_, err := f.templates.Like(ctx, elena, uuid.New())
	wantErr(t, err, ErrTemplateNotFound)
}

func TestDesignEvents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena := f.user(t, "Sara"), f.user(t, "Elena")
	b := f.brand(t, "Northwind Coffee", sara, nil)
	other := f.brand(t, "Lumen Cycling", elena, nil)
	source := f.design(t, b)
	v := f.publish(t, sara, publishInput(source, "Autumn post", "post"))

	// A copy made in another brand, delivered twice, counts once; a second
	// event for the same design does not count again.
	copied := uuid.Must(uuid.NewV7())
	created := incoming(t, events.TypeDesignCreated, events.DesignData{ID: copied, BrandID: other, TemplateID: &v.ID, CreatedBy: elena.ID})
	f.apply(t, events.TopicDesigns, created, created,
		incoming(t, events.TypeDesignUpdated, events.DesignData{ID: copied, BrandID: other, TemplateID: &v.ID, CreatedBy: elena.ID}))
	// A copy of a template that does not exist is ignored.
	missing := uuid.New()
	f.apply(t, events.TopicDesigns, incoming(t, events.TypeDesignCreated, events.DesignData{ID: uuid.New(), BrandID: other, TemplateID: &missing}))
	got, err := f.templates.Get(ctx, sara, v.ID)
	if err != nil || got.CopiesCount != 1 {
		t.Fatalf("copies = %d, %v", got.CopiesCount, err)
	}

	// Deleting the source design keeps the template and forgets the design.
	f.apply(t, events.TopicDesigns, incoming(t, events.TypeDesignDeleted, events.DesignData{ID: source, BrandID: b}))
	if got, err = f.templates.Get(ctx, sara, v.ID); err != nil || got.DesignID != nil {
		t.Fatalf("after the design was deleted: %+v, %v", got, err)
	}
	_, err = f.templates.Publish(ctx, sara, publishInput(source, "Again", "post"))
	wantErr(t, err, ErrDesignNotFound)

	err = f.sync.HandleEvent(ctx, events.TopicDesigns, events.Incoming{ID: uuid.New(), Type: events.TypeDesignCreated, Data: json.RawMessage(`{"brand_id":"x"}`)})
	wantErr(t, err, events.ErrMalformed)
}

func TestBrandEvents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena := f.user(t, "Sara"), f.user(t, "Elena")
	b := f.brand(t, "Northwind Coffee", sara, nil)
	keep := f.brand(t, "Lumen Cycling", elena, nil)
	d := f.design(t, b)

	// Elena joins as an editor, then is removed again.
	join := incoming(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: b, UserID: elena.ID, Role: models.RoleEditor})
	f.apply(t, events.TopicBrands, join)
	v := f.publish(t, elena, publishInput(d, "Autumn post", "post"))
	f.apply(t, events.TopicBrands, incoming(t, events.TypeCollaboratorRemoved, events.CollaboratorData{BrandID: b, UserID: elena.ID, Role: models.RoleEditor}))
	// A redelivered add is ignored, so she stays removed.
	f.apply(t, events.TopicBrands, join)
	_, err := f.templates.Publish(ctx, elena, publishInput(f.design(t, b), "Second", "post"))
	wantErr(t, err, ErrDesignNotFound)
	// As the author she still manages her template.
	if got, err := f.templates.Get(ctx, elena, v.ID); err != nil || !got.CanEdit {
		t.Fatalf("author after leaving: %+v, %v", got, err)
	}

	// A rename shows; an older snapshot arriving late does not undo it.
	later := time.Now().UTC().Add(time.Minute)
	f.apply(t, events.TopicBrands,
		incoming(t, events.TypeBrandUpdated, events.BrandData{BrandID: b, Name: "Northwind Roasters", OwnerID: sara.ID, UpdatedAt: later}),
		incoming(t, events.TypeBrandUpdated, events.BrandData{BrandID: b, Name: "Old name", OwnerID: sara.ID, UpdatedAt: later.Add(-time.Hour)}))
	if got, err := f.templates.Get(ctx, Visitor, v.ID); err != nil || got.Brand == nil || got.Brand.Name != "Northwind Roasters" {
		t.Fatalf("brand after rename: %+v, %v", got.Brand, err)
	}

	kept := f.publish(t, elena, publishInput(f.design(t, keep), "Commute banner", "banner"))
	f.drain(t)
	deleted := incoming(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: b})
	f.apply(t, events.TopicBrands, deleted, deleted)
	evs := f.wantEvents(t, events.TypeTemplateDeleted)
	if data := payload[events.TemplateData](t, evs[0]); data.ID != v.ID {
		t.Fatalf("template.deleted = %+v", data)
	}
	_, err = f.templates.Get(ctx, Visitor, v.ID)
	wantErr(t, err, ErrTemplateNotFound)
	if _, err := f.templates.Get(ctx, Visitor, kept.ID); err != nil {
		t.Fatalf("other brand's template: %v", err)
	}
	if known, err := f.store.Members.BrandKnown(ctx, b); err != nil || known {
		t.Fatalf("deleted brand known = %v, %v", known, err)
	}

	err = f.sync.HandleEvent(ctx, events.TopicBrands, incoming(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: keep, UserID: sara.ID, Role: "boss"}))
	wantErr(t, err, events.ErrMalformed)
}

func TestAccountEvents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	sara, elena := f.user(t, "Sara"), f.user(t, "Elena")
	north := f.brand(t, "Northwind Coffee", sara, map[Caller]string{elena: models.RoleEditor})
	lumen := f.brand(t, "Lumen Cycling", elena, nil)
	saras := f.publish(t, sara, publishInput(f.design(t, north), "Autumn post", "post"))
	elenas := f.publish(t, elena, publishInput(f.design(t, north), "Barista story", "story"))
	elenasOwn := f.publish(t, elena, publishInput(f.design(t, lumen), "Commute banner", "banner"))
	if _, err := f.templates.Like(ctx, elena, saras.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.templates.Like(ctx, elena, elenas.ID); err != nil {
		t.Fatal(err)
	}

	// A profile change shows; a stale one does not.
	later := time.Now().UTC().Add(time.Minute)
	f.apply(t, events.TopicUsers,
		incoming(t, events.TypeUserUpdated, events.UserData{ID: sara.ID, Name: "Sara L.", UpdatedAt: later}),
		incoming(t, events.TypeUserUpdated, events.UserData{ID: sara.ID, Name: "Sara", UpdatedAt: later.Add(-time.Hour)}))
	if got, err := f.templates.Get(ctx, Visitor, saras.ID); err != nil || got.Author == nil || got.Author.Name != "Sara L." {
		t.Fatalf("author after update: %+v, %v", got.Author, err)
	}

	f.drain(t)
	deleted := incoming(t, events.TypeUserDeleted, events.UserDeletedData{ID: elena.ID})
	f.apply(t, events.TopicUsers, deleted, deleted)
	evs := f.wantEvents(t, events.TypeTemplateDeleted, events.TypeTemplateDeleted, events.TypeTemplateUnliked)
	if data := payload[events.LikeData](t, evs[2]); data.TemplateID != saras.ID || data.LikesCount != 0 {
		t.Fatalf("template.unliked = %+v", data)
	}
	for _, id := range []uuid.UUID{elenas.ID, elenasOwn.ID} {
		_, err := f.templates.Get(ctx, Visitor, id)
		wantErr(t, err, ErrTemplateNotFound)
	}
	if got, err := f.templates.Get(ctx, Visitor, saras.ID); err != nil || got.LikesCount != 0 {
		t.Fatalf("Sara's template: %+v, %v", got, err)
	}

	err := f.sync.HandleEvent(ctx, events.TopicUsers, events.Incoming{ID: uuid.New(), Type: events.TypeUserDeleted, Data: json.RawMessage(`{}`)})
	wantErr(t, err, events.ErrMalformed)
}
