package services

import (
	"bytes"
	"container/list"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"regexp"
	"runtime"
	"strconv"
	"sync"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/band"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// The pictures of a card. A name says all that a picture shows besides the
// look of the program, so its address can be cached for good.
const (
	// PictureLogo is the square logo Google Wallet asks for.
	PictureLogo = "logo.png"
	// PictureWideLogo is the logo as it stands in the corner of the card on
	// its web page and in Apple Wallet.
	PictureWideLogo = "wide-logo.png"
)

const (
	logoSide       = 660
	wideLogoWidth  = 480
	wideLogoHeight = 150
)

// bandPattern matches the band of a card with so many stamps out of so many:
// hero for Google Wallet and strip, lower, for the web page.
var bandPattern = regexp.MustCompile(`^(hero|strip)-([0-9]|1[0-2])-of-([3-9]|1[0-2])\.png$`)

// HeroPicture names the band Google Wallet shows for a card.
func HeroPicture(filled, required int) string {
	return fmt.Sprintf("hero-%d-of-%d.png", filled, required)
}

// look is how a card looks: a style with the images it uses, ready to be
// drawn.
type look struct {
	style    band.Style
	behind   color.RGBA // behind the logo
	logo     image.Image
	pictures band.Pictures
}

// newLook reads the images the style uses with open, which returns nil for an
// image the brand did not give. The card is then drawn without it: a stamp
// shows the icon, an empty place its outline and the band the card's color.
func newLook(style models.Style, open func(kind string) (image.Image, error)) (*look, error) {
	l := &look{style: band.Style{
		OverlayOpacity: float64(style.OverlayOpacity) / 100,
		Shape:          band.Shape(style.Shape),
		Icon:           style.Icon,
		EmptyKind:      band.EmptyKind(style.EmptySlot),
		Rows:           map[string]int{"auto": band.AutoRows, "one": 1, "two": 2}[style.Rows],
		Align:          band.Align(style.Align),
		Scale:          float64(style.Size) / 100,
	}}
	var err error
	for _, c := range []struct {
		hex string
		to  *color.RGBA
	}{
		{style.Background, &l.style.Background},
		{style.Stamp, &l.style.Stamp},
		{style.Empty, &l.style.Empty},
		{style.Overlay, &l.style.Overlay},
		{style.LogoBackground, &l.behind},
	} {
		if *c.to, err = band.Hex(c.hex); err != nil {
			return nil, err
		}
	}

	if l.logo, err = open(models.ImageLogo); err != nil {
		return nil, err
	}
	switch style.StampMark {
	case "logo":
		l.pictures.Stamp = l.logo
	case "image":
		if l.pictures.Stamp, err = open(models.ImageStamp); err != nil {
			return nil, err
		}
	}
	if style.EmptySlot == "image" {
		l.style.EmptyKind = band.EmptyPicture
		if l.pictures.Empty, err = open(models.ImageEmpty); err != nil {
			return nil, err
		}
		if l.pictures.Empty == nil {
			l.style.EmptyKind = band.EmptyOutline
		}
	}
	if style.Backdrop == "image" {
		if l.pictures.Background, err = open(models.ImageBackground); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// band draws the band of a card with so many stamps out of so many.
func (l *look) band(size band.Size, filled, required int) (image.Image, error) {
	b, err := band.New(size, l.style, l.pictures, required)
	if err != nil {
		return nil, err
	}
	return b.Draw(filled), nil
}

// draw makes the picture with a name, or returns ErrPictureNotFound when
// there is none with it.
func (l *look) draw(name string) (image.Image, error) {
	switch name {
	case PictureLogo:
		return band.Logo(logoSide, l.style, l.behind, l.logo)
	case PictureWideLogo:
		return band.WideLogo(wideLogoWidth, wideLogoHeight, l.style, l.behind, l.logo)
	}
	size, filled, required, ok := parseBand(name)
	if !ok {
		return nil, ErrPictureNotFound
	}
	return l.band(size, filled, required)
}

func parseBand(name string) (size band.Size, filled, required int, ok bool) {
	match := bandPattern.FindStringSubmatch(name)
	if match == nil {
		return size, 0, 0, false
	}
	size = band.Google
	if match[1] == "strip" {
		size = band.Apple3x
	}
	filled, _ = strconv.Atoi(match[2])
	required, _ = strconv.Atoi(match[3])
	return size, filled, required, filled <= required
}

// pictureExists reports whether a card can have a picture with this name.
func pictureExists(name string) bool {
	_, _, _, ok := parseBand(name)
	return ok || name == PictureLogo || name == PictureWideLogo
}

// drawing is held while a picture is drawn, so a burst of requests for new
// pictures cannot take every processor from the rest of the service.
var drawing = make(chan struct{}, max(1, runtime.GOMAXPROCS(0)-1))

// toPNG draws a picture and encodes it.
func toPNG(draw func() (image.Image, error)) ([]byte, error) {
	drawing <- struct{}{}
	defer func() { <-drawing }()
	picture, err := draw()
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// maxDrawn is how many bytes of pictures are kept in memory: the bands of
// some hundred programs, or of a few dozen with a photo behind the stamps.
const maxDrawn = 64 << 20

// drawnCache keeps the pictures that were asked for last. Several requests for
// one that is not there yet wait for a single drawing.
type drawnCache struct {
	max int

	mu    sync.Mutex
	size  int
	order *list.List // of *drawn, the most recently used first
	items map[string]*list.Element
}

type drawn struct {
	key  string
	once sync.Once
	data []byte
	err  error
	size int // as counted in the cache, 0 until the picture is drawn
}

var errNotDrawn = errors.New("the picture was not drawn")

func newDrawnCache(max int) *drawnCache {
	return &drawnCache{max: max, order: list.New(), items: map[string]*list.Element{}}
}

// get returns what is kept under key, or what draw makes. The key must name
// everything the picture depends on. A failure is not kept.
func (c *drawnCache) get(key string, draw func() ([]byte, error)) ([]byte, error) {
	c.mu.Lock()
	item, ok := c.items[key]
	if ok {
		c.order.MoveToFront(item)
	} else {
		item = c.order.PushFront(&drawn{key: key})
		c.items[key] = item
	}
	c.mu.Unlock()

	d := item.Value.(*drawn)
	d.once.Do(func() {
		// Holds for those who wait here too, should draw panic.
		d.err = errNotDrawn
		defer c.settle(item)
		d.data, d.err = draw()
	})
	return d.data, d.err
}

// settle counts a finished drawing and drops the ones used longest ago until
// the rest fits.
func (c *drawnCache) settle(item *list.Element) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := item.Value.(*drawn)
	if c.items[d.key] != item {
		return // dropped while it was being drawn
	}
	if d.err != nil {
		c.order.Remove(item)
		delete(c.items, d.key)
		return
	}
	d.size = len(d.data)
	c.size += d.size
	for c.size > c.max {
		old := c.order.Remove(c.order.Back()).(*drawn)
		delete(c.items, old.key)
		c.size -= old.size
	}
}
