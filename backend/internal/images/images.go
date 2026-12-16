// Package images provides bounded, dependency-free image validation used by
// both the vendor upload path and the supplied-asset pipeline. It reads only
// headers, never pixel data, and never decodes untrusted archives or metadata.
package images

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/jpeg" // register JPEG config decoder
	_ "image/png"  // register PNG config decoder
)

// DecodeDimensions returns the pixel dimensions declared by an image header.
// It accepts JPEG, PNG and WebP (VP8, VP8L and VP8X). ok is false for any
// other content, truncated header, or zero-sized canvas.
func DecodeDimensions(content []byte) (width, height int, ok bool) {
	if len(content) < 12 {
		return 0, 0, false
	}
	if string(content[:4]) == "RIFF" && string(content[8:12]) == "WEBP" {
		return webpDimensions(content)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}

func webpDimensions(content []byte) (int, int, bool) {
	// RIFF header (12 bytes) + four-byte chunk type + four-byte chunk length.
	if len(content) < 20 {
		return 0, 0, false
	}
	switch string(content[12:16]) {
	case "VP8X":
		// Extended format: 4 flag bytes then 24-bit (width-1)/(height-1).
		if len(content) < 30 {
			return 0, 0, false
		}
		w := 1 + int(content[24]) | int(content[25])<<8 | int(content[26])<<16
		h := 1 + int(content[27]) | int(content[28])<<8 | int(content[29])<<16
		return w, h, w > 0 && h > 0
	case "VP8L":
		// Lossless: signature 0x2f then 14-bit (width-1)/(height-1).
		if len(content) < 25 || content[20] != 0x2f {
			return 0, 0, false
		}
		bits := binary.LittleEndian.Uint32(content[21:25])
		w := int(bits&0x3fff) + 1
		h := int((bits>>14)&0x3fff) + 1
		return w, h, true
	case "VP8 ":
		// Lossy: 3-byte frame tag, 9d 01 2a start code, then 14-bit dimensions.
		if len(content) < 30 || content[23] != 0x9d || content[24] != 0x01 || content[25] != 0x2a {
			return 0, 0, false
		}
		w := int(binary.LittleEndian.Uint16(content[26:28])) & 0x3fff
		h := int(binary.LittleEndian.Uint16(content[28:30])) & 0x3fff
		return w, h, w > 0 && h > 0
	default:
		return 0, 0, false
	}
}
