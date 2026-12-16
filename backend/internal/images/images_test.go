package images

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestDecodeDimensionsWebP(t *testing.T) {
	fixtures := []struct {
		name   string
		b64    string
		width  int
		height int
	}{
		{
			name:   "vp8 lossy",
			b64:    "UklGRjoAAABXRUJQVlA4IC4AAADwAQCdASoHAAUAAUAmJaACdLoB+AAEyAAA/q4X/zYEDND6YP/SbPE2eJs+OYAA",
			width:  7,
			height: 5,
		},
		{
			name:   "vp8l lossless",
			b64:    "UklGRh4AAABXRUJQVlA4TBEAAAAvBgABAAdQsiJXpv+BiOh/AAA=",
			width:  7,
			height: 5,
		},
		{
			name:   "vp8x extended",
			b64:    "UklGRl4AAABXRUJQVlA4WAoAAAAQAAAACAAABQAAQUxQSAoAAAABB1DAiAhERP8DVlA4IC4AAADwAQCdASoJAAYAAUAmJaACdLoB+AAEyAAA/q4X/zYEDND6YP/SbPE2eJs+OYAA",
			width:  9,
			height: 6,
		},
	}
	for _, tc := range fixtures {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := base64.StdEncoding.DecodeString(tc.b64)
			if err != nil {
				t.Fatal(err)
			}
			w, h, ok := DecodeDimensions(raw)
			if !ok || w != tc.width || h != tc.height {
				t.Fatalf("got %dx%d ok=%v, want %dx%d", w, h, ok, tc.width, tc.height)
			}
		})
	}
}

func TestDecodeDimensionsJPEGAndPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 11, 4))
	img.Set(1, 1, color.RGBA{R: 200, G: 100, B: 50, A: 255})

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	w, h, ok := DecodeDimensions(pngBuf.Bytes())
	if !ok || w != 11 || h != 4 {
		t.Fatalf("png: got %dx%d ok=%v", w, h, ok)
	}

	var jpegBuf bytes.Buffer
	if err := jpeg.Encode(&jpegBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	w, h, ok = DecodeDimensions(jpegBuf.Bytes())
	if !ok || w != 11 || h != 4 {
		t.Fatalf("jpeg: got %dx%d ok=%v", w, h, ok)
	}
}

func TestDecodeDimensionsRejectsInvalidContent(t *testing.T) {
	cases := [][]byte{
		nil,
		[]byte("not an image"),
		[]byte("RIFF----WEBP"),
		[]byte("RIFF----WEBPVP8X"),
		append([]byte("RIFF----WEBPVP8 "), make([]byte, 8)...),
	}
	for _, content := range cases {
		if _, _, ok := DecodeDimensions(content); ok {
			t.Fatalf("invalid content accepted: %q", content)
		}
	}
}
