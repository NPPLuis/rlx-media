package database_test

import (
	"encoding/json"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/migrations"
)

// A program saved before cards had images keeps the look it had.
func TestCardLookMigration(t *testing.T) {
	db := databasetest.Open(t)
	run := func(name string) {
		t.Helper()
		script, err := migrations.FS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(script)).Error; err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	run("000002_card_look.down.sql")
	err := db.Exec(`INSERT INTO programs (id, brand_id, slug, name, reward, stamps_required, style, texts, created_by)
		VALUES (gen_random_uuid(), gen_random_uuid(), 'northwind', 'Card', 'Coffee', 8, '{"version":1,"background":"#123456","shape":"square"}', '{}', gen_random_uuid())`).Error
	if err != nil {
		t.Fatal(err)
	}
	run("000002_card_look.up.sql")
	var raw string
	if err := db.Raw("SELECT style FROM programs").Scan(&raw).Error; err != nil {
		t.Fatal(err)
	}
	var style map[string]any
	if err := json.Unmarshal([]byte(raw), &style); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{
		"background": "#123456", "shape": "square", "stamp_mark": "icon", "icon": "star", "backdrop": "color", "logo_background": "#123456",
	} {
		if style[key] != want {
			t.Errorf("%s = %v, want %v", key, style[key], want)
		}
	}
}
