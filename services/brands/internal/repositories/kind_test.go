package repositories

import (
	"strings"
	"testing"
)

func TestResourceKind(t *testing.T) {
	tests := []struct{ contentType, want string }{
		{"image/png", KindImage},
		{"image/svg+xml", KindImage},
		{"IMAGE/JPEG", KindImage},
		{"video/mp4", KindVideo},
		{"audio/mpeg", KindAudio},
		{"application/ogg", KindAudio},
		{"text/plain; charset=utf-8", KindDocument},
		{"application/pdf", KindDocument},
		{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", KindDocument},
		{"application/vnd.oasis.opendocument.text", KindDocument},
		{"application/msword", KindDocument},
		{"application/zip", KindOther},
		{"application/octet-stream", KindOther},
		{"font/woff2", KindOther},
		{"", KindOther},
	}
	for _, tt := range tests {
		t.Run(tt.contentType, func(t *testing.T) {
			if got := ResourceKind(tt.contentType); got != tt.want {
				t.Fatalf("ResourceKind(%q) = %q, want %q", tt.contentType, got, tt.want)
			}
		})
	}
}

func TestKindConditionCoversEveryKind(t *testing.T) {
	for _, kind := range Kinds {
		cond, args := kindCondition(kind)
		if cond == "" {
			t.Fatalf("no condition for %s", kind)
		}
		if got := strings.Count(cond, "?"); got != len(args) || got == 0 {
			t.Fatalf("condition for %s has %d placeholders and %d arguments", kind, got, len(args))
		}
	}
	if ValidKind("folder") || !ValidKind(KindOther) {
		t.Fatal("ValidKind accepts the wrong kinds")
	}
}
