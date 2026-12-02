package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	base := map[string]string{
		"DATABASE_URL": "postgres://ai@localhost/ai",
		"JWT_SECRET":   strings.Repeat("s", 32),
		"RESULT_DIR":   "/tmp/results",
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
		check   func(t *testing.T, cfg *Config)
	}{
		{"defaults: nothing configured", nil, "", func(t *testing.T, cfg *Config) {
			if cfg.ImageProvider != "" || cfg.VideoProvider != "" || cfg.VoiceProvider != "" || cfg.SubtitleProvider != "" {
				t.Fatalf("providers = %q %q %q, want none", cfg.ImageProvider, cfg.VideoProvider, cfg.VoiceProvider)
			}
			if cfg.Workers != 2 || cfg.JobTimeout != 20*time.Minute || cfg.Port != "8087" {
				t.Fatalf("config = %+v", cfg)
			}
			if cfg.OpenAI.BaseURL != "https://api.openai.com/v1" || cfg.OpenAI.ImageModel != "gpt-image-1" || cfg.OpenAI.SubtitleModel != "whisper-1" || cfg.FFmpegPath != "ffmpeg" {
				t.Fatalf("openai = %+v", cfg.OpenAI)
			}
		}},
		{"openai with a key", map[string]string{"IMAGE_PROVIDER": "openai", "VOICE_PROVIDER": "openai", "OPENAI_API_KEY": "sk-test", "OPENAI_BASE_URL": "http://localhost:9999/v1/"}, "", func(t *testing.T, cfg *Config) {
			if cfg.ImageProvider != "openai" || cfg.VoiceProvider != "openai" || cfg.VideoProvider != "" {
				t.Fatalf("providers = %q %q %q", cfg.ImageProvider, cfg.VideoProvider, cfg.VoiceProvider)
			}
			if cfg.OpenAI.BaseURL != "http://localhost:9999/v1" {
				t.Fatalf("base URL = %q, want the trailing slash trimmed", cfg.OpenAI.BaseURL)
			}
		}},
		{"subtitles with openai", map[string]string{"SUBTITLE_PROVIDER": "openai", "OPENAI_API_KEY": "sk-test", "FFMPEG_PATH": "/usr/bin/ffmpeg"}, "", func(t *testing.T, cfg *Config) {
			if cfg.SubtitleProvider != "openai" || cfg.FFmpegPath != "/usr/bin/ffmpeg" {
				t.Fatalf("subtitles = %q with %q", cfg.SubtitleProvider, cfg.FFmpegPath)
			}
		}},
		{"assistant off by default", nil, "", func(t *testing.T, cfg *Config) {
			if cfg.Assistant.APIKey != "" || cfg.Assistant.Model != "claude-opus-5-5" || cfg.Assistant.Timeout != 5*time.Minute || cfg.Assistant.BaseURL != "" {
				t.Fatalf("assistant = %+v", cfg.Assistant)
			}
		}},
		{"assistant with a key", map[string]string{"ANTHROPIC_API_KEY": " sk-ant-test ", "ANTHROPIC_BASE_URL": "http://localhost:9998/", "ASSISTANT_TIMEOUT_MINUTES": "2"}, "", func(t *testing.T, cfg *Config) {
			if cfg.Assistant.APIKey != "sk-ant-test" || cfg.Assistant.BaseURL != "http://localhost:9998" || cfg.Assistant.Timeout != 2*time.Minute {
				t.Fatalf("assistant = %+v", cfg.Assistant)
			}
		}},
		{"assistant base URL not http", map[string]string{"ANTHROPIC_BASE_URL": "localhost:9998"}, "ANTHROPIC_BASE_URL", nil},
		{"assistant timeout too long", map[string]string{"ASSISTANT_TIMEOUT_MINUTES": "61"}, "ASSISTANT_TIMEOUT_MINUTES", nil},
		{"openai without a key", map[string]string{"VIDEO_PROVIDER": "openai"}, "OPENAI_API_KEY", nil},
		{"subtitles without a key", map[string]string{"SUBTITLE_PROVIDER": "openai"}, "OPENAI_API_KEY", nil},
		{"unknown subtitle provider", map[string]string{"SUBTITLE_PROVIDER": "ears"}, "SUBTITLE_PROVIDER", nil},
		{"unknown provider", map[string]string{"IMAGE_PROVIDER": "dreams"}, "IMAGE_PROVIDER", nil},
		{"base URL not http", map[string]string{"OPENAI_BASE_URL": "ftp://x"}, "OPENAI_BASE_URL", nil},
		{"no result directory", map[string]string{"RESULT_DIR": ""}, "RESULT_DIR", nil},
		{"short secret", map[string]string{"JWT_SECRET": "short"}, "JWT_SECRET", nil},
		{"no workers", map[string]string{"AI_WORKERS": "0"}, "AI_WORKERS", nil},
		{"timeout not a number", map[string]string{"JOB_TIMEOUT_MINUTES": "soon"}, "JOB_TIMEOUT_MINUTES", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range base {
				t.Setenv(k, v)
			}
			for _, k := range []string{"PORT", "AI_WORKERS", "JOB_TIMEOUT_MINUTES", "IMAGE_PROVIDER", "VIDEO_PROVIDER", "VOICE_PROVIDER", "SUBTITLE_PROVIDER", "OPENAI_API_KEY", "OPENAI_BASE_URL", "OPENAI_IMAGE_MODEL", "OPENAI_SUBTITLE_MODEL", "FFMPEG_PATH", "ANTHROPIC_API_KEY", "ANTHROPIC_BASE_URL", "ASSISTANT_MODEL", "ASSISTANT_TIMEOUT_MINUTES"} {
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
			tt.check(t, cfg)
		})
	}
}
