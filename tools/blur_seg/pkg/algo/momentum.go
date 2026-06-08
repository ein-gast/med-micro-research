package algo

import (
	"blur-seq/pkg/imageiter"
	"image"
	"image/color"
	"log"
	"sync"
)

// Бъёт изображение на квадраты размера partSize.
// Изображение должно быть Ч/Б (r=g=b=value)
// Для каждого такого квадрата считает абсолютный центральный момент.
// https://en.wikipedia.org/wiki/Image_moment
// В выходное изображение пишет значения моментов, как степень серого.
func MomentGrid(in *image.Gray, partSize int, out *image.Gray, thres uint8) (uint8, uint8) {
	// log.Println("MomentGrid(", partSize, ")")
	parts := imageiter.NewPixelIterator(in).SquareParts(partSize)
	waitAll := new(sync.WaitGroup)
	minMoment := uint8(255)
	maxMoment := uint8(0)
	minMaxMx := new(sync.Mutex)

	for part := range parts {
		waitAll.Go(func() {
			var moment uint8 = Moment256(part)
			minMaxMx.Lock()
			if minMoment > moment {
				minMoment = moment
			}
			if maxMoment < moment {
				maxMoment = moment
			}
			minMaxMx.Unlock()

			var momentColor color.Gray
			if moment > thres {
				momentColor.Y = 255
			} else {
				momentColor.Y = moment
			}
			for p := range part.XYs() {
				out.Set(p.X, p.Y, momentColor)
			}
		})
	}
	_ = waitAll
	waitAll.Wait()
	return minMoment, maxMoment
}

// Считает момент для списка пикселей.
// Изображение должно быть Ч/Б (r=g=b=value)
func Moment256(part *imageiter.PixelIterator) uint8 {
	hist := [256]uint64{}

	var value uint32
	var N uint64
	var sum, avg uint64
	for c := range part.Colors() {
		value, _, _, _ = c.C.RGBA()
		value = value >> 8 // 0xffff
		// log.Println("v =", value)
		hist[value%256]++
		N++
		sum += uint64(value)
	}
	avg = sum / N
	// log.Println("N =", N)
	// log.Println("avg =", avg)

	var res uint64
	for i := range uint64(256) {
		res += uDist(i, avg) * hist[i]
	}
	res = res / N

	// if N != 1089 {
	// 	log.Println("!res =", res, "avg =", avg, "N =", N)
	// } else {
	// 	log.Println("-res =", res, "avg =", avg, "N =", N)
	// }
	if res > 255 {
		log.Println("res =", res, "avg =", avg, "N =", N)
		// res - центральный момент, он не должен превышать max malue
		// если превышает, то косяк в мсатематике или int ovweflow
		panic("res >255")
	}

	return uint8(res)
}

func uDist(v1 uint64, v2 uint64) uint64 {
	if v1 > v2 {
		return v1 - v2
	}
	return v2 - v1
}
