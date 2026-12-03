// Package config reads the service configuration from the environment.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Providers lists the generation providers the service can use for images,
// videos, voice and subtitles. An empty value means a kind of generation is
// not configured.
var Providers = []string{"openai"}

// CutoutProviders lists the providers that can remove an image's
// background.
var CutoutProviders = []string{"removebg"}

// RemoveBGSizes are the output resolutions remove.bg offers.
var RemoveBGSizes = []string{"auto", "preview", "full", "50MP"}

// Config is the validated configuration of the AI service.
type Config struct {
	Port         string
	DatabaseURL  string
	KafkaBrokers []string
	JWTSecret    string
	// ResultDir holds the generated files.
	ResultDir string
	// ImageProvider, VideoProvider, VoiceProvider, SubtitleProvider and
	// CutoutProvider name the provider of each kind of generation, or are
	// empty when it is not configured.
	ImageProvider    string
	VideoProvider    string
	VoiceProvider    string
	SubtitleProvider string
	CutoutProvider   string
	OpenAI           OpenAI
	RemoveBG         RemoveBG
	// FFmpegPath is the FFmpeg program that takes the sound out of a file
	// before it is transcribed.
	FFmpegPath string
	// Workers is how many jobs run at once.
	Workers int
	// JobTimeout caps one generation.
	JobTimeout time.Duration
	// Assistant configures the assistant; it is off without an API key.
	Assistant Assistant
}

// Assistant configures the assistant, which is backed by the Claude API.
type Assistant struct {
	// APIKey is the Claude API key. Empty means the assistant is not
	// configured.
	APIKey string
	// BaseURL is the Claude API's address, empty for the real one.
	BaseURL string
	// Model is the Claude model asked.
	Model string
	// Timeout caps one turn: the answers from Claude and the MCP calls
	// between them.
	Timeout time.Duration
	// MCPServers are the MCP servers whose tools the assistant may use.
	MCPServers []MCPServer
	// MCPTimeout caps one call to an MCP server.
	MCPTimeout time.Duration
}

// MCPServer is an MCP server reached over streamable HTTP.
type MCPServer struct {
	// Name names the server in its tools' names: mcp__<name>__<tool>.
	Name string `json:"name"`
	// URL is the server's MCP endpoint.
	URL string `json:"url"`
	// Headers are sent with every request, for example an Authorization
	// header with the server's token.
	Headers map[string]string `json:"headers"`
}

// MaxMCPServers caps the configured MCP servers.
const MaxMCPServers = 16

// mcpServerName keeps a server's name short and free of the "__" that
// separates the parts of a tool name.
var mcpServerName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// OpenAI configures the OpenAI provider.
type OpenAI struct {
	APIKey     string
	BaseURL    string
	ImageModel string
	VideoModel string
	VoiceModel string
	// SubtitleModel transcribes; it must answer in SRT and WebVTT.
	SubtitleModel string
}

// RemoveBG configures the remove.bg provider, which removes the background
// of images.
type RemoveBG struct {
	APIKey  string
	BaseURL string
	// Size is the output resolution asked for, one of RemoveBGSizes.
	Size string
}

// Load reads the configuration and fails when a required value is missing.
func Load() (*Config, error) {
	cfg := &Config{
		Port:             env("PORT", "8087"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		KafkaBrokers:     splitList(env("KAFKA_BROKERS", "localhost:29092")),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		ResultDir:        os.Getenv("RESULT_DIR"),
		ImageProvider:    strings.TrimSpace(os.Getenv("IMAGE_PROVIDER")),
		VideoProvider:    strings.TrimSpace(os.Getenv("VIDEO_PROVIDER")),
		VoiceProvider:    strings.TrimSpace(os.Getenv("VOICE_PROVIDER")),
		SubtitleProvider: strings.TrimSpace(os.Getenv("SUBTITLE_PROVIDER")),
		CutoutProvider:   strings.TrimSpace(os.Getenv("CUTOUT_PROVIDER")),
		OpenAI: OpenAI{
			APIKey:        strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
			BaseURL:       strings.TrimRight(env("OPENAI_BASE_URL", "https://api.openai.com/v1"), "/"),
			ImageModel:    env("OPENAI_IMAGE_MODEL", "gpt-image-1"),
			VideoModel:    env("OPENAI_VIDEO_MODEL", "sora-2"),
			VoiceModel:    env("OPENAI_VOICE_MODEL", "gpt-4o-mini-tts"),
			SubtitleModel: env("OPENAI_SUBTITLE_MODEL", "whisper-1"),
		},
		RemoveBG: RemoveBG{
			APIKey:  strings.TrimSpace(os.Getenv("REMOVEBG_API_KEY")),
			BaseURL: strings.TrimRight(env("REMOVEBG_BASE_URL", "https://api.remove.bg/v1.0"), "/"),
			Size:    env("REMOVEBG_SIZE", "auto"),
		},
		FFmpegPath: env("FFMPEG_PATH", "ffmpeg"),
		Assistant: Assistant{
			APIKey:  strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")),
			BaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("ANTHROPIC_BASE_URL")), "/"),
			Model:   env("ASSISTANT_MODEL", "claude-opus-5-5"),
		},
	}
	var err error
	if cfg.Workers, err = positive("AI_WORKERS", 2, 16); err != nil {
		return nil, err
	}
	minutes, err := positive("JOB_TIMEOUT_MINUTES", 20, 24*60)
	if err != nil {
		return nil, err
	}
	cfg.JobTimeout = time.Duration(minutes) * time.Minute
	if minutes, err = positive("ASSISTANT_TIMEOUT_MINUTES", 5, 60); err != nil {
		return nil, err
	}
	cfg.Assistant.Timeout = time.Duration(minutes) * time.Minute
	seconds, err := positive("MCP_TIMEOUT_SECONDS", 60, 600)
	if err != nil {
		return nil, err
	}
	cfg.Assistant.MCPTimeout = time.Duration(seconds) * time.Second
	if cfg.Assistant.MCPServers, err = mcpServers(os.Getenv("MCP_SERVERS")); err != nil {
		return nil, err
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET is required and must be at least 32 characters")
	}
	if len(cfg.KafkaBrokers) == 0 {
		return nil, errors.New("KAFKA_BROKERS must list at least one broker")
	}
	if cfg.ResultDir == "" {
		return nil, errors.New("RESULT_DIR is required")
	}
	usesOpenAI := false
	for _, p := range []struct{ key, value string }{
		{"IMAGE_PROVIDER", cfg.ImageProvider},
		{"VIDEO_PROVIDER", cfg.VideoProvider},
		{"VOICE_PROVIDER", cfg.VoiceProvider},
		{"SUBTITLE_PROVIDER", cfg.SubtitleProvider},
	} {
		if p.value != "" && !slices.Contains(Providers, p.value) {
			return nil, fmt.Errorf("%s must be empty or one of %s, got %q", p.key, strings.Join(Providers, ", "), p.value)
		}
		usesOpenAI = usesOpenAI || p.value == "openai"
	}
	if usesOpenAI && cfg.OpenAI.APIKey == "" {
		return nil, errors.New("OPENAI_API_KEY is required when a provider is openai")
	}
	if cfg.CutoutProvider != "" && !slices.Contains(CutoutProviders, cfg.CutoutProvider) {
		return nil, fmt.Errorf("CUTOUT_PROVIDER must be empty or one of %s, got %q", strings.Join(CutoutProviders, ", "), cfg.CutoutProvider)
	}
	if cfg.CutoutProvider == "removebg" && cfg.RemoveBG.APIKey == "" {
		return nil, errors.New("REMOVEBG_API_KEY is required when CUTOUT_PROVIDER is removebg")
	}
	if !slices.Contains(RemoveBGSizes, cfg.RemoveBG.Size) {
		return nil, fmt.Errorf("REMOVEBG_SIZE must be one of %s, got %q", strings.Join(RemoveBGSizes, ", "), cfg.RemoveBG.Size)
	}
	if !strings.HasPrefix(cfg.RemoveBG.BaseURL, "https://") && !strings.HasPrefix(cfg.RemoveBG.BaseURL, "http://") {
		return nil, fmt.Errorf("REMOVEBG_BASE_URL must be an http or https URL, got %q", cfg.RemoveBG.BaseURL)
	}
	if !strings.HasPrefix(cfg.OpenAI.BaseURL, "https://") && !strings.HasPrefix(cfg.OpenAI.BaseURL, "http://") {
		return nil, fmt.Errorf("OPENAI_BASE_URL must be an http or https URL, got %q", cfg.OpenAI.BaseURL)
	}
	if b := cfg.Assistant.BaseURL; b != "" && !strings.HasPrefix(b, "https://") && !strings.HasPrefix(b, "http://") {
		return nil, fmt.Errorf("ANTHROPIC_BASE_URL must be an http or https URL, got %q", b)
	}
	return cfg, nil
}

// mcpServers reads MCP_SERVERS, a JSON array of servers:
// [{"name": "docs", "url": "https://…/mcp", "headers": {"Authorization": "Bearer …"}}].
func mcpServers(raw string) ([]MCPServer, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var servers []MCPServer
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&servers); err != nil {
		return nil, fmt.Errorf("MCP_SERVERS must be a JSON array of {name, url, headers}: %w", err)
	}
	if len(servers) > MaxMCPServers {
		return nil, fmt.Errorf("MCP_SERVERS may list at most %d servers", MaxMCPServers)
	}
	seen := map[string]bool{}
	for i, s := range servers {
		// The name and the longest tool names must fit Claude's 64
		// characters with the mcp__ prefix and the separator.
		if len(s.Name) > 20 || !mcpServerName.MatchString(s.Name) {
			return nil, fmt.Errorf("MCP_SERVERS[%d]: name must be 1 to 20 lowercase letters, digits and single hyphens, got %q", i, s.Name)
		}
		if seen[s.Name] {
			return nil, fmt.Errorf("MCP_SERVERS[%d]: name %q is used twice", i, s.Name)
		}
		seen[s.Name] = true
		u, err := url.Parse(s.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("MCP_SERVERS[%d] (%s): url must be an http or https URL", i, s.Name)
		}
		for k := range s.Headers {
			if k == "" || strings.ContainsAny(k, " :\r\n") {
				return nil, fmt.Errorf("MCP_SERVERS[%d] (%s): header name %q is not valid", i, s.Name, k)
			}
		}
	}
	return servers, nil
}

// positive reads a whole number from 1 to max.
func positive(key string, fallback, max int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("%s must be a whole number from 1 to %d, got %q", key, max, v)
	}
	return n, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
