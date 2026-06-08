package imageiter

import (
	"image"
	"image/color"
)

type PixelPos struct {
	X, Y int
}

type PixelCol struct {
	C color.Color
}

type PixelIterator struct {
	x1, y1, x2, y2 int
	img            image.Image
}

func NewPixelIterator(img image.Image) *PixelIterator {
	return &PixelIterator{
		x1:  img.Bounds().Min.X,
		x2:  img.Bounds().Max.X,
		y1:  img.Bounds().Min.Y,
		y2:  img.Bounds().Max.Y,
		img: img,
	}
}

func NewPixelIteratorPart(s *PixelIterator, rect image.Rectangle) *PixelIterator {
	return &PixelIterator{
		x1:  rect.Min.X,
		x2:  rect.Max.X,
		y1:  rect.Min.Y,
		y2:  rect.Max.Y,
		img: s.img,
	}
}
