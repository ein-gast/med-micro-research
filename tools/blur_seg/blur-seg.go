package main

import (
	"blur-seq/pkg/algo"
	"fmt"
	"image"
	"image/gif"
	_ "image/gif"
	"image/jpeg"
	_ "image/jpeg"
	"image/png"
	_ "image/png"
	"log"
	"os"
	"path"
	"strings"
)

func main() {

	inputImages := os.Args[1:]
	if len(inputImages) == 0 || inputImages[0] == "-h" || inputImages[0] == "--help" {
		fmt.Println("Usage: blur-seg <image1> <image2> <image3> ...")
		os.Exit(1)
	}

	for _, f := range inputImages {
		log.Println("Processing:", f)
		err := processFile(f)
		if err != nil {
			log.Println("Error:", err)
			continue
		}
		log.Println("Ok")
	}

}

func processFile(inFileName string) error {
	baseName := path.Base(inFileName)
	baseExt := path.Ext(baseName) // -> ".png"
	baseFnOnly := strings.TrimSuffix(baseName, baseExt)
	baseDir := path.Dir(inFileName)
	outFileName := path.Join(
		baseDir,
		baseFnOnly+"_mask.png",
	)
	var img image.Image
	var err error

	in, err := os.Open(inFileName)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(outFileName)
	if err != nil {
		return err
	}
	defer out.Close()

	switch strings.ToLower(baseExt) {
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(in)
	case ".png":
		img, err = png.Decode(in)
	case ".gif":
		img, err = gif.Decode(in)
	}
	if err != nil {
		return err
	}

	imgNormalized := image.NewGray(img.Bounds())
	imgMask := image.NewGray(img.Bounds())

	algo.ToV(img, imgNormalized)
	minV, maxV := algo.MomentGrid(imgNormalized, 64, imgMask, 10)
	log.Println("minM =", minV, "maxM =", maxV)

	png.Encode(out, imgMask)

	return err
}
