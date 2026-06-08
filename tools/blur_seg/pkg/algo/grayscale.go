package algo

import (
	"blur-seq/pkg/imageiter"
	"image"
	"image/color"
	"sync"
)

func ToV(in image.Image, out *image.Gray) {
	var c color.Color
	const size = 256
	parts := imageiter.NewPixelIterator(in).SquareParts(size)
	waitAll := new(sync.WaitGroup)

	for part := range parts {
		// @todo добавить степень параллелизации соответсвубщую числу ядер
		waitAll.Go(func() {
			for p := range part.XYs() {
				c = color.GrayModel.Convert(in.At(p.X, p.Y))
				out.Set(p.X, p.Y, c)
			}
		})
	}
	waitAll.Wait()
}
