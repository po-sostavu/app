package command

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"sync/atomic"

	"golang.org/x/image/draw"
)

const MaxPhotoBytes = 960 << 10

var (
	ErrPhoto     = errors.New("invalid photo")
	ErrPhotoBusy = errors.New("busy decoding photo")
)

// Photo contains only validated pixels, never the source file or EXIF.
type Photo struct{ jpeg []byte }

func (p Photo) JPEG() []byte { return p.jpeg }
func (p *Photo) Clear()      { clear(p.jpeg); p.jpeg = nil }

// PhotoReader bounds peak decoder memory in this process. Provider quotas are
// independent and must be enforced across all application instances.
type PhotoReader struct{ busy atomic.Bool }

func (d *PhotoReader) Read(mime string, data []byte) (Photo, error) {
	if len(data) == 0 || len(data) > MaxPhotoBytes {
		return Photo{}, ErrPhoto
	}
	if !d.busy.CompareAndSwap(false, true) {
		return Photo{}, ErrPhotoBusy
	}
	defer d.busy.Store(false)
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || kind != "jpeg" && kind != "png" || "image/"+kind != mime ||
		cfg.Width < 200 || cfg.Height < 200 || max(cfg.Width, cfg.Height) < 480 ||
		max(cfg.Width, cfg.Height) > 2400 || cfg.Width*cfg.Height > 3600000 {
		return Photo{}, ErrPhoto
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() != cfg.Width || img.Bounds().Dy() != cfg.Height {
		return Photo{}, ErrPhoto
	}
	if !hasContrast(img) {
		return Photo{}, ErrPhoto
	}
	var b bytes.Buffer
	if jpeg.Encode(&b, forRecognition(img), &jpeg.Options{Quality: 90}) != nil || b.Len() > 3<<20 {
		return Photo{}, ErrPhoto
	}
	return Photo{jpeg: b.Bytes()}, nil
}

// Enlarge small label crops before JPEG encoding. Larger photos keep their
// native resolution. Cap the source area to bound the resampler's scratch space.
func forRecognition(src image.Image) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	long := max(w, h)
	if long >= 960 || w*h > 480000 {
		return src
	}
	const target = 1440
	dst := image.NewRGBA(image.Rect(0, 0, (w*target+long/2)/long, (h*target+long/2)/long))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Src, nil)
	return dst
}

// A smooth shadow on an empty bottle can span most of the brightness range.
// Look for multiple local edges instead. OCR still decides legibility.
func hasContrast(m image.Image) bool {
	bounds := m.Bounds()
	luma := func(x, y int) int {
		r, g, b, _ := m.At(x, y).RGBA()
		return int((299*r + 587*g + 114*b) / 1000)
	}
	edges := 0
	for y := bounds.Min.Y + 4; y < bounds.Max.Y; y += 4 {
		for x := bounds.Min.X + 4; x < bounds.Max.X; x += 4 {
			a, b, c := luma(x, y), luma(x-4, y), luma(x, y-4)
			if max(a, b, c)-min(a, b, c) > 4096 {
				edges++
				if edges == 8 {
					return true
				}
			}
		}
	}
	return false
}
