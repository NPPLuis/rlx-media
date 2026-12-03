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
		{"cutouts off by default", nil, "", func(t *testing.T, cfg *Config) {
			if cfg.CutoutProvider != "" || cfg.RemoveBG.BaseURL != "https://api.remove.bg/v1.0" || cfg.RemoveBG.Size != "auto" {
				t.Fatalf("cutout = %q, removebg = %+v", cfg.CutoutProvider, cfg.RemoveBG)
			}
		}},
		{"cutouts with remove.bg", map[string]string{"CUTOUT_PROVIDER": "removebg", "REMOVEBG_API_KEY": " rbg-test ", "REMOVEBG_BASE_URL": "http://localhost:9997/v1.0/", "REMOVEBG_SIZE": "preview"}, "", func(t *testing.T, cfg *Config) {
			if cfg.CutoutProvider != "removebg" || cfg.RemoveBG != (RemoveBG{APIKey: "rbg-test", BaseURL: "http://localhost:9997/v1.0", Size: "preview"}) {
				t.Fatalf("cutout = %q, removebg = %+v", cfg.CutoutProvider, cfg.RemoveBG)
			}
		}},
		{"cutouts without a key", map[string]string{"CUTOUT_PROVIDER": "removebg"}, "REMOVEBG_API_KEY", nil},
		{"cutouts with openai", map[string]string{"CUTOUT_PROVIDER": "openai", "OPENAI_API_KEY": "sk-test"}, "CUTOUT_PROVIDER", nil},
		{"remove.bg for images", map[string]string{"IMAGE_PROVIDER": "removebg", "REMOVEBG_API_KEY": "k"}, "IMAGE_PROVIDER", nil},
		{"unknown remove.bg size", map[string]string{"REMOVEBG_SIZE": "huge"}, "REMOVEBG_SIZE", nil},
		{"remove.bg base URL not http", map[string]string{"REMOVEBG_BASE_URL": "api.remove.bg"}, "REMOVEBG_BASE_URL", nil},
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
		{"no MCP servers by default", nil, "", func(t *testing.T, cfg *Config) {
			if len(cfg.Assistant.MCPServers) != 0 || cfg.Assistant.MCPTimeout != time.Minute {
				t.Fatalf("mcp = %+v, %v", cfg.Assistant.MCPServers, cfg.Assistant.MCPTimeout)
			}
		}},
		{"MCP servers", map[string]string{"MCP_SERVERS": `[{"name":"docs","url":"https://docs.example/mcp","headers":{"Authorization":"Bearer t"}},{"name":"stock-photos","url":"http://localhost:9000/mcp"}]`, "MCP_TIMEOUT_SECONDS": "30"}, "", func(t *testing.T, cfg *Config) {
			s := cfg.Assistant.MCPServers
			if len(s) != 2 || s[0].Name != "docs" || s[0].Headers["Authorization"] != "Bearer t" || s[1].URL != "http://localhost:9000/mcp" || cfg.Assistant.MCPTimeout != 30*time.Second {
				t.Fatalf("mcp = %+v, %v", s, cfg.Assistant.MCPTimeout)
			}
		}},
		{"MCP servers not JSON", map[string]string{"MCP_SERVERS": "docs=https://docs.example"}, "MCP_SERVERS", nil},
		{"MCP server unknown field", map[string]string{"MCP_SERVERS": `[{"name":"docs","url":"https://d.example","token":"x"}]`}, "MCP_SERVERS", nil},
		{"MCP server name with underscores", map[string]string{"MCP_SERVERS": `[{"name":"my__docs","url":"https://d.example"}]`}, "name", nil},
		{"MCP server name too long", map[string]string{"MCP_SERVERS": `[{"name":"` + strings.Repeat("a", 21) + `","url":"https://d.example"}]`}, "name", nil},
		{"MCP server name twice", map[string]string{"MCP_SERVERS": `[{"name":"docs","url":"https://a.example"},{"name":"docs","url":"https://b.example"}]`}, "used twice", nil},
		{"MCP server URL not http", map[string]string{"MCP_SERVERS": `[{"name":"docs","url":"ws://d.example"}]`}, "url", nil},
		{"MCP server bad header", map[string]string{"MCP_SERVERS": `[{"name":"docs","url":"https://d.example","headers":{"Bad Header":"x"}}]`}, "header", nil},
		{"MCP timeout too long", map[string]string{"MCP_TIMEOUT_SECONDS": "601"}, "MCP_TIMEOUT_SECONDS", nil},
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
			for _, k := range []string{"PORT", "AI_WORKERS", "JOB_TIMEOUT_MINUTES", "IMAGE_PROVIDER", "VIDEO_PROVIDER", "VOICE_PROVIDER", "SUBTITLE_PROVIDER", "OPENAI_API_KEY", "OPENAI_BASE_URL", "OPENAI_IMAGE_MODEL", "OPENAI_SUBTITLE_MODEL", "FFMPEG_PATH", "ANTHROPIC_API_KEY", "ANTHROPIC_BASE_URL", "ASSISTANT_MODEL", "ASSISTANT_TIMEOUT_MINUTES", "MCP_SERVERS", "MCP_TIMEOUT_SECONDS", "CUTOUT_PROVIDER", "REMOVEBG_API_KEY", "REMOVEBG_BASE_URL", "REMOVEBG_SIZE"} {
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
