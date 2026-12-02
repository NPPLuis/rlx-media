package timeline

import (
	"fmt"

	"github.com/google/uuid"
)

// Source is what the timeline rules need to know about a file a clip uses:
// its kind (MediaVideo, MediaAudio or MediaImage) and what FFprobe found in
// it. A nil detail was not probed.
type Source struct {
	Kind       string
	DurationMS *int64
	Width      *int
	Height     *int
	HasVideo   *bool
	HasAudio   *bool
}

// ResourceIDs returns the distinct files the document's clips use, in the
// order they first appear. Parse has checked every ID.
func ResourceIDs(doc *Document) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	var ids []uuid.UUID
	for _, track := range doc.Tracks {
		for _, item := range track.Items {
			id, err := uuid.Parse(item.ResourceID)
			if item.Type != TypeClip || err != nil || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// CheckSources checks every clip of a parsed document against the files it
// uses: the file must be one of sources (the brand's media), the clip's
// media must be what the file is, the file must hold what the track plays,
// and a video or sound clip must end within its file.
func CheckSources(doc *Document, sources map[uuid.UUID]Source) Errors {
	c := &checker{errs: Errors{}}
	for i, track := range doc.Tracks {
		for j, item := range track.Items {
			if item.Type != TypeClip {
				continue
			}
			c.source(fmt.Sprintf("document.tracks[%d].items[%d]", i, j), track.Kind, item, sources)
		}
	}
	if len(c.errs) == 0 {
		return nil
	}
	return c.errs
}

var mediaNames = map[string]string{
	MediaVideo: "a video",
	MediaAudio: "an audio file",
	MediaImage: "an image",
}

func (c *checker) source(path, trackKind string, item Item, sources map[uuid.UUID]Source) {
	id, _ := uuid.Parse(item.ResourceID)
	src, ok := sources[id]
	if !ok {
		c.fail(path+".resource_id", "must be a video, audio or image file of the brand's media library")
		return
	}
	if item.Media != src.Kind {
		c.fail(path+".media", "must be "+src.Kind+": the file is "+mediaNames[src.Kind])
		return
	}
	if src.Kind == MediaImage {
		if src.Width == nil || src.Height == nil {
			c.fail(path+".resource_id", "the image could not be read; upload it again")
		}
		return
	}
	if src.DurationMS == nil {
		c.fail(path+".resource_id", "the file has no known length; upload it again")
		return
	}
	if src.Kind == MediaVideo {
		if trackKind == KindVideo && !isTrue(src.HasVideo) {
			c.fail(path+".resource_id", "the video has no picture")
			return
		}
		if trackKind == KindAudio && !isTrue(src.HasAudio) {
			c.fail(path+".resource_id", "the video has no sound")
			return
		}
	}
	if end := item.Offset + item.End - item.Start; end > *src.DurationMS {
		c.fail(path+".end", fmt.Sprintf("goes past the end of the file: offset plus length must be at most %d", *src.DurationMS))
	}
}

func isTrue(b *bool) bool { return b != nil && *b }
