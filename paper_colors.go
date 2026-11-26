package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// themeColor is the position of the two controls in the color picker.
type themeColor struct{ H, S, B float64 }

var themePresets = [...]struct {
	name  string
	color themeColor
	desk  [2][3]string
}{
	{"Paper", themeColor{32, 16, 62}, [2][3]string{
		{"#F0EBE1", "#E4DED1", "#DCD5C6"}, {"#3B3648", "#2D2B39", "#25232E"},
	}},
	{"Graphite", themeColor{214, 14, 62}, [2][3]string{
		{"#F0F2F5", "#E5E8EC", "#DDE1E7"}, {"#3E444C", "#333840", "#2B2F35"},
	}},
	{"Indigo", themeColor{268, 58, 62}, [2][3]string{
		{"#F1EFF7", "#E6E3F0", "#DDD9EA"}, {"#3D3F55", "#32344A", "#2A2C3B"},
	}},
	{"Moss", themeColor{132, 18, 62}, [2][3]string{
		{"#F0F3EC", "#E5EADC", "#DCE2D4"}, {"#3B443A", "#303831", "#282F28"},
	}},
	{name: "Plum", color: themeColor{312, 52, 62}},
	{name: "Umber", color: themeColor{22, 46, 62}},
}

func deskColors(c themeColor, dark bool, saturation, light float64) (top, center, bottom ui.Color) {
	for _, preset := range themePresets {
		if preset.color != c || preset.desk[0][0] == "" {
			continue
		}
		colors := preset.desk[0]
		if dark {
			colors = preset.desk[1]
		}
		return ui.Hex(colors[0]), ui.Hex(colors[1]), ui.Hex(colors[2])
	}
	return hsl(c.H, saturation, light+5), hsl(c.H, saturation, light), hsl(c.H, saturation, light-3)
}

func (p preferences) paperColor() themeColor {
	if p.ThemeColor != nil {
		c := *p.ThemeColor
		return themeColor{min(max(c.H, 0), 360), min(max(c.S, 0), 100), min(max(c.B, 0), 100)}
	}
	return themePresets[0].color
}

func (c themeColor) rgb() ui.Color {
	b, s := c.B/100, c.S/100
	return hueRGB(c.H, b*s, b*(1-s))
}

func colorFromRGB(c ui.Color, previousHue float64) themeColor {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	h, s := previousHue, 0.0
	if d != 0 {
		switch hi {
		case r:
			h = (g - b) / d
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h = math.Mod(h*60+360, 360)
		s = 100 * d / hi
	}
	return themeColor{h, s, hi * 100}
}

func hsl(h, s, l float64) ui.Color {
	l /= 100
	chroma := (1 - math.Abs(2*l-1)) * (s / 100)
	return hueRGB(h, chroma, l-chroma/2)
}

func hueRGB(h, chroma, offset float64) ui.Color {
	x := chroma * (1 - math.Abs(math.Mod(h/60, 2)-1))
	rgb := [...][3]float64{
		{chroma, x, 0}, {x, chroma, 0}, {0, chroma, x},
		{0, x, chroma}, {x, 0, chroma}, {chroma, 0, x},
	}[int(h/60)%6]
	byteValue := func(v float64) uint8 { return uint8(math.Round(255 * min(max(v+offset, 0), 1))) }
	return ui.RGB(byteValue(rgb[0]), byteValue(rgb[1]), byteValue(rgb[2]))
}

func colorHex(c ui.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func luminance(c ui.Color) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= .04045 {
			return s / 12.92
		}
		return math.Pow((s+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}

func contrast(a, b ui.Color) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

// legible moves only as far as necessary toward the ink endpoint.
func legible(ink, toward, surface ui.Color, ratio float64) ui.Color {
	if contrast(ink, surface) >= ratio {
		return ink
	}
	var lo, hi float32 = 0, 1
	for range 8 {
		mid := (lo + hi) / 2
		if contrast(ink.Mix(toward, mid), surface) < ratio {
			lo = mid
		} else {
			hi = mid
		}
	}
	return ink.Mix(toward, hi)
}
