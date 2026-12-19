// Package avatar generates deterministic Bithomp avatars from strings.
// The layout and color algorithm are adapted from hashicon v0.3.0
// (Apache-2.0, see third_party/hashicon).
package avatar

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"

	"golang.org/x/crypto/sha3"
)

const (
	Size    = 360  // Size is the default width and height in pixels.
	MaxSize = 4096 // MaxSize limits the memory needed to render a custom avatar.
)

// Generate returns a new avatar for the exact UTF-8 bytes of text.
func Generate(text string) *image.NRGBA {
	return generate(text, Size)
}

// GenerateWithSize returns a square avatar with a side length of size pixels.
// It returns an error if size is outside the range [1, MaxSize].
func GenerateWithSize(text string, size int) (*image.NRGBA, error) {
	if size < 1 || size > MaxSize {
		return nil, fmt.Errorf("size must be between 1 and %d pixels", MaxSize)
	}
	return generate(text, size), nil
}

func generate(text string, size int) *image.NRGBA {
	hash := sha3.NewLegacyKeccak256()
	io.WriteString(hash, text)
	digest := hash.Sum(nil)
	// hashicon interprets the digest as a little-endian Uint16Array.
	word := func(i int) int { return int(binary.LittleEndian.Uint16(digest[2*i:])) }
	hue, saturation, lightness := word(0)%360, 70+word(1)%30, 45+word(2)%20
	shift := 60 + word(3)%240
	figure := figures[word(5)%len(figures)]

	// Each row starts half a triangle below the previous one. Round up
	// to a multiple of eight so all vertices land on whole pixels.
	grid := (size + 7) / 8 * 8
	side := grid / 4
	img := image.NewRGBA(image.Rect(0, 0, grid, grid))
	// Four columns of seven alternating triangles. The four corners
	// are hidden but still count toward the variation and figure index.
	for i := range len(figure) {
		col, row := i/7, i%7
		if (col == 0 || col == 3) && (row == 0 || row == 6) {
			continue
		}
		light := lightness + 10 // top
		if row >= 3 || (row == 2 && (col == 0 || col == 3)) {
			if col < 2 {
				light = lightness - 4
			} else {
				light = lightness - 8
			}
		}
		n := i + 1
		h := hue + 5 + ((word(6)+n/2)/n)%15
		x, y := col*side, row*side/2
		triangle(img, x, y, side, i%2 == 0, hsla(h, saturation, light, 255))
		// In hashicon, word(4) % 0.5 is always zero. The resulting
		// opacity is 0.7 times the figure digit divided by ten.
		if digit := figure[i] - '0'; digit != 0 {
			alpha := int(digit) * 7 * 255 / 100
			triangle(img, x, y, side, i%2 == 0, hsla(h+shift, saturation, light, alpha))
		}
	}
	if grid != size {
		img = downsample(img, size)
	}
	return straightAlpha(img)
}

// WritePNG writes the avatar for text to w as a transparent PNG.
func WritePNG(w io.Writer, text string) error {
	return png.Encode(w, Generate(text))
}

// WritePNGWithSize writes a transparent square PNG with the dimensions
// accepted by GenerateWithSize.
func WritePNGWithSize(w io.Writer, text string, size int) error {
	img, err := GenerateWithSize(text, size)
	if err != nil {
		return err
	}
	return png.Encode(w, img)
}

// hsla uses single-precision CSS color components like node-canvas.
func hsla(hue, saturation, lightness, alpha int) color.RGBA {
	h := float32(hue%360) / 60
	s, l := float32(saturation)/100, float32(lightness)/100
	high := l * (1 + s)
	if l > 0.5 {
		high = madd(-l, s, l+s)
	}
	low := 2*l - high
	channel := func(t float32) uint8 {
		if t < 0 {
			t += 6
		}
		if t >= 6 {
			t -= 6
		}
		var v float32
		switch {
		case t < 1:
			v = madd(high-low, t, low)
		case t < 3:
			v = high
		case t < 4:
			v = madd(high-low, 4-t, low)
		default:
			v = low
		}
		// Cairo premultiplies at 16 bits before taking the high byte.
		c := int(madd(v, 255, 0.5))
		return uint8((c*alpha*257 + 127) / 255 >> 8)
	}
	return color.RGBA{channel(h + 2), channel(h), channel(h - 2), uint8(alpha)}
}

// Round the product and sum together, even on CPUs without fused
// multiply-add. Separate float32 rounding can change a channel by one.
func madd(a, b, c float32) float32 { return float32(float64(a)*float64(b) + float64(c)) }
