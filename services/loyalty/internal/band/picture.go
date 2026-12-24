package band

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io"
)

// The most a brand's picture may take to read. The web app makes pictures of
// at most 2304 by 885 pixels, for backgrounds.
const (
	MaxPictureBytes  = 8 << 20
	MaxPicturePixels = 4_000_000
)

// What ReadPicture can find wrong with a file.
var (
	ErrNotPNG          = errors.New("band: the picture is not a PNG file")
	ErrPictureTooLarge = errors.New("band: the picture is too large")
)

// ReadPicture decodes a picture a brand uploaded. It looks at the size in
// bytes and in pixels first, since a small file can unpack to a huge image.
func ReadPicture(file io.Reader) (image.Image, error) {
	data, err := io.ReadAll(io.LimitReader(file, MaxPictureBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxPictureBytes {
		return nil, ErrPictureTooLarge
	}
	header, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotPNG
	}
	// The decoder has already refused sizes that do not fit an int.
	if header.Width*header.Height > MaxPicturePixels {
		return nil, ErrPictureTooLarge
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotPNG
	}
	return picture, nil
}
