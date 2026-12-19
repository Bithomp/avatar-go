package avatar

import (
	"image"
	"image/color"
)

// triangle fills an isosceles triangle with its base on a vertical
// edge. Each scanline ends in two partially covered pixels. These coverage
// values reproduce Cairo's antialiasing at the original 2:1 slope.
func triangle(img *image.RGBA, x, y, side int, right bool, c color.RGBA) {
	for row := range side {
		width := 2 * min(row, side-1-row)
		start, end := x, x+width
		edge, a, b := end, 196, 68
		if !right {
			start, end = x+side-width, x+side
			edge, a, b = start-2, 60, 187
		}
		if row == side-1 {
			// Cairo uses a different coverage rule on the final scanline.
			a, b = 192, 63
			if !right {
				a, b = b, a
			}
		}
		for col := start; col < end; col++ {
			over(img, col, y+row, c, 255)
		}
		over(img, edge, y+row, c, a)
		over(img, edge+1, y+row, c, b)
	}
}

// downsample averages premultiplied colors by pixel overlap so transparent
// edges keep their color. In a common integer coordinate system a source
// pixel spans size units and a destination pixel spans grid units.
func downsample(src *image.RGBA, size int) *image.RGBA {
	grid := src.Bounds().Dx()
	area := int64(grid * grid)
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		top, bottom := y*grid, (y+1)*grid
		for x := range size {
			left, right := x*grid, (x+1)*grid
			var sum [4]int64
			for sy := top / size; sy*size < bottom; sy++ {
				h := min(bottom, (sy+1)*size) - max(top, sy*size)
				for sx := left / size; sx*size < right; sx++ {
					w := min(right, (sx+1)*size) - max(left, sx*size)
					i := src.PixOffset(sx, sy)
					for c := range sum {
						sum[c] += int64(src.Pix[i+c]) * int64(w*h)
					}
				}
			}
			i := dst.PixOffset(x, y)
			for c := range sum {
				dst.Pix[i+c] = uint8((sum[c] + area/2) / area)
			}
		}
	}
	return dst
}

// over applies a coverage mask and blends premultiplied components.
func over(img *image.RGBA, x, y int, src color.RGBA, coverage int) {
	// The reference renderer rounds masked opaque fills and translucent
	// overlays slightly differently at half-byte boundaries.
	bias := 127
	if src.A == 255 {
		bias = 126
	}
	mul := func(c uint8, scale int) uint8 {
		return uint8((int(c)*scale + bias) / 255)
	}
	alpha := mul(src.A, coverage)
	if alpha == 255 {
		img.SetRGBA(x, y, src)
		return
	}
	dst := img.RGBAAt(x, y)
	remaining := 255 - int(alpha)
	img.SetRGBA(x, y, color.RGBA{
		mul(src.R, coverage) + mul(dst.R, remaining),
		mul(src.G, coverage) + mul(dst.G, remaining),
		mul(src.B, coverage) + mul(dst.B, remaining),
		alpha + mul(dst.A, remaining),
	})
}

// straightAlpha rounds translucent edge colors to the nearest byte, as
// Cairo's PNG writer does. The backing buffer is no longer used as RGBA.
func straightAlpha(img *image.RGBA) *image.NRGBA {
	p := img.Pix
	for i := 0; i < len(p); i += 4 {
		a := int(p[i+3])
		if a == 0 || a == 255 {
			continue
		}
		for j := i; j < i+3; j++ {
			p[j] = uint8((int(p[j])*255 + a/2) / a)
		}
	}
	return &image.NRGBA{Pix: p, Stride: img.Stride, Rect: img.Rect}
}
