package imageiter

import (
	"image"
	"iter"
)

func (s *PixelIterator) SquareParts(squareSideLen int) iter.Seq[*PixelIterator] {
	if squareSideLen < 1 {
		panic("squareSideLen < 1")
	}
	return func(yield func(*PixelIterator) bool) {
		var rect image.Rectangle
		// log.Printf("PartIter(%d) X:[%d -> %d] Y:[%d -> %d]", squareSideLen, s.x1, s.x2, s.y1, s.y2)
		for x1 := s.x1; x1 <= s.x2; x1 += squareSideLen {
			for y1 := s.y1; y1 <= s.y2; y1 += squareSideLen {
				rect = image.Rectangle{
					Min: image.Point{X: x1, Y: y1},
					Max: image.Point{X: x1 + squareSideLen, Y: y1 + squareSideLen},
				}
				if rect.Max.X > s.x2 {
					rect.Max.X = s.x2
				}
				if rect.Max.Y > s.y2 {
					rect.Max.Y = s.y2
				}

				if !yield(NewPixelIteratorPart(s, rect)) {
					return
				}
			}
		}

	}
}

func (s *PixelIterator) XYs() iter.Seq[PixelPos] {
	return s.allXY
}

func (s *PixelIterator) allXY(yield func(PixelPos) bool) {
	var x, y int
	// log.Printf("XYIter X:[%d -> %d] Y:[%d -> %d]", s.x1, s.x2, s.y1, s.y2)
	for y = s.y1; y <= s.y2; y++ {
		for x = s.x1; x <= s.x2; x++ {
			//
			if !yield(PixelPos{X: x, Y: y}) {
				return
			}
		}
	}
}

func (s *PixelIterator) Colors() iter.Seq[PixelCol] {
	return s.allCols
}

func (s *PixelIterator) allCols(yield func(PixelCol) bool) {
	var x, y int
	// log.Printf("ColIter X:[%d -> %d] Y:[%d -> %d]", s.x1, s.x2, s.y1, s.y2)
	for y = s.y1; y <= s.y2; y++ {
		for x = s.x1; x <= s.x2; x++ {
			//
			if !yield(PixelCol{C: s.img.At(x, y)}) {
				return
			}
		}
	}
}
