package services

import (
	"context"
	"errors"
	"io"
	"os"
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

// fakeMedia stands in for FFprobe and FFmpeg. It answers by the content of
// the file: a file whose content is a key of infos probes as that Info, any
// other file is unreadable. Thumbnails fail when failThumbnails is set.
type fakeMedia struct {
	infos          map[string]media.Info
	failThumbnails bool
	probed         []string
	thumbnailAt    []time.Duration
}

func (m *fakeMedia) Probe(_ context.Context, path string) (*media.Info, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m.probed = append(m.probed, string(raw))
	info, ok := m.infos[string(raw)]
	if !ok {
		return nil, media.ErrUnreadable
	}
	return &info, nil
}

func (m *fakeMedia) Thumbnail(_ context.Context, path string, at time.Duration) ([]byte, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	m.thumbnailAt = append(m.thumbnailAt, at)
	if m.failThumbnails {
		return nil, errors.New("ffmpeg failed")
	}
	return []byte("\xff\xd8\xff thumbnail"), nil
}

func ptr[T any](v T) *T { return &v }

func eqPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func TestUploadMedia(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	ben := f.account(t, "ben@example.com", "Ben Ionescu")
	b := f.brand(t, ana, "Northwind")
	f.invite(t, ana, b.ID, "ben@example.com", models.RoleViewer)

	// The contents start with bytes the sniffer recognizes, so the type
	// comes from the content as it does for real uploads.
	const (
		clip      = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom clip"
		silent    = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom silent"
		song      = "ID3\x04\x00\x00\x00\x00\x00\x00 song"
		empty     = "ID3\x04\x00\x00\x00\x00\x00\x00 no duration"
		photo     = "\x89PNG\r\n\x1a\n photo"
		badPhoto  = "\x89PNG\r\n\x1a\n broken"
		broken    = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom broken"
		vector    = "<svg xmlns='http://www.w3.org/2000/svg'></svg>"
		textNotes = "plain notes"
	)
	f.media.infos = map[string]media.Info{
		clip:   {Duration: 12500 * time.Millisecond, Width: 1080, Height: 1920, HasVideo: true, HasAudio: true},
		silent: {Duration: 400 * time.Millisecond, Width: 640, Height: 360, HasVideo: true},
		song:   {Duration: 200100 * time.Millisecond, HasAudio: true},
		empty:  {HasAudio: true},
		photo:  {Width: 40, Height: 30, HasVideo: true},
	}
	f.drain(t)

	type want struct {
		contentType  string
		durationMS   *int64
		width        *int
		height       *int
		hasVideo     *bool
		hasAudio     *bool
		hasThumbnail bool
	}
	tests := []struct {
		name, file, content string
		want                want
	}{
		{"video", "clip.mp4", clip, want{"video/mp4", ptr(int64(12500)), ptr(1080), ptr(1920), ptr(true), ptr(true), true}},
		{"short silent video", "silent.mp4", silent, want{"video/mp4", ptr(int64(400)), ptr(640), ptr(360), ptr(true), ptr(false), true}},
		{"sound", "song.mp3", song, want{"audio/mpeg", ptr(int64(200100)), nil, nil, ptr(false), ptr(true), false}},
		{"image gets its size only", "photo.png", photo, want{"image/png", nil, ptr(40), ptr(30), nil, nil, false}},
		{"unreadable image is kept", "broken.png", badPhoto, want{"image/png", nil, nil, nil, nil, nil, false}},
		{"svg is not probed", "logo.svg", vector, want{"image/svg+xml", nil, nil, nil, nil, nil, false}},
		{"document is not probed", "notes.txt", textNotes, want{"text/plain; charset=utf-8", nil, nil, nil, nil, nil, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := f.upload(t, ana, b.ID, tt.file, tt.content)
			got := want{r.ContentType, r.DurationMS, r.Width, r.Height, r.HasVideo, r.HasAudio, r.ThumbnailKey != nil}
			if got.contentType != tt.want.contentType || !eqPtr(got.durationMS, tt.want.durationMS) ||
				!eqPtr(got.width, tt.want.width) || !eqPtr(got.height, tt.want.height) ||
				!eqPtr(got.hasVideo, tt.want.hasVideo) || !eqPtr(got.hasAudio, tt.want.hasAudio) ||
				got.hasThumbnail != tt.want.hasThumbnail {
				t.Fatalf("got %s %v %v×%v video %v audio %v thumbnail %v", got.contentType,
					show(got.durationMS), show(got.width), show(got.height), show(got.hasVideo), show(got.hasAudio), got.hasThumbnail)
			}

			evs := f.wantEvents(t, events.TypeResourceAdded)
			var data events.ResourceData
			eventData(t, evs[0], &data)
			if !eqPtr(data.DurationMS, tt.want.durationMS) || !eqPtr(data.Width, tt.want.width) ||
				!eqPtr(data.HasAudio, tt.want.hasAudio) || data.HasThumbnail != tt.want.hasThumbnail {
				t.Fatalf("event data = %+v", data)
			}

			if !tt.want.hasThumbnail {
				_, err := f.resources.OpenThumbnail(ctx, ben, b.ID, r.ID)
				wantErr(t, err, ErrThumbnailNotFound)
				return
			}
			// A viewer may see the thumbnail.
			file, err := f.resources.OpenThumbnail(ctx, ben, b.ID, r.ID)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(file)
			file.Close()
			if !strings.HasPrefix(string(body), "\xff\xd8\xff") {
				t.Fatalf("thumbnail = %q", body)
			}
		})
	}
	// One second in, or the middle of a shorter video.
	if len(f.media.thumbnailAt) != 2 || f.media.thumbnailAt[0] != time.Second || f.media.thumbnailAt[1] != 200*time.Millisecond {
		t.Fatalf("thumbnails taken at %v", f.media.thumbnailAt)
	}
	for _, c := range f.media.probed {
		if c == vector || c == textNotes {
			t.Fatalf("probed %q", c)
		}
	}

	t.Run("unreadable media is refused and leaves nothing", func(t *testing.T) {
		before := len(f.storedFiles(t))
		for _, tc := range []struct{ name, content string }{{"broken.mp4", broken}, {"silence.mp3", empty}} {
			_, err := f.resources.Upload(ctx, ana, b.ID, nil, tc.name, strings.NewReader(tc.content))
			wantErr(t, err, ErrUnreadableMedia)
		}
		if n := len(f.storedFiles(t)); n != before {
			t.Fatalf("stored files = %d, want %d", n, before)
		}
		f.wantEvents(t)
	})

	t.Run("a failed thumbnail keeps the upload", func(t *testing.T) {
		f.media.failThumbnails = true
		defer func() { f.media.failThumbnails = false }()
		r := f.upload(t, ana, b.ID, "clip again.mp4", clip)
		if r.ThumbnailKey != nil || !eqPtr(r.DurationMS, ptr(int64(12500))) {
			t.Fatalf("thumbnail %v, duration %v", r.ThumbnailKey, show(r.DurationMS))
		}
		f.drain(t)
	})

	t.Run("deleting a video removes its thumbnail", func(t *testing.T) {
		r := f.upload(t, ana, b.ID, "short.mp4", clip)
		if r.ThumbnailKey == nil || !f.hasFile(*r.ThumbnailKey) {
			t.Fatal("no stored thumbnail")
		}
		if err := f.resources.Delete(ctx, ana, b.ID, r.ID); err != nil {
			t.Fatal(err)
		}
		if f.hasFile(r.StorageKey) || f.hasFile(*r.ThumbnailKey) {
			t.Fatal("files survived the delete")
		}
		_, err := f.resources.OpenThumbnail(ctx, ana, b.ID, r.ID)
		wantErr(t, err, ErrResourceNotFound)
		f.drain(t)
	})

	t.Run("deleting the brand removes the thumbnails", func(t *testing.T) {
		r := f.upload(t, ana, b.ID, "last.mp4", clip)
		if err := f.brands.Delete(ctx, ana, b.ID); err != nil {
			t.Fatal(err)
		}
		if f.hasFile(*r.ThumbnailKey) {
			t.Fatal("thumbnail survived the brand")
		}
		if left := f.storedFiles(t); len(left) != 0 {
			t.Fatalf("stored files left: %v", left)
		}
	})
}

func show[T any](p *T) any {
	if p == nil {
		return "nil"
	}
	return *p
}

func TestProbeExisting(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := f.account(t, "ana@example.com", "Ana Pop")
	b := f.brand(t, ana, "Northwind")

	const (
		clip     = "\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom clip"
		song     = "ID3\x04\x00\x00\x00\x00\x00\x00 song"
		photo    = "\x89PNG\r\n\x1a\n photo"
		badPhoto = "\x89PNG\r\n\x1a\n broken"
		vector   = "<svg xmlns='http://www.w3.org/2000/svg'></svg>"
		notes    = "plain notes"
	)
	known := map[string]media.Info{
		clip:  {Duration: 3 * time.Second, Width: 640, Height: 360, HasVideo: true, HasAudio: true},
		song:  {Duration: 90 * time.Second, HasAudio: true},
		photo: {Width: 720, Height: 720, HasVideo: true},
	}
	// Upload as the service did before it probed media: nothing is known,
	// so the video and the sound have to be stripped by hand afterwards.
	f.media.infos = known
	videoRow := f.upload(t, ana, b.ID, "clip.mp4", clip)
	songRow := f.upload(t, ana, b.ID, "song.mp3", song)
	f.media.infos = nil
	photoRow := f.upload(t, ana, b.ID, "pattern.png", photo)
	badRow := f.upload(t, ana, b.ID, "broken.png", badPhoto)
	f.upload(t, ana, b.ID, "logo.svg", vector)
	f.upload(t, ana, b.ID, "notes.txt", notes)
	for _, row := range []*repositories.ResourceRow{videoRow, songRow} {
		r, err := f.store.Resources.Find(ctx, b.ID, row.ID)
		if err != nil {
			t.Fatal(err)
		}
		if r.ThumbnailKey != nil {
			f.files.Remove(*r.ThumbnailKey)
		}
		r.DurationMS, r.Width, r.Height, r.HasVideo, r.HasAudio, r.ThumbnailKey = nil, nil, nil, nil, nil, nil
		if err := f.store.Resources.Save(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.resources.AddTag(ctx, ana, b.ID, photoRow.ID, "pattern"); err != nil {
		t.Fatal(err)
	}
	f.drain(t)

	f.media.infos = known
	f.media.probed = nil
	n, err := f.resources.ProbeExisting(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("probed %d files, want 3", n)
	}
	// The SVG and the text file are never probed; the broken image is tried.
	if len(f.media.probed) != 4 || !slices.Contains(f.media.probed, badPhoto) {
		t.Fatalf("probed %q", f.media.probed)
	}

	tests := []struct {
		name       string
		id         uuid.UUID
		durationMS *int64
		width      *int
		thumbnail  bool
	}{
		{"video", videoRow.ID, ptr(int64(3000)), ptr(640), true},
		{"sound", songRow.ID, ptr(int64(90000)), nil, false},
		{"image", photoRow.ID, nil, ptr(720), false},
		{"unreadable image stays", badRow.ID, nil, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := f.store.Resources.Find(ctx, b.ID, tt.id)
			if err != nil {
				t.Fatal(err)
			}
			if !eqPtr(r.DurationMS, tt.durationMS) || !eqPtr(r.Width, tt.width) || (r.ThumbnailKey != nil) != tt.thumbnail {
				t.Fatalf("duration %v, width %v, thumbnail %v", show(r.DurationMS), show(r.Width), r.ThumbnailKey)
			}
			if tt.thumbnail && !f.hasFile(*r.ThumbnailKey) {
				t.Fatal("thumbnail not stored")
			}
		})
	}

	evs := f.wantEvents(t, events.TypeResourceUpdated, events.TypeResourceUpdated, events.TypeResourceUpdated)
	for _, ev := range evs {
		var data events.ResourceData
		eventData(t, ev, &data)
		if data.ResourceID == photoRow.ID && (!eqPtr(data.Width, ptr(720)) || !slices.Equal(data.Tags, []string{"pattern"})) {
			t.Fatalf("image event = %+v", data)
		}
		if data.ResourceID == videoRow.ID && (!eqPtr(data.DurationMS, ptr(int64(3000))) || !data.HasThumbnail) {
			t.Fatalf("video event = %+v", data)
		}
	}

	t.Run("a second run finds nothing new", func(t *testing.T) {
		n, err := f.resources.ProbeExisting(ctx)
		if err != nil || n != 0 {
			t.Fatalf("probed %d, %v", n, err)
		}
		f.wantEvents(t)
	})
}
