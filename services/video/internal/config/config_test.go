package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	base := map[string]string{
		"DATABASE_URL": "postgres://video@localhost/video",
		"JWT_SECRET":   strings.Repeat("s", 32),
		"EXPORT_DIR":   "/tmp/exports",
		"FONT_DIR":     "../../fonts",
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"defaults", nil, ""},
		{"no export directory", map[string]string{"EXPORT_DIR": ""}, "EXPORT_DIR"},
		{"fonts missing", map[string]string{"FONT_DIR": "/nowhere"}, "Geist-Regular.ttf"},
		{"quote in the font directory", map[string]string{"FONT_DIR": "/it's"}, "single quote"},
		{"no workers", map[string]string{"EXPORT_WORKERS": "0"}, "EXPORT_WORKERS"},
		{"too many workers", map[string]string{"EXPORT_WORKERS": "17"}, "EXPORT_WORKERS"},
		{"timeout not a number", map[string]string{"EXPORT_TIMEOUT_MINUTES": "soon"}, "EXPORT_TIMEOUT_MINUTES"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range base {
				t.Setenv(k, v)
			}
			for _, k := range []string{"EXPORT_WORKERS", "EXPORT_TIMEOUT_MINUTES", "FFMPEG_PATH"} {
				t.Setenv(k, "")
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg, err := Load()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want one about %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ExportWorkers != 1 || cfg.ExportTimeout != time.Hour || cfg.FFmpegPath != "ffmpeg" || cfg.ExportDir != "/tmp/exports" {
				t.Fatalf("config = %+v", cfg)
			}
		})
	}
}
