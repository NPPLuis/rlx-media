package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/storage"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

type fixture struct {
	store         *repositories.Store
	dir           string
	media         *fakeMedia
	files         *storage.Files
	brands        *BrandService
	resources     *ResourceService
	collaborators *CollaboratorService
	sync          *AccountSync
}

const testUploadLimit = 1 << 10

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store := repositories.NewStore(databasetest.Open(t))
	dir := t.TempDir()
	files, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeMedia{}
	return &fixture{
		store:         store,
		dir:           dir,
		media:         fake,
		files:         files,
		brands:        NewBrandService(store, files, testUploadLimit),
		resources:     NewResourceService(store, files, fake, testUploadLimit),
		collaborators: NewCollaboratorService(store),
		sync:          NewAccountSync(store, files),
	}
}

func userEvent(t *testing.T, eventType string, data any) events.Incoming {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return events.Incoming{ID: id, Type: eventType, OccurredAt: time.Now().UTC(), Data: raw}
}

// account copies an account into the service the way the auth events do.
func (f *fixture) account(t *testing.T, email, name string) Caller {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	event := userEvent(t, events.TypeUserRegistered, events.UserData{ID: id, Email: email, Name: name, UpdatedAt: time.Now().UTC()})
	if err := f.sync.HandleUserEvent(context.Background(), event); err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return Caller{ID: id}
}

func (f *fixture) brand(t *testing.T, owner Caller, name string) *BrandDetail {
	t.Helper()
	b, err := f.brands.Create(context.Background(), owner, name, "", models.Colors{{Name: "Primary", Hex: "#112233"}})
	if err != nil {
		t.Fatalf("create brand %s: %v", name, err)
	}
	return b
}

func (f *fixture) invite(t *testing.T, owner Caller, brandID uuid.UUID, email, role string) {
	t.Helper()
	if _, err := f.collaborators.Add(context.Background(), owner, brandID, email, role); err != nil {
		t.Fatalf("add %s: %v", email, err)
	}
}

func (f *fixture) upload(t *testing.T, caller Caller, brandID uuid.UUID, name, content string) *repositories.ResourceRow {
	t.Helper()
	r, err := f.resources.Upload(context.Background(), caller, brandID, nil, name, strings.NewReader(content))
	if err != nil {
		t.Fatalf("upload %s: %v", name, err)
	}
	return r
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

func types(evs []models.OutboxEvent) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Type
	}
	return out
}

func (f *fixture) wantEvents(t *testing.T, want ...string) []models.OutboxEvent {
	t.Helper()
	got := f.drain(t)
	if !slices.Equal(types(got), want) {
		t.Fatalf("events = %v, want %v", types(got), want)
	}
	return got
}

// eventData decodes the data of an outbox event's envelope into v.
func eventData(t *testing.T, e models.OutboxEvent, v any) {
	t.Helper()
	var env struct {
		ID   uuid.UUID       `json:"id"`
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(e.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.ID != e.ID || env.Type != e.Type {
		t.Fatalf("envelope %s/%s does not match the row %s/%s", env.ID, env.Type, e.ID, e.Type)
	}
	if err := json.Unmarshal(env.Data, v); err != nil {
		t.Fatal(err)
	}
}

// storedFiles lists the files in storage, ignoring temporary uploads.
func (f *fixture) storedFiles(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, e := range entries {
		keys = append(keys, e.Name())
	}
	return keys
}

func (f *fixture) hasFile(key string) bool {
	_, err := os.Stat(filepath.Join(f.dir, key))
	return err == nil
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func TestCreateBrand(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")

	b, err := f.brands.Create(ctx, ana, "  Northwind Coffee ", " Small-batch roaster ", models.Colors{{Name: " Primary ", Hex: "#AABBCC"}})
	if err != nil {
		t.Fatal(err)
	}
	if b.Name != "Northwind Coffee" || b.ShortDescription != "Small-batch roaster" {
		t.Fatalf("name %q, short description %q not trimmed", b.Name, b.ShortDescription)
	}
	if want := (models.Colors{{Name: "Primary", Hex: "#aabbcc"}}); !slices.Equal(b.Colors, want) {
		t.Fatalf("colors = %v, want %v", b.Colors, want)
	}
	if b.Role != models.RoleOwner || b.OwnerID != ana.ID || b.CollaboratorCount != 1 {
		t.Fatalf("role %q, owner %v, collaborators %d", b.Role, b.OwnerID, b.CollaboratorCount)
	}
	if b.Owner == nil || b.Owner.Name != "Ana Pop" {
		t.Fatalf("owner account = %+v", b.Owner)
	}

	evs := f.wantEvents(t, events.TypeBrandCreated)
	if evs[0].Key != b.ID.String() || evs[0].Topic != events.TopicBrands {
		t.Fatalf("event key %q topic %q", evs[0].Key, evs[0].Topic)
	}
	var data events.BrandData
	eventData(t, evs[0], &data)
	if data.BrandID != b.ID || data.OwnerID != ana.ID || data.Name != "Northwind Coffee" || data.HasLogo {
		t.Fatalf("brand.created data = %+v", data)
	}
}

func TestBrandAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := f.account(t, "owner@example.com", "Owner")
	editor := f.account(t, "editor@example.com", "Editor")
	viewer := f.account(t, "viewer@example.com", "Viewer")
	outsider := f.account(t, "outsider@example.com", "Outsider")
	admin := Caller{ID: uuid.New(), Admin: true}
	b := f.brand(t, owner, "Northwind")
	f.invite(t, owner, b.ID, "editor@example.com", models.RoleEditor)
	f.invite(t, owner, b.ID, "viewer@example.com", models.RoleViewer)

	get := func(c Caller) error { _, err := f.brands.Get(ctx, c, b.ID); return err }
	rename := func(c Caller) error {
		name := "Northwind " + c.ID.String()[:4]
		_, err := f.brands.Update(ctx, c, b.ID, BrandUpdate{Name: &name})
		return err
	}
	del := func(c Caller) error { return f.brands.Delete(ctx, c, b.ID) }

	tests := []struct {
		name   string
		caller Caller
		action func(Caller) error
		want   error
	}{
		{"owner reads", owner, get, nil},
		{"viewer reads", viewer, get, nil},
		{"admin reads any brand", admin, get, nil},
		{"outsider cannot see it exists", outsider, get, ErrBrandNotFound},
		{"admin reads a missing brand", admin, func(c Caller) error { _, err := f.brands.Get(ctx, c, uuid.New()); return err }, ErrBrandNotFound},
		{"editor renames", editor, rename, nil},
		{"viewer cannot rename", viewer, rename, ErrForbidden},
		{"outsider cannot rename", outsider, rename, ErrBrandNotFound},
		{"editor cannot delete", editor, del, ErrForbidden},
		{"viewer cannot delete", viewer, del, ErrForbidden},
		{"outsider cannot delete", outsider, del, ErrBrandNotFound},
		{"admin deletes", admin, del, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantErr(t, tt.action(tt.caller), tt.want)
		})
	}
}

func TestUpdateBrand(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	b := f.brand(t, ana, "Northwind")
	f.drain(t)

	same := "Northwind"
	sameColors := models.Colors{{Name: "Primary", Hex: "#112233"}}
	got, err := f.brands.Update(ctx, ana, b.ID, BrandUpdate{Name: &same, Colors: &sameColors})
	if err != nil {
		t.Fatal(err)
	}
	if !got.UpdatedAt.Equal(b.UpdatedAt) {
		t.Fatalf("an unchanged save moved updated_at")
	}
	f.wantEvents(t)

	short := "  Coffee roaster "
	desc := json.RawMessage(`[ {"type": "paragraph", "content": [] } ]`)
	colors := models.Colors{{Name: "Ink", Hex: "#0A0A0A"}}
	got, err = f.brands.Update(ctx, ana, b.ID, BrandUpdate{ShortDescription: &short, Description: &desc, Colors: &colors})
	if err != nil {
		t.Fatal(err)
	}
	if got.ShortDescription != "Coffee roaster" || got.Colors[0].Hex != "#0a0a0a" || got.Name != "Northwind" {
		t.Fatalf("updated brand = %+v", got.Brand)
	}
	var blocks []map[string]any
	if err := json.Unmarshal(got.Description, &blocks); err != nil || len(blocks) != 1 || blocks[0]["type"] != "paragraph" {
		t.Fatalf("description = %s (%v)", got.Description, err)
	}
	if got.UpdatedAt.Before(b.UpdatedAt) {
		t.Fatalf("updated_at went back")
	}
	f.wantEvents(t, events.TypeBrandUpdated)
}

func TestBrandFonts(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	b := f.brand(t, ana, "Northwind")
	other := f.brand(t, ana, "Lumen")
	regular := f.upload(t, ana, b.ID, "Inter-Regular.woff2", "wOF2 regular")
	bold := f.upload(t, ana, b.ID, "Inter-Bold.ttf", "\x00\x01\x00\x00 bold")
	notes := f.upload(t, ana, b.ID, "notes.txt", "hello")
	elsewhere := f.upload(t, ana, other.ID, "Lora.otf", "OTTO lora")
	f.drain(t)

	fonts := models.Fonts{{Name: " Inter ", Weight: 400, ResourceID: regular.ID}, {Name: "Inter", Weight: 700, ResourceID: bold.ID}}
	got, err := f.brands.Update(ctx, ana, b.ID, BrandUpdate{Fonts: &fonts})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Fonts) != 2 || got.Fonts[0].Name != "Inter" || got.FontFiles[bold.ID].ContentType != "font/ttf" {
		t.Fatalf("fonts = %+v, files = %+v", got.Fonts, got.FontFiles)
	}
	f.wantEvents(t, events.TypeBrandUpdated)

	for _, file := range []uuid.UUID{notes.ID, elsewhere.ID, uuid.New()} {
		wrong := models.Fonts{{Name: "Inter", Weight: 400, ResourceID: regular.ID}, {Name: "Other", Weight: 400, ResourceID: file}}
		_, err := f.brands.Update(ctx, ana, b.ID, BrandUpdate{Fonts: &wrong})
		var fontErr *FontFileError
		if !errors.As(err, &fontErr) || fontErr.Index != 1 {
			t.Fatalf("font file %s: err = %v", file, err)
		}
	}

	// Deleting a font's file takes the font off the brand.
	if err := f.resources.Delete(ctx, ana, b.ID, bold.ID); err != nil {
		t.Fatal(err)
	}
	got, err = f.brands.Get(ctx, ana, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Fonts) != 1 || got.Fonts[0].ResourceID != regular.ID {
		t.Fatalf("fonts after deleting a file = %+v", got.Fonts)
	}
}

func TestCollaborators(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	cara := f.account(t, "cara@example.com", "Cara Dima")
	b := f.brand(t, ana, "Northwind")
	f.drain(t)

	row, err := f.collaborators.Add(ctx, ana, b.ID, "  BEN@Example.com ", models.RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	if row.UserID != ben.ID || row.Email != "ben@example.com" || row.Name != "Ben Ionescu" || row.Role != models.RoleViewer {
		t.Fatalf("collaborator = %+v", row)
	}
	f.invite(t, ana, b.ID, "cara@example.com", models.RoleEditor)

	// Failures leave no event behind.
	_, err = f.collaborators.Add(ctx, ana, b.ID, "ben@example.com", models.RoleEditor)
	wantErr(t, err, ErrAlreadyCollaborator)
	_, err = f.collaborators.Add(ctx, ana, b.ID, "nobody@example.com", models.RoleEditor)
	wantErr(t, err, ErrUserNotFound)
	_, err = f.collaborators.Add(ctx, cara, b.ID, "ana@example.com", models.RoleEditor)
	wantErr(t, err, ErrForbidden)
	f.wantEvents(t, events.TypeCollaboratorAdded, events.TypeCollaboratorAdded)

	_, err = f.collaborators.SetRole(ctx, ana, b.ID, ana.ID, models.RoleEditor)
	wantErr(t, err, ErrOwnerImmutable)
	_, err = f.collaborators.SetRole(ctx, cara, b.ID, ben.ID, models.RoleEditor)
	wantErr(t, err, ErrForbidden)
	_, err = f.collaborators.SetRole(ctx, ana, b.ID, uuid.New(), models.RoleEditor)
	wantErr(t, err, ErrCollaboratorNotFound)
	if _, err := f.collaborators.SetRole(ctx, ana, b.ID, ben.ID, models.RoleViewer); err != nil {
		t.Fatal(err)
	}
	f.wantEvents(t) // the same role is no change
	row, err = f.collaborators.SetRole(ctx, ana, b.ID, ben.ID, models.RoleEditor)
	if err != nil || row.Role != models.RoleEditor {
		t.Fatalf("set role: %+v, %v", row, err)
	}
	evs := f.wantEvents(t, events.TypeCollaboratorUpdated)
	var updated events.CollaboratorData
	eventData(t, evs[0], &updated)
	if updated.UserID != ben.ID || updated.Role != models.RoleEditor {
		t.Fatalf("collaborator_updated = %+v", updated)
	}

	rows, total, err := f.collaborators.List(ctx, ben, b.ID, repositories.Page{Page: 1, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(rows) != 2 || rows[0].UserID != ana.ID || rows[1].UserID != ben.ID {
		t.Fatalf("page 1 = %+v (total %d)", rows, total)
	}
	rows, _, err = f.collaborators.List(ctx, ben, b.ID, repositories.Page{Page: 2, PerPage: 2})
	if err != nil || len(rows) != 1 || rows[0].UserID != cara.ID {
		t.Fatalf("page 2 = %+v, %v", rows, err)
	}

	wantErr(t, f.collaborators.Remove(ctx, cara, b.ID, ben.ID), ErrForbidden)
	wantErr(t, f.collaborators.Remove(ctx, ana, b.ID, ana.ID), ErrOwnerImmutable)
	wantErr(t, f.collaborators.Remove(ctx, ana, b.ID, uuid.New()), ErrCollaboratorNotFound)
	// Leaving is removing yourself.
	if err := f.collaborators.Remove(ctx, cara, b.ID, cara.ID); err != nil {
		t.Fatal(err)
	}
	_, err = f.brands.Get(ctx, cara, b.ID)
	wantErr(t, err, ErrBrandNotFound)
	if err := f.collaborators.Remove(ctx, ana, b.ID, ben.ID); err != nil {
		t.Fatal(err)
	}
	f.wantEvents(t, events.TypeCollaboratorRemoved, events.TypeCollaboratorRemoved)
}

func TestResources(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	b := f.brand(t, ana, "Northwind")
	f.invite(t, ana, b.ID, "ben@example.com", models.RoleViewer)
	f.drain(t)

	pdf := f.upload(t, ana, b.ID, "../../etc/Brand guide.pdf", "%PDF-1.7\nbrand guide")
	if pdf.Name != "Brand guide.pdf" || pdf.ContentType != "application/pdf" || pdf.SizeBytes != 20 || pdf.UploaderName != "Ana Pop" {
		t.Fatalf("resource = %+v", pdf)
	}
	if !f.hasFile(pdf.StorageKey) {
		t.Fatalf("file %s is not stored", pdf.StorageKey)
	}
	after, err := f.brands.Get(ctx, ana, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.UpdatedAt.Before(pdf.CreatedAt) {
		t.Fatalf("an upload did not touch the brand")
	}
	f.wantEvents(t, events.TypeResourceAdded)

	stored := len(f.storedFiles(t))
	_, err = f.resources.Upload(ctx, ben, b.ID, nil, "notes.txt", strings.NewReader("hello"))
	wantErr(t, err, ErrForbidden)
	_, err = f.resources.Upload(ctx, ana, b.ID, nil, "empty.txt", strings.NewReader(""))
	wantErr(t, err, ErrEmptyFile)
	_, err = f.resources.Upload(ctx, ana, b.ID, nil, "big.bin", strings.NewReader(strings.Repeat("x", testUploadLimit+1)))
	wantErr(t, err, ErrFileTooLarge)
	if n := len(f.storedFiles(t)); n != stored {
		t.Fatalf("failed uploads left files behind: %d, want %d", n, stored)
	}
	f.wantEvents(t)

	f.upload(t, ana, b.ID, "b-notes.txt", "second")
	f.upload(t, ana, b.ID, "A-notes.txt", "first file")
	f.upload(t, ana, b.ID, "100%_done.txt", "percent")

	tests := []struct {
		name      string
		filter    repositories.ResourceFilter
		wantNames []string
		wantTotal int64
	}{
		{"by name", repositories.ResourceFilter{Sort: "name", Page: repositories.Page{Page: 1, PerPage: 10}},
			[]string{"100%_done.txt", "A-notes.txt", "b-notes.txt", "Brand guide.pdf"}, 4},
		{"newest first by default", repositories.ResourceFilter{Page: repositories.Page{Page: 1, PerPage: 2}},
			[]string{"100%_done.txt", "A-notes.txt"}, 4},
		{"search is case-insensitive", repositories.ResourceFilter{Query: "NOTES", Sort: "-name", Page: repositories.Page{Page: 1, PerPage: 10}},
			[]string{"b-notes.txt", "A-notes.txt"}, 2},
		{"percent is literal", repositories.ResourceFilter{Query: "%", Page: repositories.Page{Page: 1, PerPage: 10}},
			[]string{"100%_done.txt"}, 1},
		{"underscore is literal", repositories.ResourceFilter{Query: "_", Page: repositories.Page{Page: 1, PerPage: 10}},
			[]string{"100%_done.txt"}, 1},
		{"largest first", repositories.ResourceFilter{Sort: "-size", Page: repositories.Page{Page: 1, PerPage: 1}},
			[]string{"Brand guide.pdf"}, 4},
		{"past the end", repositories.ResourceFilter{Page: repositories.Page{Page: 3, PerPage: 2}}, nil, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, total, err := f.resources.List(ctx, ben, b.ID, tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, r := range rows {
				names = append(names, r.Name)
			}
			if !slices.Equal(names, tt.wantNames) || total != tt.wantTotal {
				t.Fatalf("names = %q (total %d), want %q (total %d)", names, total, tt.wantNames, tt.wantTotal)
			}
		})
	}

	stats, err := f.brands.Stats(ctx, ben)
	if err != nil {
		t.Fatal(err)
	}
	if *stats != (repositories.Stats{Brands: 1, Resources: 4, StorageBytes: 20 + 6 + 10 + 7, Collaborators: 1}) {
		t.Fatalf("stats = %+v", stats)
	}

	file, res, err := f.resources.Open(ctx, ben, b.ID, pdf.ID)
	if err != nil {
		t.Fatal(err)
	}
	content, _ := io.ReadAll(file)
	file.Close()
	if string(content) != "%PDF-1.7\nbrand guide" || res.Name != "Brand guide.pdf" {
		t.Fatalf("opened %q as %+v", content, res)
	}

	f.drain(t)
	wantErr(t, f.resources.Delete(ctx, ben, b.ID, pdf.ID), ErrForbidden)
	if err := f.resources.Delete(ctx, ana, b.ID, pdf.ID); err != nil {
		t.Fatal(err)
	}
	if f.hasFile(pdf.StorageKey) {
		t.Fatalf("deleted file is still stored")
	}
	wantErr(t, f.resources.Delete(ctx, ana, b.ID, pdf.ID), ErrResourceNotFound)
	_, _, err = f.resources.Open(ctx, ana, b.ID, pdf.ID)
	wantErr(t, err, ErrResourceNotFound)
	f.wantEvents(t, events.TypeResourceRemoved)
}

func TestLogo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	b := f.brand(t, ana, "Northwind")
	f.drain(t)

	_, _, err := f.brands.OpenLogo(ctx, ana, b.ID)
	wantErr(t, err, ErrLogoNotFound)

	png := append(append([]byte{}, pngHead...), make([]byte, 32)...)
	got, err := f.brands.SetLogo(ctx, ana, b.ID, bytes.NewReader(png))
	if err != nil {
		t.Fatal(err)
	}
	if got.LogoKey == nil || *got.LogoContentType != "image/png" || !f.hasFile(*got.LogoKey) {
		t.Fatalf("logo = %v %v", got.LogoKey, got.LogoContentType)
	}
	first := *got.LogoKey

	svg := `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`
	got, err = f.brands.SetLogo(ctx, ana, b.ID, strings.NewReader(svg))
	if err != nil {
		t.Fatal(err)
	}
	if *got.LogoContentType != "image/svg+xml" || f.hasFile(first) || !f.hasFile(*got.LogoKey) {
		t.Fatalf("replacing the logo: type %s, old kept %v", *got.LogoContentType, f.hasFile(first))
	}

	stored := len(f.storedFiles(t))
	_, err = f.brands.SetLogo(ctx, ana, b.ID, bytes.NewReader(gifHead))
	wantErr(t, err, ErrUnsupportedFile)
	if n := len(f.storedFiles(t)); n != stored {
		t.Fatalf("a rejected logo was kept on disk")
	}

	second := *got.LogoKey
	got, err = f.brands.RemoveLogo(ctx, ana, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LogoKey != nil || f.hasFile(second) {
		t.Fatalf("logo not removed")
	}
	if _, err := f.brands.RemoveLogo(ctx, ana, b.ID); err != nil {
		t.Fatal(err)
	}
	evs := f.wantEvents(t, events.TypeBrandUpdated, events.TypeBrandUpdated, events.TypeBrandUpdated)
	var set, removed events.BrandData
	eventData(t, evs[0], &set)
	eventData(t, evs[2], &removed)
	if !set.HasLogo || removed.HasLogo {
		t.Fatalf("has_logo = %v then %v, want true then false", set.HasLogo, removed.HasLogo)
	}
}

func TestDeleteBrandCascades(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	b := f.brand(t, ana, "Northwind")
	other := f.brand(t, ana, "Alder")
	f.invite(t, ana, b.ID, "ben@example.com", models.RoleEditor)
	res := f.upload(t, ben, b.ID, "guide.txt", "guide")
	kept := f.upload(t, ana, other.ID, "kept.txt", "kept")
	logo, err := f.brands.SetLogo(ctx, ana, b.ID, bytes.NewReader(append(append([]byte{}, pngHead...), 0, 0)))
	if err != nil {
		t.Fatal(err)
	}
	f.drain(t)

	if err := f.brands.Delete(ctx, ana, b.ID); err != nil {
		t.Fatal(err)
	}
	evs := f.wantEvents(t, events.TypeBrandDeleted)
	if evs[0].Key != b.ID.String() {
		t.Fatalf("event key = %s", evs[0].Key)
	}
	if f.hasFile(res.StorageKey) || f.hasFile(*logo.LogoKey) || !f.hasFile(kept.StorageKey) {
		t.Fatalf("files after delete: resource %v, logo %v, other brand's %v",
			f.hasFile(res.StorageKey), f.hasFile(*logo.LogoKey), f.hasFile(kept.StorageKey))
	}
	if _, err := f.store.Members.Find(ctx, b.ID, ben.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("membership survived: %v", err)
	}
	if _, err := f.store.Resources.Find(ctx, b.ID, res.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("resource survived: %v", err)
	}
	_, err = f.brands.Get(ctx, Caller{ID: uuid.New(), Admin: true}, b.ID)
	wantErr(t, err, ErrBrandNotFound)
	stats, err := f.brands.Stats(ctx, ben)
	if err != nil || stats.Brands != 0 {
		t.Fatalf("ben's stats = %+v, %v", stats, err)
	}
	wantErr(t, f.brands.Delete(ctx, ana, b.ID), ErrBrandNotFound)
}

func TestListBrands(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	for _, name := range []string{"Northwind Coffee", "Alder & Oak", "100%_Organic", "northwind tea"} {
		f.brand(t, ana, name)
	}
	f.brand(t, ben, "Ben's own")
	shared := f.brand(t, ben, "Birch Studio")
	f.invite(t, ben, shared.ID, "ana@example.com", models.RoleViewer)

	page := func(n, per int) repositories.Page { return repositories.Page{Page: n, PerPage: per} }
	tests := []struct {
		name      string
		filter    repositories.BrandFilter
		wantNames []string
		wantTotal int64
	}{
		{"by name, only own and shared", repositories.BrandFilter{Sort: "name", Page: page(1, 10)},
			[]string{"100%_Organic", "Alder & Oak", "Birch Studio", "Northwind Coffee", "northwind tea"}, 5},
		{"search", repositories.BrandFilter{Query: "NORTH", Sort: "name", Page: page(1, 10)},
			[]string{"Northwind Coffee", "northwind tea"}, 2},
		{"percent is literal", repositories.BrandFilter{Query: "%", Page: page(1, 10)}, []string{"100%_Organic"}, 1},
		{"underscore is literal", repositories.BrandFilter{Query: "_", Page: page(1, 10)}, []string{"100%_Organic"}, 1},
		{"name descending, second page", repositories.BrandFilter{Sort: "-name", Page: page(2, 2)},
			[]string{"Birch Studio", "Alder & Oak"}, 5},
		{"oldest first", repositories.BrandFilter{Sort: "created_at", Page: page(1, 1)}, []string{"Northwind Coffee"}, 5},
		{"recently changed first by default", repositories.BrandFilter{Page: page(1, 1)}, []string{"Birch Studio"}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, total, err := f.brands.List(ctx, ana, tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, r := range rows {
				names = append(names, r.Name)
			}
			if !slices.Equal(names, tt.wantNames) || total != tt.wantTotal {
				t.Fatalf("names = %q (total %d), want %q (total %d)", names, total, tt.wantNames, tt.wantTotal)
			}
		})
	}

	rows, _, err := f.brands.List(ctx, ana, repositories.BrandFilter{Query: "Birch", Page: page(1, 10)})
	if err != nil || len(rows) != 1 || rows[0].Role != models.RoleViewer || rows[0].CollaboratorCount != 2 {
		t.Fatalf("shared brand row = %+v, %v", rows, err)
	}
}

func TestAccountSync(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)

	t.Run("a redelivered event is ignored", func(t *testing.T) {
		f := newFixture(t)
		id := uuid.New()
		registered := userEvent(t, events.TypeUserRegistered, events.UserData{ID: id, Email: "ana@example.com", Name: "Ana", UpdatedAt: t0})
		deleted := userEvent(t, events.TypeUserDeleted, events.UserDeletedData{ID: id})
		for _, e := range []events.Incoming{registered, deleted, registered} {
			if err := f.sync.HandleUserEvent(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		// Applied again, the registration would bring the account back.
		if _, err := f.store.Users.FindByID(ctx, id); !errors.Is(err, repositories.ErrNotFound) {
			t.Fatalf("redelivery revived the account: %v", err)
		}
	})

	t.Run("an older snapshot does not overwrite a newer one", func(t *testing.T) {
		f := newFixture(t)
		id := uuid.New()
		for _, e := range []events.Incoming{
			userEvent(t, events.TypeUserUpdated, events.UserData{ID: id, Email: "ana@example.com", Name: "Ana Pop", UpdatedAt: t0.Add(time.Hour)}),
			userEvent(t, events.TypeUserRegistered, events.UserData{ID: id, Email: "ana@example.com", Name: "Ana", UpdatedAt: t0}),
		} {
			if err := f.sync.HandleUserEvent(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		u, err := f.store.Users.FindByID(ctx, id)
		if err != nil || u.Name != "Ana Pop" {
			t.Fatalf("user = %+v, %v", u, err)
		}
	})

	t.Run("an email moves to the account that now holds it", func(t *testing.T) {
		f := newFixture(t)
		old, current := uuid.New(), uuid.New()
		for _, e := range []events.Incoming{
			userEvent(t, events.TypeUserRegistered, events.UserData{ID: old, Email: "ana@example.com", Name: "Old", UpdatedAt: t0}),
			userEvent(t, events.TypeUserRegistered, events.UserData{ID: current, Email: " Ana@Example.com", Name: "New", UpdatedAt: t0}),
		} {
			if err := f.sync.HandleUserEvent(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		u, err := f.store.Users.FindByEmail(ctx, "ana@example.com")
		if err != nil || u.ID != current {
			t.Fatalf("email belongs to %+v, %v", u, err)
		}
		if _, err := f.store.Users.FindByID(ctx, old); !errors.Is(err, repositories.ErrNotFound) {
			t.Fatalf("stale account kept: %v", err)
		}
	})

	t.Run("a malformed event is rejected and not recorded", func(t *testing.T) {
		f := newFixture(t)
		e := userEvent(t, events.TypeUserRegistered, events.UserData{ID: uuid.New(), Name: "No email"})
		if err := f.sync.HandleUserEvent(ctx, e); !errors.Is(err, events.ErrMalformed) {
			t.Fatalf("err = %v, want ErrMalformed", err)
		}
		fresh, err := f.store.Processed.Record(ctx, e.ID, time.Now().UTC())
		if err != nil || !fresh {
			t.Fatalf("the rejected event was recorded as processed (%v)", err)
		}
	})

	t.Run("other event types are skipped", func(t *testing.T) {
		f := newFixture(t)
		if err := f.sync.HandleUserEvent(ctx, userEvent(t, "user.password_changed", map[string]string{})); err != nil {
			t.Fatal(err)
		}
	})
}

func TestAccountDeletionCascades(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")

	owned := f.brand(t, ana, "Northwind")
	ownedToo := f.brand(t, ana, "Northwind Tea")
	f.invite(t, ana, owned.ID, "ben@example.com", models.RoleEditor)
	res := f.upload(t, ben, owned.ID, "guide.txt", "guide")
	logo, err := f.brands.SetLogo(ctx, ana, owned.ID, bytes.NewReader(append(append([]byte{}, pngHead...), 0, 0)))
	if err != nil {
		t.Fatal(err)
	}
	bens := f.brand(t, ben, "Alder")
	f.invite(t, ben, bens.ID, "ana@example.com", models.RoleViewer)
	f.drain(t)

	deleted := userEvent(t, events.TypeUserDeleted, events.UserDeletedData{ID: ana.ID})
	if err := f.sync.HandleUserEvent(ctx, deleted); err != nil {
		t.Fatal(err)
	}
	evs := f.wantEvents(t, events.TypeBrandDeleted, events.TypeBrandDeleted, events.TypeCollaboratorRemoved)
	keys := []string{evs[0].Key, evs[1].Key}
	slices.Sort(keys)
	wantKeys := []string{owned.ID.String(), ownedToo.ID.String()}
	slices.Sort(wantKeys)
	if !slices.Equal(keys, wantKeys) || evs[2].Key != bens.ID.String() {
		t.Fatalf("event keys = %v, %s", keys, evs[2].Key)
	}
	var removed events.CollaboratorData
	eventData(t, evs[2], &removed)
	if removed.BrandID != bens.ID || removed.UserID != ana.ID || removed.Role != models.RoleViewer {
		t.Fatalf("collaborator_removed = %+v", removed)
	}

	admin := Caller{ID: uuid.New(), Admin: true}
	for _, id := range []uuid.UUID{owned.ID, ownedToo.ID} {
		_, err := f.brands.Get(ctx, admin, id)
		wantErr(t, err, ErrBrandNotFound)
	}
	if f.hasFile(res.StorageKey) || f.hasFile(*logo.LogoKey) {
		t.Fatalf("files of the deleted brands were kept")
	}
	if _, err := f.brands.Get(ctx, ben, bens.ID); err != nil {
		t.Fatalf("ben's brand: %v", err)
	}
	if _, err := f.store.Members.Find(ctx, bens.ID, ana.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("ana is still on ben's brand: %v", err)
	}
	if _, err := f.store.Users.FindByID(ctx, ana.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("ana's account copy survived: %v", err)
	}
	if _, err := f.store.Users.FindByID(ctx, ben.ID); err != nil {
		t.Fatalf("ben's account copy: %v", err)
	}

	// A redelivery changes nothing and announces nothing.
	if err := f.sync.HandleUserEvent(ctx, deleted); err != nil {
		t.Fatal(err)
	}
	f.wantEvents(t)
}
