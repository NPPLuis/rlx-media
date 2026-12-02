package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

var t0 = time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)

func newProject(t *testing.T, s *Store, brandID uuid.UUID, name string) *models.Project {
	t.Helper()
	user := uuid.New()
	d := &models.Project{
		ID: uuid.Must(uuid.NewV7()), BrandID: brandID, Name: name, Width: 1920, Height: 1080, FPS: 30,
		Document: json.RawMessage(`{"tracks":[]}`), Version: 1, CreatedBy: user, UpdatedBy: user,
		CreatedAt: t0, UpdatedAt: t0,
	}
	if err := s.Projects.Create(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSaveIfVersion(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	d := newProject(t, s, uuid.New(), "Autumn post")

	d.Name, d.Version = "Winter post", 2
	if err := s.Projects.SaveIfVersion(ctx, d, 1); err != nil {
		t.Fatal(err)
	}
	// A second writer that also started from version 1 loses.
	stale := *d
	stale.Name, stale.Version = "Spring post", 2
	if err := s.Projects.SaveIfVersion(ctx, &stale, 1); !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	got, err := s.Projects.Find(ctx, d.ID)
	if err != nil || got.Name != "Winter post" || got.Version != 2 {
		t.Fatalf("stored = %+v, %v", got, err)
	}
	missing := *d
	missing.ID = uuid.New()
	if err := s.Projects.SaveIfVersion(ctx, &missing, 2); !errors.Is(err, ErrStale) {
		t.Fatalf("missing project: err = %v, want ErrStale", err)
	}
}

func TestDeleteAllForBrand(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	brand, other := uuid.New(), uuid.New()
	a := newProject(t, s, brand, "Autumn post")
	b := newProject(t, s, brand, "Winter post")
	kept := newProject(t, s, other, "Spring post")

	removed, err := s.Projects.DeleteAllForBrand(ctx, brand)
	if err != nil {
		t.Fatal(err)
	}
	names := map[uuid.UUID]string{}
	for _, d := range removed {
		names[d.ID] = d.Name
		if d.BrandID != brand || d.Version != 1 || len(d.Document) != 0 {
			t.Fatalf("removed row = %+v", d)
		}
	}
	if len(names) != 2 || names[a.ID] != a.Name || names[b.ID] != b.Name {
		t.Fatalf("removed = %v", names)
	}
	if _, err := s.Projects.Find(ctx, kept.ID); err != nil {
		t.Fatalf("other brand's project: %v", err)
	}
	if removed, err := s.Projects.DeleteAllForBrand(ctx, brand); err != nil || len(removed) != 0 {
		t.Fatalf("second delete: %v, %v", removed, err)
	}
	if err := s.Projects.Delete(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing: err = %v", err)
	}
}

func TestMemberRepository(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	brand, ana, ben := uuid.New(), uuid.New(), uuid.New()

	if known, err := s.Members.BrandKnown(ctx, brand); err != nil || known {
		t.Fatalf("empty brand known = %v, %v", known, err)
	}
	for _, m := range []models.BrandMember{
		{BrandID: brand, UserID: ana, Role: models.RoleOwner},
		{BrandID: brand, UserID: ben, Role: models.RoleViewer},
		{BrandID: brand, UserID: ben, Role: models.RoleEditor},
	} {
		if err := s.Members.Upsert(ctx, &m); err != nil {
			t.Fatal(err)
		}
	}
	if role, err := s.Members.Role(ctx, brand, ben); err != nil || role != models.RoleEditor {
		t.Fatalf("upsert did not update the role: %q, %v", role, err)
	}
	if known, err := s.Members.BrandKnown(ctx, brand); err != nil || !known {
		t.Fatalf("brand known = %v, %v", known, err)
	}
	for i := 0; i < 2; i++ {
		if err := s.Members.Delete(ctx, brand, ben); err != nil {
			t.Fatalf("delete #%d: %v", i+1, err)
		}
	}
	if err := s.Members.DeleteAllForBrand(ctx, brand); err != nil {
		t.Fatal(err)
	}
	if known, err := s.Members.BrandKnown(ctx, brand); err != nil || known {
		t.Fatalf("deleted brand known = %v, %v", known, err)
	}
}

func TestProcessedEventRecord(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	id := uuid.New()
	// Each consumer group keeps its own record of one event.
	for i, step := range []struct {
		group string
		want  bool
	}{{"video", true}, {"video", false}, {"video-media", true}, {"video-media", false}} {
		fresh, err := s.Processed.Record(ctx, step.group, id, time.Now().UTC())
		if err != nil || fresh != step.want {
			t.Fatalf("record #%d (%s): fresh = %v, %v; want %v", i+1, step.group, fresh, err, step.want)
		}
	}
}
