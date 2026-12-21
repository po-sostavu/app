package analysishttp

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

func TestStrictRecalculation(t *testing.T) {
	const id = `"source_key":"b4d1f616-93bd-4485-b578-e3d9945eef91"`
	const base = `{` + id + `,"preferences":"Ищу средство без отдушки"`
	for _, body := range []string{
		base + `}`, base + `,"budget":null}`, base + `,"budget":0,"budget":500}`,
		base + `,"budget":0,"other":true}`, base + `,"budget":650}`, base + `,"budget":"0"}`,
		`{"source_key":"","preferences":"Без отдушек","budget":0}`,
	} {
		if _, err := parseProfile("application/json", []byte(body)); err == nil {
			t.Error("accepted invalid request")
		}
	}
	if _, err := parseProfile("application/json; charset=utf-8", []byte(base+`,"budget":0}`)); err != nil {
		t.Fatal(err)
	}
}

func TestPriceCategoryRequests(t *testing.T) {
	const base = `{"source_key":"b4d1f616-93bd-4485-b578-e3d9945eef91","preferences":"Без отдушек","price_categories":`
	for _, value := range []string{
		`null`, `["premium",null]`, `"affordable"`, `["luxury","luxury"]`, `["unknown"]`, `[500]`, `[],"budget":null`, `[],"budget":0`, `[],"price_categories":[]`,
	} {
		if _, err := parseProfile("application/json", []byte(base+value+"}")); err == nil {
			t.Errorf("accepted %s", value)
		}
	}
	for value, want := range map[string]string{
		`[]`: "0", `["luxury","affordable","premium","midrange"]`: "0",
		`["premium","affordable"]`: "affordable,premium", `["affordable","premium"]`: "affordable,premium",
		`["midrange","luxury"]`: "midrange,luxury",
	} {
		got, err := parseProfile("application/json", []byte(base+value+"}"))
		if err != nil || got.Profile.PriceKey() != want {
			t.Errorf("%s: wrong budget: %v", value, err)
		}
	}
}

func TestUploadBoundary(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 500, 240))
	for y := range 150 {
		img.SetGray(0, y, color.Gray{Y: 255})
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	decoder := new(command.PhotoReader)
	field, choice := "budget", "1000"
	parse := func(typ string, photo []byte, pref string, extra bool) (command.Submission, error) {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="photo"; filename="label.png"`)
		h.Set("Content-Type", typ)
		p, err := form.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = p.Write(photo); err != nil {
			t.Fatal(err)
		}
		if err = form.WriteField("preferences", pref); err != nil {
			t.Fatal(err)
		}
		if err = form.WriteField(field, choice); err != nil {
			t.Fatal(err)
		}
		if extra {
			if err = form.WriteField("budget", "0"); err != nil {
				t.Fatal(err)
			}
		}
		if err = form.Close(); err != nil {
			t.Fatal(err)
		}
		return parsePhoto(decoder, form.FormDataContentType(), body.Bytes())
	}
	text := "Без отдушек\r\nС глицерином"
	valid, err := parse("image/png", data.Bytes(), text, false)
	if err != nil || valid.Profile.Preferences != "Без отдушек\nС глицерином" || valid.Profile.Budget != 1000 || len(valid.Photo.JPEG()) == 0 {
		t.Fatal("valid upload rejected", err)
	}
	valid.Photo.Clear()
	if _, err = parse("image/jpeg", data.Bytes(), text, false); !errors.Is(err, command.ErrPhoto) {
		t.Error("type mismatch")
	}
	if _, err = parse("image/png", make([]byte, command.MaxPhotoBytes+1), text, false); !errors.Is(err, command.ErrPhoto) {
		t.Error("oversize file")
	}
	if _, err = parse("image/png", data.Bytes(), strings.Repeat("я", 501), false); !errors.Is(err, domain.ErrProfile) {
		t.Error("oversize preferences")
	}
	if _, err = parse("image/png", data.Bytes(), text, true); err == nil {
		t.Error("duplicate field")
	}
	field, choice = "price_categories", `["premium","affordable"]`
	valid, err = parse("image/png", data.Bytes(), text, false)
	if err != nil || valid.Profile.PriceKey() != "affordable,premium" {
		t.Fatal("valid category upload", err)
	}
	valid.Photo.Clear()
	if _, err = parse("image/png", data.Bytes(), text, true); err == nil {
		t.Error("conflicting prices")
	}
	choice = `["luxury","luxury"]`
	if _, err = parse("image/png", data.Bytes(), text, false); !errors.Is(err, domain.ErrProfile) {
		t.Error("duplicate category")
	}
}
