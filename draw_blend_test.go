//go:build gtxt

package etxt

import (
	"image"
	"image/color"
	"testing"

	"github.com/tinne26/etxt/fract"
)

func TestBlendCut(t *testing.T) {
	tests := []struct {
		name         string
		target, text color.RGBA
		want         color.RGBA
	}{
		{"partial cut", color.RGBA{100, 100, 100, 200}, color.RGBA{0, 0, 0, 64}, color.RGBA{100, 100, 100, 136}},
		{"full cut", color.RGBA{100, 100, 100, 200}, color.RGBA{0, 0, 0, 200}, color.RGBA{0, 0, 0, 0}},
		{"cut beyond the target's alpha", color.RGBA{50, 50, 50, 100}, color.RGBA{0, 0, 0, 255}, color.RGBA{0, 0, 0, 0}},
	}

	mask := image.NewAlpha(image.Rect(0, 0, 1, 1))
	mask.Pix[0] = 255
	for _, test := range tests {
		target := image.NewRGBA(image.Rect(0, 0, 1, 1))
		target.SetRGBA(0, 0, test.target)
		renderer := NewRenderer()
		renderer.SetBlendMode(BlendCut)
		renderer.SetColor(test.text)
		renderer.Glyph().DrawMask(target, mask, fract.IntsToPoint(0, 0))
		if got := target.RGBAAt(0, 0); got != test.want {
			t.Errorf("%s: expected %v, got %v", test.name, test.want, got)
		}
	}
}
