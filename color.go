package blink1

import (
	"fmt"
	"strconv"
	"strings"
)

// RGB is an 8-bit RGB color.
type RGB struct {
	R byte
	G byte
	B byte
}

// ParseRGB accepts "#ff00ff", "ff00ff", "0xff00ff", or "255,0,255".
func ParseRGB(s string) (RGB, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(strings.ToLower(s), "0x") && !strings.Contains(s, ",") {
		s = s[2:]
	}
	s = strings.TrimPrefix(s, "#")
	if strings.Contains(s, ",") {
		parts := strings.Split(s, ",")
		if len(parts) != 3 {
			return RGB{}, fmt.Errorf("blink1: RGB %q must have 3 components", s)
		}
		var rgb RGB
		vals := []*byte{&rgb.R, &rgb.G, &rgb.B}
		for i, part := range parts {
			n, err := strconv.ParseUint(strings.TrimSpace(part), 0, 8)
			if err != nil {
				return RGB{}, fmt.Errorf("blink1: parse RGB component %q: %w", part, err)
			}
			*vals[i] = byte(n)
		}
		return rgb, nil
	}
	if len(s) != 6 {
		return RGB{}, fmt.Errorf("blink1: RGB %q must be RRGGBB", s)
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("blink1: parse RGB %q: %w", s, err)
	}
	return RGB{R: byte(n >> 16), G: byte(n >> 8), B: byte(n)}, nil
}

// HSBToRGB converts 8-bit hue, saturation, and brightness to RGB.
func HSBToRGB(h, s, v byte) RGB {
	if s == 0 {
		return RGB{R: v, G: v, B: v}
	}
	region := h / 43
	fpart := (h - (region * 43)) * 6
	p := byte((uint16(v) * uint16(255-s)) >> 8)
	q := byte((uint16(v) * uint16(255-((uint16(s)*uint16(fpart))>>8))) >> 8)
	t := byte((uint16(v) * uint16(255-((uint16(s)*uint16(255-fpart))>>8))) >> 8)

	switch region {
	case 0:
		return RGB{R: v, G: t, B: p}
	case 1:
		return RGB{R: q, G: v, B: p}
	case 2:
		return RGB{R: p, G: v, B: t}
	case 3:
		return RGB{R: p, G: q, B: v}
	case 4:
		return RGB{R: t, G: p, B: v}
	default:
		return RGB{R: v, G: p, B: q}
	}
}

// AdjustBrightness scales an RGB color by brightness. A brightness of 0 leaves
// the color unchanged, matching blink1-tool behavior.
func AdjustBrightness(color RGB, brightness byte) RGB {
	if brightness == 0 {
		return color
	}
	return RGB{
		R: byte((uint16(color.R) * uint16(brightness)) >> 8),
		G: byte((uint16(color.G) * uint16(brightness)) >> 8),
		B: byte((uint16(color.B) * uint16(brightness)) >> 8),
	}
}

var gamma = [...]byte{
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2,
	2, 2, 2, 3, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5,
	6, 6, 6, 7, 7, 7, 8, 8, 8, 9, 9, 9, 10, 10, 11, 11,
	11, 12, 12, 13, 13, 13, 14, 14, 15, 15, 16, 16, 17, 17, 18, 18,
	19, 19, 20, 21, 21, 22, 22, 23, 23, 24, 25, 25, 26, 27, 27, 28,
	29, 29, 30, 31, 31, 32, 33, 34, 34, 35, 36, 37, 37, 38, 39, 40,
	40, 41, 42, 43, 44, 45, 46, 46, 47, 48, 49, 50, 51, 52, 53, 54,
	55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70,
	71, 72, 73, 74, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 88, 89,
	90, 91, 93, 94, 95, 96, 98, 99, 100, 102, 103, 104, 106, 107, 109, 110,
	111, 113, 114, 116, 117, 119, 120, 121, 123, 124, 126, 128, 129, 131, 132, 134,
	135, 137, 138, 140, 142, 143, 145, 146, 148, 150, 151, 153, 155, 157, 158, 160,
	162, 163, 165, 167, 169, 170, 172, 174, 176, 178, 179, 181, 183, 185, 187, 189,
	191, 193, 194, 196, 198, 200, 202, 204, 206, 208, 210, 212, 214, 216, 218, 220,
	222, 224, 227, 229, 231, 233, 235, 237, 239, 241, 244, 246, 248, 250, 252, 255,
}

// Degamma applies blink1-tool's gamma correction table to one color channel.
func Degamma(n byte) byte {
	return gamma[n]
}

// DegammaRGB applies blink1-tool's gamma correction table to an RGB color.
func DegammaRGB(color RGB) RGB {
	return RGB{R: Degamma(color.R), G: Degamma(color.G), B: Degamma(color.B)}
}
