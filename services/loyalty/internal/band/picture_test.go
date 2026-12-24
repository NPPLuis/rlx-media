package band

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func encoded(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// claiming rewrites the size in a PNG's header, as a file made to use up the
// server's memory would.
func claiming(file []byte, w, h uint32) []byte {
	out := bytes.Clone(file)
	// 8 bytes of signature, 4 of length and 4 of type come before the size.
	binary.BigEndian.PutUint32(out[16:], w)
	binary.BigEndian.PutUint32(out[20:], h)
	binary.BigEndian.PutUint32(out[29:], crc32.ChecksumIEEE(out[12:29]))
	return out
}

func TestReadPicture(t *testing.T) {
	small := encoded(t, 40, 30)
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 40, 30)), nil); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		file []byte
		want error
	}{
		{"a PNG", small, nil},
		{"the largest background", encoded(t, 2304, 885), nil},
		{"a JPEG", photo.Bytes(), ErrNotPNG},
		{"an empty file", nil, ErrNotPNG},
		{"half a PNG", small[:len(small)/2], ErrNotPNG},
		{"too many pixels", claiming(small, 2001, 2000), ErrPictureTooLarge},
		{"far too many pixels", claiming(small, 100_000, 100_000), ErrPictureTooLarge},
		{"a size made to overflow", claiming(small, 1<<31-1, 1<<31-1), ErrNotPNG},
		{"too many bytes", append(bytes.Clone(small), make([]byte, MaxPictureBytes)...), ErrPictureTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			picture, err := ReadPicture(bytes.NewReader(tt.file))
			if !errors.Is(err, tt.want) || (err == nil) != (picture != nil) {
				t.Errorf("picture %v, error %v, want %v", picture != nil, err, tt.want)
			}
		})
	}
}
