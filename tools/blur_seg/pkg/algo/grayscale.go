package algo

import (
	"blur-seq/pkg/imageiter"
	"context"
	"image"
	"image/color"
	"log"
	"runtime"
	"sync"

	"golang.org/x/sync/semaphore"
)

func ToV(in image.Image, out *image.Gray) {
	var c color.Color
	const size = 256
	parts := imageiter.NewPixelIterator(in).SquareParts(size)
	waitAll := new(sync.WaitGroup)

	maxWorkers := runtime.GOMAXPROCS(0)
	sem := semaphore.NewWeighted(int64(maxWorkers))
	ctx := context.TODO()

	for part := range parts {
		waitAll.Go(func() {
			// ждём осовбождения WeighedSemaphore
			if err := sem.Acquire(ctx, 1); err != nil {
				log.Println("ToV semaphore error:", err)
				return
			}
			defer sem.Release(1)

			for p := range part.XYs() {
				c = color.GrayModel.Convert(in.At(p.X, p.Y))
				out.Set(p.X, p.Y, c)
			}
		})
	}
	waitAll.Wait()
}
