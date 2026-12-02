package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/media"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

func (f *fixture) folder(t *testing.T, caller Caller, brandID uuid.UUID, name string, parent *uuid.UUID) *FolderDetail {
	t.Helper()
	d, err := NewFolderService(f.store).Create(context.Background(), caller, brandID, name, parent)
	if err != nil {
		t.Fatalf("create folder %s: %v", name, err)
	}
	return d
}

func pathNames(d *FolderDetail) []string {
	var names []string
	for _, p := range d.Path {
		names = append(names, p.Name)
	}
	return names
}

func move(id *uuid.UUID) *uuid.NullUUID {
	if id == nil {
		return &uuid.NullUUID{}
	}
	return &uuid.NullUUID{UUID: *id, Valid: true}
}

func TestFolders(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	folders := NewFolderService(f.store)
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	cara := f.account(t, "cara@example.com", "Cara Dima")
	b := f.brand(t, ana, "Northwind")
	other := f.brand(t, cara, "Alder")
	f.invite(t, ana, b.ID, "ben@example.com", models.RoleViewer)
	f.drain(t)

	campaigns := f.folder(t, ana, b.ID, "  Campaigns ", nil)
	if campaigns.Name != "Campaigns" || campaigns.ParentID != nil || !slices.Equal(pathNames(campaigns), []string{"Campaigns"}) {
		t.Fatalf("folder = %+v", campaigns)
	}
	evs := f.wantEvents(t, events.TypeFolderCreated)
	var data events.FolderData
	eventData(t, evs[0], &data)
	if data.FolderID != campaigns.ID || data.BrandID != b.ID || data.ParentID != nil || data.Name != "Campaigns" {
		t.Fatalf("folder.created data = %+v", data)
	}
	brand, err := f.brands.Get(ctx, ana, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if brand.UpdatedAt.Before(campaigns.CreatedAt) {
		t.Fatal("creating a folder did not touch the brand")
	}

	spring := f.folder(t, ana, b.ID, "Spring", &campaigns.ID)
	print := f.folder(t, ana, b.ID, "Print", &spring.ID)
	if !slices.Equal(pathNames(print), []string{"Campaigns", "Spring", "Print"}) {
		t.Fatalf("path = %v", pathNames(print))
	}
	logos := f.folder(t, ana, b.ID, "Logos", nil)
	f.drain(t)

	t.Run("create refusals", func(t *testing.T) {
		_, err := folders.Create(ctx, ana, b.ID, "campaigns", nil)
		wantErr(t, err, ErrFolderExists)
		// The same name is fine under another parent and in another brand.
		f.folder(t, ana, b.ID, "Logos", &campaigns.ID)
		f.folder(t, cara, other.ID, "Campaigns", nil)
		_, err = folders.Create(ctx, ben, b.ID, "Drafts", nil)
		wantErr(t, err, ErrForbidden)
		_, err = folders.Create(ctx, cara, b.ID, "Drafts", nil)
		wantErr(t, err, ErrBrandNotFound)
		missing := uuid.New()
		_, err = folders.Create(ctx, ana, b.ID, "Drafts", &missing)
		wantErr(t, err, ErrFolderNotFound)
		// A folder of another brand is not a parent here.
		theirs, _, err := folders.List(ctx, cara, other.ID, repositories.FolderFilter{Parent: repositories.FolderScope{All: true}, Page: repositories.Page{Page: 1, PerPage: 10}})
		if err != nil || len(theirs) != 1 {
			t.Fatalf("other brand's folders = %v, %v", theirs, err)
		}
		_, err = folders.Create(ctx, ana, b.ID, "Drafts", &theirs[0].ID)
		wantErr(t, err, ErrFolderNotFound)
		_, err = folders.Create(ctx, ana, b.ID, "a/b", nil)
		wantErr(t, err, ErrInvalidName)
		f.wantEvents(t, events.TypeFolderCreated, events.TypeFolderCreated)
	})

	t.Run("rename and move", func(t *testing.T) {
		name := "Spring 2027"
		got, err := folders.Update(ctx, ana, b.ID, spring.ID, FolderUpdate{Name: &name})
		if err != nil || got.Name != "Spring 2027" {
			t.Fatalf("rename = %+v, %v", got, err)
		}
		f.wantEvents(t, events.TypeFolderUpdated)

		got, err = folders.Update(ctx, ana, b.ID, spring.ID, FolderUpdate{Name: &name})
		if err != nil || got.Name != name {
			t.Fatalf("no-op rename = %+v, %v", got, err)
		}
		f.wantEvents(t)

		taken := "LOGOS"
		_, err = folders.Update(ctx, ana, b.ID, campaigns.ID, FolderUpdate{Name: &taken})
		wantErr(t, err, ErrFolderExists)

		_, err = folders.Update(ctx, ana, b.ID, campaigns.ID, FolderUpdate{Parent: move(&campaigns.ID)})
		wantErr(t, err, ErrFolderCycle)
		_, err = folders.Update(ctx, ana, b.ID, campaigns.ID, FolderUpdate{Parent: move(&print.ID)})
		wantErr(t, err, ErrFolderCycle)
		_, err = folders.Update(ctx, ben, b.ID, print.ID, FolderUpdate{Parent: move(nil)})
		wantErr(t, err, ErrForbidden)
		f.wantEvents(t)

		got, err = folders.Update(ctx, ana, b.ID, print.ID, FolderUpdate{Parent: move(&logos.ID)})
		if err != nil || !slices.Equal(pathNames(got), []string{"Logos", "Print"}) {
			t.Fatalf("move = %+v, %v", got, err)
		}
		got, err = folders.Update(ctx, ana, b.ID, print.ID, FolderUpdate{Parent: move(nil)})
		if err != nil || got.ParentID != nil || !slices.Equal(pathNames(got), []string{"Print"}) {
			t.Fatalf("move to the top = %+v, %v", got, err)
		}
		evs := f.wantEvents(t, events.TypeFolderUpdated, events.TypeFolderUpdated)
		var data events.FolderData
		eventData(t, evs[1], &data)
		if data.ParentID != nil {
			t.Fatalf("moved to the top, but the event has parent %v", data.ParentID)
		}
		// Back where it was, for the listing below.
		if _, err := folders.Update(ctx, ana, b.ID, print.ID, FolderUpdate{Parent: move(&spring.ID)}); err != nil {
			t.Fatal(err)
		}
		f.drain(t)
	})

	t.Run("list", func(t *testing.T) {
		f.upload(t, ana, b.ID, "loose.txt", "loose")
		if _, err := f.resources.Upload(ctx, ana, b.ID, &campaigns.ID, "brief.txt", strings.NewReader("brief")); err != nil {
			t.Fatal(err)
		}
		page := repositories.Page{Page: 1, PerPage: 10}
		tests := []struct {
			name   string
			filter repositories.FolderFilter
			want   []string
		}{
			{"top", repositories.FolderFilter{Page: page}, []string{"Campaigns", "Logos"}},
			{"inside", repositories.FolderFilter{Parent: repositories.FolderScope{ID: &campaigns.ID}, Page: page}, []string{"Logos", "Spring 2027"}},
			{"all, searched", repositories.FolderFilter{Parent: repositories.FolderScope{All: true}, Query: "LOG", Page: page}, []string{"Logos", "Logos"}},
			{"all, newest first", repositories.FolderFilter{Parent: repositories.FolderScope{All: true}, Sort: "-created_at", Page: repositories.Page{Page: 1, PerPage: 2}}, []string{"Logos", "Logos"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rows, _, err := folders.List(ctx, ben, b.ID, tt.filter)
				if err != nil {
					t.Fatal(err)
				}
				var names []string
				for _, r := range rows {
					names = append(names, r.Name)
				}
				if !slices.Equal(names, tt.want) {
					t.Fatalf("names = %v, want %v", names, tt.want)
				}
			})
		}
		rows, total, err := folders.List(ctx, ben, b.ID, repositories.FolderFilter{Page: page})
		if err != nil || total != 2 {
			t.Fatalf("top = %v (%d), %v", rows, total, err)
		}
		if rows[0].FolderCount != 2 || rows[0].ResourceCount != 1 {
			t.Fatalf("Campaigns counts = %d folders, %d files", rows[0].FolderCount, rows[0].ResourceCount)
		}
		missing := uuid.New()
		_, _, err = folders.List(ctx, ben, b.ID, repositories.FolderFilter{Parent: repositories.FolderScope{ID: &missing}, Page: page})
		wantErr(t, err, ErrFolderNotFound)
		_, _, err = folders.List(ctx, cara, b.ID, repositories.FolderFilter{Page: page})
		wantErr(t, err, ErrBrandNotFound)
		_, err = folders.Get(ctx, ben, b.ID, print.ID)
		if err != nil {
			t.Fatal(err)
		}
		_, err = folders.Get(ctx, cara, other.ID, print.ID)
		wantErr(t, err, ErrFolderNotFound)
		f.drain(t)
	})

	t.Run("delete", func(t *testing.T) {
		wantErr(t, folders.Delete(ctx, ana, b.ID, campaigns.ID), ErrFolderNotEmpty)
		wantErr(t, folders.Delete(ctx, ana, b.ID, spring.ID), ErrFolderNotEmpty)
		wantErr(t, folders.Delete(ctx, ben, b.ID, print.ID), ErrForbidden)
		f.wantEvents(t)
		if err := folders.Delete(ctx, ana, b.ID, print.ID); err != nil {
			t.Fatal(err)
		}
		wantErr(t, folders.Delete(ctx, ana, b.ID, print.ID), ErrFolderNotFound)
		evs := f.wantEvents(t, events.TypeFolderDeleted)
		var data events.FolderDeletedData
		eventData(t, evs[0], &data)
		if data != (events.FolderDeletedData{BrandID: b.ID, FolderID: print.ID}) {
			t.Fatalf("folder.deleted data = %+v", data)
		}
	})
}

func TestLibraryFiles(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	folders := NewFolderService(f.store)
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	cara := f.account(t, "cara@example.com", "Cara Dima")
	b := f.brand(t, ana, "Northwind")
	other := f.brand(t, cara, "Alder")
	f.invite(t, ana, b.ID, "ben@example.com", models.RoleEditor)
	f.invite(t, ana, b.ID, "cara@example.com", models.RoleViewer)
	logos := f.folder(t, ana, b.ID, "Logos", nil)
	theirs := f.folder(t, cara, other.ID, "Theirs", nil)
	f.drain(t)

	logo, err := f.resources.Upload(ctx, ana, b.ID, &logos.ID, "logo.svg", strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	if err != nil || logo.FolderID == nil || *logo.FolderID != logos.ID || len(logo.Tags) != 0 {
		t.Fatalf("upload into a folder = %+v, %v", logo, err)
	}
	evs := f.wantEvents(t, events.TypeResourceAdded)
	var added events.ResourceData
	eventData(t, evs[0], &added)
	if added.FolderID == nil || *added.FolderID != logos.ID || added.Tags == nil {
		t.Fatalf("resource.added data = %+v", added)
	}
	_, err = f.resources.Upload(ctx, ana, b.ID, &theirs.ID, "x.txt", strings.NewReader("x"))
	wantErr(t, err, ErrFolderNotFound)
	f.wantEvents(t)

	guide := f.upload(t, ben, b.ID, "guide.pdf", "%PDF-1.7\nguide")
	notes := f.upload(t, ana, b.ID, "notes.txt", "notes")
	const clipContent = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"
	f.media.infos = map[string]media.Info{clipContent: {Duration: 3 * time.Second, Width: 640, Height: 360, HasVideo: true}}
	clip := f.upload(t, ben, b.ID, "intro.mp4", clipContent)
	archive := f.upload(t, ana, b.ID, "old.zip", "PK\x03\x04archive")
	f.drain(t)

	t.Run("rename and move", func(t *testing.T) {
		name := " Brand guide.pdf "
		got, err := f.resources.Update(ctx, ben, b.ID, guide.ID, ResourceUpdate{Name: &name, Folder: move(&logos.ID)})
		if err != nil || got.Name != "Brand guide.pdf" || got.FolderID == nil || *got.FolderID != logos.ID {
			t.Fatalf("update = %+v, %v", got, err)
		}
		evs := f.wantEvents(t, events.TypeResourceUpdated)
		var data events.ResourceData
		eventData(t, evs[0], &data)
		if data.Name != "Brand guide.pdf" || data.FolderID == nil || *data.FolderID != logos.ID {
			t.Fatalf("resource.updated data = %+v", data)
		}

		if _, err := f.resources.Update(ctx, ben, b.ID, guide.ID, ResourceUpdate{Folder: move(&logos.ID)}); err != nil {
			t.Fatal(err)
		}
		f.wantEvents(t)

		got, err = f.resources.Update(ctx, ben, b.ID, guide.ID, ResourceUpdate{Folder: move(nil)})
		if err != nil || got.FolderID != nil {
			t.Fatalf("move to the top = %+v, %v", got, err)
		}
		f.wantEvents(t, events.TypeResourceUpdated)

		_, err = f.resources.Update(ctx, ben, b.ID, guide.ID, ResourceUpdate{Folder: move(&theirs.ID)})
		wantErr(t, err, ErrFolderNotFound)
		_, err = f.resources.Update(ctx, cara, b.ID, guide.ID, ResourceUpdate{Name: &name})
		wantErr(t, err, ErrForbidden)
		bad := "a/b.pdf"
		_, err = f.resources.Update(ctx, ben, b.ID, guide.ID, ResourceUpdate{Name: &bad})
		wantErr(t, err, ErrInvalidName)
		_, err = f.resources.Update(ctx, ben, b.ID, uuid.New(), ResourceUpdate{Name: &name})
		wantErr(t, err, ErrResourceNotFound)
		f.wantEvents(t)
	})

	t.Run("tags", func(t *testing.T) {
		got, err := f.resources.AddTag(ctx, ben, b.ID, logo.ID, " Print  Ready ")
		if err != nil || !slices.Equal(got.Tags, []string{"print ready"}) {
			t.Fatalf("add = %+v, %v", got, err)
		}
		got, err = f.resources.AddTag(ctx, ben, b.ID, logo.ID, "logo")
		if err != nil || !slices.Equal(got.Tags, []string{"logo", "print ready"}) {
			t.Fatalf("add = %+v, %v", got, err)
		}
		evs := f.wantEvents(t, events.TypeResourceUpdated, events.TypeResourceUpdated)
		var data events.ResourceData
		eventData(t, evs[1], &data)
		if !slices.Equal(data.Tags, []string{"logo", "print ready"}) {
			t.Fatalf("event tags = %v", data.Tags)
		}
		if _, err := f.resources.AddTag(ctx, ben, b.ID, logo.ID, "LOGO"); err != nil {
			t.Fatal(err)
		}
		f.wantEvents(t)

		_, err = f.resources.AddTag(ctx, cara, b.ID, logo.ID, "mine")
		wantErr(t, err, ErrForbidden)
		_, err = f.resources.AddTag(ctx, ben, b.ID, logo.ID, "no!")
		wantErr(t, err, ErrInvalidTag)

		for i := range MaxTagsPerResource {
			if _, err := f.resources.AddTag(ctx, ana, b.ID, notes.ID, fmt.Sprintf("tag %02d", i)); err != nil {
				t.Fatal(err)
			}
		}
		_, err = f.resources.AddTag(ctx, ana, b.ID, notes.ID, "one more")
		wantErr(t, err, ErrTooManyTags)
		if _, err := f.resources.AddTag(ctx, ana, b.ID, notes.ID, "tag 00"); err != nil {
			t.Fatalf("re-adding a tag at the limit: %v", err)
		}
		if _, err := f.resources.AddTag(ctx, ana, b.ID, guide.ID, "logo"); err != nil {
			t.Fatal(err)
		}
		f.drain(t)

		got, err = f.resources.RemoveTag(ctx, ben, b.ID, logo.ID, "Print Ready")
		if err != nil || !slices.Equal(got.Tags, []string{"logo"}) {
			t.Fatalf("remove = %+v, %v", got, err)
		}
		f.wantEvents(t, events.TypeResourceUpdated)
		_, err = f.resources.RemoveTag(ctx, ben, b.ID, logo.ID, "print ready")
		wantErr(t, err, ErrTagNotFound)
		_, err = f.resources.RemoveTag(ctx, cara, b.ID, logo.ID, "logo")
		wantErr(t, err, ErrForbidden)
		f.wantEvents(t)

		page := repositories.Page{Page: 1, PerPage: 3}
		tags, total, err := f.resources.Tags(ctx, cara, b.ID, repositories.TagFilter{Sort: "-count", Page: page})
		if err != nil || total != 21 {
			t.Fatalf("tags = %v (%d), %v", tags, total, err)
		}
		if tags[0] != (repositories.TagCount{Tag: "logo", Count: 2}) || tags[1].Tag != "tag 00" {
			t.Fatalf("tags by count = %+v", tags)
		}
		tags, total, err = f.resources.Tags(ctx, cara, b.ID, repositories.TagFilter{Query: "lo", Page: page})
		if err != nil || total != 1 || tags[0].Tag != "logo" {
			t.Fatalf("tags starting with lo = %+v (%d), %v", tags, total, err)
		}
		_, _, err = f.resources.Tags(ctx, Caller{ID: uuid.New()}, b.ID, repositories.TagFilter{Page: page})
		wantErr(t, err, ErrBrandNotFound)
	})

	t.Run("filters", func(t *testing.T) {
		all := repositories.FolderScope{All: true}
		page := repositories.Page{Page: 1, PerPage: 10}
		tests := []struct {
			name   string
			filter repositories.ResourceFilter
			want   []string
		}{
			{"every folder", repositories.ResourceFilter{Folder: all, Sort: "name", Page: page},
				[]string{"Brand guide.pdf", "intro.mp4", "logo.svg", "notes.txt", "old.zip"}},
			{"top of the library", repositories.ResourceFilter{Sort: "name", Page: page},
				[]string{"Brand guide.pdf", "intro.mp4", "notes.txt", "old.zip"}},
			{"one folder", repositories.ResourceFilter{Folder: repositories.FolderScope{ID: &logos.ID}, Page: page},
				[]string{"logo.svg"}},
			{"images", repositories.ResourceFilter{Folder: all, Kind: repositories.KindImage, Page: page}, []string{"logo.svg"}},
			{"videos", repositories.ResourceFilter{Folder: all, Kind: repositories.KindVideo, Page: page}, []string{"intro.mp4"}},
			{"documents", repositories.ResourceFilter{Folder: all, Kind: repositories.KindDocument, Sort: "name", Page: page},
				[]string{"Brand guide.pdf", "notes.txt"}},
			{"other", repositories.ResourceFilter{Folder: all, Kind: repositories.KindOther, Page: page}, []string{"old.zip"}},
			{"audio", repositories.ResourceFilter{Folder: all, Kind: repositories.KindAudio, Page: page}, nil},
			{"tag", repositories.ResourceFilter{Folder: all, Tag: "logo", Sort: "name", Page: page},
				[]string{"Brand guide.pdf", "logo.svg"}},
			{"author", repositories.ResourceFilter{Folder: all, Uploader: &ben.ID, Sort: "name", Page: page},
				[]string{"Brand guide.pdf", "intro.mp4"}},
			{"everything at once", repositories.ResourceFilter{Folder: all, Query: "guide", Kind: repositories.KindDocument, Tag: "logo", Uploader: &ben.ID, Page: page},
				[]string{"Brand guide.pdf"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rows, total, err := f.resources.List(ctx, cara, b.ID, tt.filter)
				if err != nil {
					t.Fatal(err)
				}
				var names []string
				for _, r := range rows {
					names = append(names, r.Name)
					if want := repositories.ResourceKind(r.ContentType); tt.filter.Kind != "" && want != tt.filter.Kind {
						t.Fatalf("%s (%s) is %s, listed as %s", r.Name, r.ContentType, want, tt.filter.Kind)
					}
				}
				if !slices.Equal(names, tt.want) || total != int64(len(tt.want)) {
					t.Fatalf("names = %v (total %d), want %v", names, total, tt.want)
				}
			})
		}
		// Each file lands in exactly one kind.
		var sum int64
		for _, kind := range repositories.Kinds {
			_, n, err := f.resources.List(ctx, cara, b.ID, repositories.ResourceFilter{Folder: all, Kind: kind, Page: page})
			if err != nil {
				t.Fatal(err)
			}
			sum += n
		}
		if sum != 5 {
			t.Fatalf("kinds cover %d files, want 5", sum)
		}
		missing := uuid.New()
		_, _, err := f.resources.List(ctx, cara, b.ID, repositories.ResourceFilter{Folder: repositories.FolderScope{ID: &missing}, Page: page})
		wantErr(t, err, ErrFolderNotFound)
		_ = clip
		_ = archive
	})

	t.Run("deleting a file drops its tags, a folder needs to be empty", func(t *testing.T) {
		wantErr(t, folders.Delete(ctx, ana, b.ID, logos.ID), ErrFolderNotEmpty)
		if err := f.resources.Delete(ctx, ana, b.ID, logo.ID); err != nil {
			t.Fatal(err)
		}
		if err := folders.Delete(ctx, ana, b.ID, logos.ID); err != nil {
			t.Fatal(err)
		}
		tags, _, err := f.resources.Tags(ctx, ana, b.ID, repositories.TagFilter{Query: "logo", Page: repositories.Page{Page: 1, PerPage: 10}})
		if err != nil || len(tags) != 1 || tags[0].Count != 1 {
			t.Fatalf("logo tag after delete = %+v, %v", tags, err)
		}
	})

	t.Run("deleting the brand removes folders and tags", func(t *testing.T) {
		f.folder(t, ana, b.ID, "Kept until the brand goes", nil)
		if err := f.brands.Delete(ctx, ana, b.ID); err != nil {
			t.Fatal(err)
		}
		_, err := f.store.Folders.Find(ctx, b.ID, logos.ID)
		if !errors.Is(err, repositories.ErrNotFound) {
			t.Fatalf("folder survived: %v", err)
		}
		left, err := f.store.Resources.Tags(ctx, guide.ID)
		if err != nil || len(left) != 0 {
			t.Fatalf("tags survived: %v, %v", left, err)
		}
		if _, err := folders.Get(ctx, cara, other.ID, theirs.ID); err != nil {
			t.Fatalf("other brand's folder: %v", err)
		}
	})
}
