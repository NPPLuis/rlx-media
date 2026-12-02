package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

var t0 = time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)

func newBrand(t *testing.T, s *Store, owner uuid.UUID, name string, members map[uuid.UUID]string) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	id := uuid.Must(uuid.NewV7())
	err := s.Brands.Create(ctx, &models.Brand{
		ID: id, Name: name, Description: json.RawMessage("[]"), OwnerID: owner, CreatedAt: t0, UpdatedAt: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	members[owner] = models.RoleOwner
	for user, role := range members {
		if err := s.Members.Create(ctx, &models.BrandMember{BrandID: id, UserID: user, Role: role, CreatedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func TestStatsCountDistinctCollaborators(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	ana, ben, cara, dan := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	first := newBrand(t, s, ana, "Northwind", map[uuid.UUID]string{ben: models.RoleEditor, cara: models.RoleViewer})
	newBrand(t, s, ana, "Alder", map[uuid.UUID]string{ben: models.RoleViewer})
	newBrand(t, s, dan, "Not ana's", map[uuid.UUID]string{cara: models.RoleEditor})
	for i, size := range []int64{100, 250} {
		err := s.Resources.Create(ctx, &models.Resource{
			ID: uuid.Must(uuid.NewV7()), BrandID: first, Name: "f", ContentType: "text/plain",
			SizeBytes: size, StorageKey: uuid.NewString(), UploadedBy: ana, CreatedAt: t0.Add(time.Duration(i) * time.Second),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name string
		user uuid.UUID
		want Stats
	}{
		{"owner of two brands", ana, Stats{Brands: 2, Resources: 2, StorageBytes: 350, Collaborators: 2}},
		{"on both of ana's brands, counted once", ben, Stats{Brands: 2, Resources: 2, StorageBytes: 350, Collaborators: 2}},
		{"on brands of two owners", cara, Stats{Brands: 2, Resources: 2, StorageBytes: 350, Collaborators: 3}},
		{"nobody", uuid.New(), Stats{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Brands.StatsForMember(ctx, tt.user)
			if err != nil {
				t.Fatal(err)
			}
			if *got != tt.want {
				t.Fatalf("stats = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestMemberRepository(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	ana, ben := uuid.New(), uuid.New()
	first := newBrand(t, s, ana, "Northwind", map[uuid.UUID]string{ben: models.RoleEditor})
	second := newBrand(t, s, ana, "Alder", map[uuid.UUID]string{ben: models.RoleViewer})

	err := s.Members.Create(ctx, &models.BrandMember{BrandID: first, UserID: ben, Role: models.RoleViewer, CreatedAt: t0})
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate membership: err = %v, want ErrDuplicate", err)
	}
	if err := s.Members.SetRole(ctx, first, uuid.New(), models.RoleViewer); !errors.Is(err, ErrNotFound) {
		t.Fatalf("set role of a non-member: err = %v", err)
	}

	removed, err := s.Members.DeleteAllForUser(ctx, ben)
	if err != nil {
		t.Fatal(err)
	}
	roles := map[uuid.UUID]string{}
	for _, m := range removed {
		if m.UserID != ben {
			t.Fatalf("removed someone else: %+v", m)
		}
		roles[m.BrandID] = m.Role
	}
	if len(roles) != 2 || roles[first] != models.RoleEditor || roles[second] != models.RoleViewer {
		t.Fatalf("removed = %+v", removed)
	}
	if _, err := s.Members.Find(ctx, first, ana); err != nil {
		t.Fatalf("owner membership: %v", err)
	}
	if err := s.Members.Delete(ctx, first, ben); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete twice: err = %v", err)
	}
}

func TestBrandDeleteAndStorageKeys(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	if keys, err := s.Resources.StorageKeys(ctx); err != nil || keys != nil {
		t.Fatalf("no brands: %v, %v", keys, err)
	}
	if err := s.Brands.Delete(ctx, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing brand: err = %v", err)
	}
	if _, err := s.Brands.FindRow(ctx, uuid.New(), uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("find missing brand: err = %v", err)
	}
}

func TestUserUpsert(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	id := uuid.New()

	steps := []struct {
		name     string
		user     models.User
		wantName string
	}{
		{"insert", models.User{ID: id, Email: "ana@example.com", Name: "Ana", UpdatedAt: t0}, "Ana"},
		{"newer wins", models.User{ID: id, Email: "ana@example.com", Name: "Ana Pop", UpdatedAt: t0.Add(time.Minute)}, "Ana Pop"},
		{"older is ignored", models.User{ID: id, Email: "ana@example.com", Name: "Ana", UpdatedAt: t0}, "Ana Pop"},
		{"same time is applied", models.User{ID: id, Email: "ana@example.com", Name: "Ana P.", UpdatedAt: t0.Add(time.Minute)}, "Ana P."},
	}
	for _, step := range steps {
		user := step.user
		if err := s.Users.Upsert(ctx, &user); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		got, err := s.Users.FindByID(ctx, id)
		if err != nil || got.Name != step.wantName {
			t.Fatalf("%s: user = %+v, %v; want name %q", step.name, got, err, step.wantName)
		}
	}
}

func TestProcessedEventRecord(t *testing.T) {
	s := NewStore(databasetest.Open(t))
	ctx := context.Background()
	id := uuid.New()
	for i, want := range []bool{true, false} {
		fresh, err := s.Processed.Record(ctx, id, time.Now().UTC())
		if err != nil || fresh != want {
			t.Fatalf("record #%d: fresh = %v, %v; want %v", i+1, fresh, err, want)
		}
	}
}
