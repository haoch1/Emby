package main

import (
	"image"
	"image/color"
	"math"
)

const (
	iconCanvas    = 512.0
	supersampling = 4
)

type rgb struct{ r, g, b float64 }

func (c rgb) mix(other rgb, t float64) rgb {
	return rgb{c.r + (other.r-c.r)*t, c.g + (other.g-c.g)*t, c.b + (other.b-c.b)*t}
}

// Pixel colors are premultiplied during compositing and averaging.
type ink struct{ r, g, b, a float64 }

func (p *ink) over(c rgb, opacity float64) {
	remainder := 1 - opacity
	p.r = opacity*c.r + remainder*p.r
	p.g = opacity*c.g + remainder*p.g
	p.b = opacity*c.b + remainder*p.b
	p.a = opacity + remainder*p.a
}

func drawIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	pixelWidth := iconCanvas / float64(size)
	sampleWidth := pixelWidth / supersampling
	slitX, slitWidth := markSlitX, markSlitWidth
	// Give the smallest frames one full column of porcelain between the pieces.
	if slitWidth < pixelWidth {
		column := math.Floor((iconCanvas/2 + slitX) / pixelWidth)
		slitX = (column+0.5)*pixelWidth - iconCanvas/2
		slitWidth = pixelWidth
	}
	for y := range size {
		for x := range size {
			var sum ink
			for sy := range supersampling {
				py := float64(y)*pixelWidth + (float64(sy)+0.5)*sampleWidth - iconCanvas/2
				for sx := range supersampling {
					px := float64(x)*pixelWidth + (float64(sx)+0.5)*sampleWidth - iconCanvas/2
					p := iconSample(px, py, sampleWidth, slitX, slitWidth)
					sum.r += p.r
					sum.g += p.g
					sum.b += p.b
					sum.a += p.a
				}
			}
			alpha := uint8(math.Round(sum.a * 255 / (supersampling * supersampling)))
			if alpha != 0 {
				img.SetNRGBA(x, y, color.NRGBA{
					R: uint8(math.Round(sum.r / sum.a)),
					G: uint8(math.Round(sum.g / sum.a)),
					B: uint8(math.Round(sum.b / sum.a)),
					A: alpha,
				})
			}
		}
	}
	return img
}

const (
	tileRadius     = iconCanvas * 0.43
	markWidth      = iconCanvas * 0.58
	markHalfHeight = iconCanvas * 0.28
	markSlitWidth  = markWidth * 0.065
	pillarWidth    = markWidth - markSlitWidth - markHalfHeight
	pillarSweep    = 108.0

	// These offsets center the combined filled area of the two pieces.
	markSlitX   = 8.75
	markCenterY = 4.375
)

func iconSample(x, y, sampleWidth, slitX, slitWidth float64) ink {
	distance := squircleDistance(x, y)
	tile := coverage(distance, sampleWidth)
	var p ink
	if tile < 1 {
		ambient := 0.055 * shadow(distance, 3.5)
		drop := 0.095 * shadow(squircleDistance(x, y-5), 7.5)
		p.over(rgb{0x38, 0x39, 0x3B}, ambient+drop)
	}
	if tile == 0 {
		return p
	}

	height := unit((y + tileRadius) / (2 * tileRadius))
	surface := rgb{0xFF, 0xFF, 0xFF}.mix(rgb{0xF8, 0xF9, 0xFB}, height)
	rim := tile - coverage(distance+1, sampleWidth)
	p.over(surface.mix(rgb{0xE4, 0xE6, 0xEB}, rim/tile), tile)

	mark := markDistance(x-slitX, y-markCenterY, slitWidth)
	p.over(rgb{0x09, 0x09, 0x0B}, coverage(mark, sampleWidth))
	return p
}

func unit(v float64) float64 {
	return min(max(v, 0), 1)
}

func coverage(distance, sampleWidth float64) float64 {
	return unit(0.5 - distance/sampleWidth)
}

func shadow(distance, blur float64) float64 {
	d := max(distance, 0) / blur
	return math.Exp(-0.5 * d * d)
}

// Normalize the implicit superellipse by its gradient to approximate signed
// distance near the perimeter, where the rim and antialiasing need it.
func squircleDistance(x, y float64) float64 {
	const exponent = 4.8
	x, y = math.Abs(x)/tileRadius, math.Abs(y)/tileRadius
	xPower, yPower := math.Pow(x, exponent-1), math.Pow(y, exponent-1)
	field := x*xPower + y*yPower - 1
	return tileRadius * field / max(1, exponent*math.Hypot(xPower, yPower))
}

// The left rectangle has a single quarter-circle corner at its lower right.
// The right half-disc is clipped by the opposite straight edge of the slit.
func markDistance(x, y, slitWidth float64) float64 {
	pillarX := x + slitWidth/2
	rectangle := max(pillarX, -pillarWidth-pillarX, math.Abs(y)-markHalfHeight)
	cornerX := max(0, pillarX+pillarSweep)
	cornerY := max(0, y-markHalfHeight+pillarSweep)
	corner := math.Hypot(cornerX, cornerY) - pillarSweep
	pillar := max(rectangle, corner)

	domeX := x - slitWidth/2
	dome := max(-domeX, math.Hypot(domeX, y)-markHalfHeight)
	return min(pillar, dome)
}
