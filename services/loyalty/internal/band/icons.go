package band

import (
	"embed"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// The icons are lucide's, the set the web app uses, under the same names and
// the license in icons/LICENSE. Each is drawn white on black, 256 pixels wide;
// white is where the stamp's ink goes. To add one, add its file.
//
//go:embed icons/*.png
var iconFiles embed.FS

// Icons returns the names of the ready-made stamps, sorted.
func Icons() []string {
	files, err := iconFiles.ReadDir("icons")
	if err != nil {
		panic(err) // embedded, so it is there
	}
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = strings.TrimSuffix(f.Name(), ".png")
	}
	return names
}

func loadIcon(name string) (*image.Alpha, error) {
	if !slices.Contains(Icons(), name) {
		return nil, fmt.Errorf("band: unknown icon %q", name)
	}
	file, err := iconFiles.Open("icons/" + name + ".png")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("band: icon %q: %w", name, err)
	}
	gray, ok := img.(*image.Gray)
	if !ok {
		return nil, fmt.Errorf("band: icon %q is not grayscale", name)
	}
	return &image.Alpha{Pix: gray.Pix, Stride: gray.Stride, Rect: gray.Rect}, nil
}

// scaleMask returns a mask `side` pixels wide and high with src inside box.
func scaleMask(src *image.Alpha, side int, box image.Rectangle) *image.Alpha {
	out := image.NewAlpha(image.Rect(0, 0, side, side))
	xdraw.CatmullRom.Scale(out, box, src, src.Rect, xdraw.Src, nil)
	return out
}
