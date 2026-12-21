package command

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func samplePhoto(t *testing.T, w, h int, blank bool) []byte {
	t.Helper()
	var b bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, w, h))
	if !blank {
		for y := 0; y < h/2; y++ {
			img.SetGray(0, y, color.Gray{Y: 200})
		}
	}
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestShadowOnEmptyLabel(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 800, 400))
	for y := range 400 {
		for x := range 800 {
			img.SetGray(x, y, color.Gray{Y: byte(x / 4)})
		}
	}
	img.SetGray(404, 200, color.Gray{Y: 255})
	if hasContrast(img) {
		t.Fatal("smooth gradient or single speck triggered OCR")
	}
}

func TestPhotoDecoding(t *testing.T) {
	t.Parallel()
	d := new(PhotoReader)
	src := samplePhoto(t, 480, 320, false)
	p, err := d.Read("image/png", src)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(p.JPEG()))
	if err != nil {
		t.Fatal(err)
	}
	// The sample has a bright one-pixel stroke at the very left.
	if !hasContrast(decoded) || color.GrayModel.Convert(decoded.At(0, 10)).(color.Gray).Y < 120 {
		t.Fatal("lost the edge of the label")
	}
	// Insert a JPEG comment, as an example of non-pixel data.
	comment := []byte{0xff, 0xfe, 0, 9, 'p', 'r', 'i', 'v', 'a', 't', 'e'}
	marked := append([]byte{0xff, 0xd8}, comment...)
	marked = append(marked, p.JPEG()[2:]...)
	copyPhoto, err := d.Read("image/jpeg", marked)
	if err != nil || bytes.Contains(copyPhoto.JPEG(), comment[4:]) {
		t.Fatal("metadata retained or JPEG rejected")
	}
	b := p.JPEG()
	p.Clear()
	if len(p.JPEG()) != 0 || !bytes.Equal(b, make([]byte, len(b))) {
		t.Fatal("photo not released")
	}
	for _, bad := range [][]byte{nil, src[:len(src)/2], samplePhoto(t, 480, 320, true), samplePhoto(t, 90, 120, false), samplePhoto(t, 2500, 400, false), make([]byte, MaxPhotoBytes+1), marked} {
		if _, err := d.Read("image/png", bad); err != ErrPhoto {
			t.Errorf("accepted invalid %d B file", len(bad))
		}
	}
	d.busy.Store(true)
	if _, err := d.Read("image/png", src); err != ErrPhotoBusy {
		t.Fatal("decoder limit")
	}
}

func TestPhotoForRecognition(t *testing.T) {
	reader := new(PhotoReader)
	for _, tc := range []struct {
		w, h, wantW, wantH int
	}{
		{510, 206, 1440, 582},
		{202, 488, 596, 1440},
		{480, 200, 1440, 600},
		{960, 400, 960, 400},
		{800, 800, 800, 800},
		{2400, 1500, 2400, 1500},
	} {
		p, err := reader.Read("image/png", samplePhoto(t, tc.w, tc.h, false))
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(p.JPEG()))
		if err != nil || cfg.Width != tc.wantW || cfg.Height != tc.wantH {
			t.Errorf("%d×%d produced %d×%d, %v", tc.w, tc.h, cfg.Width, cfg.Height, err)
		}
		p.Clear()
	}
	for _, size := range []image.Point{{X: 479, Y: 300}, {X: 500, Y: 199}} {
		if _, err := reader.Read("image/png", samplePhoto(t, size.X, size.Y, false)); err != ErrPhoto {
			t.Errorf("enlarged invalid original %v", size)
		}
	}
}
