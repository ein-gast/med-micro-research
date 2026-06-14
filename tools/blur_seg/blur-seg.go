package main

import (
	"blur-seq/pkg/algo"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"log"
	"os"
	"path"
	"runtime/pprof"
	"strings"
)

func main() {

	var withProfile = false

	helpAndExit := func() {
		fmt.Println("Usage:")
		fmt.Println(" blur-seg <image1> <image2> <image3> ...")
		fmt.Println(" blur-seg --prof <image1> <image2> <image3> ...")
		os.Exit(1)
	}

	inputImages := os.Args[1:]
	if len(inputImages) == 0 || inputImages[0] == "-h" || inputImages[0] == "--help" {
		helpAndExit()
	}
	if inputImages[0] == "--prof" {
		withProfile = true
		inputImages = inputImages[1:]
	}

	if withProfile {
		const profileFile = ".cpuprofile"
		pout, err := os.Create(profileFile)
		if err != nil {
			log.Fatal(err)
		}
		defer pout.Close()
		log.Println("Profiling to:", profileFile)
		pprof.StartCPUProfile(pout)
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

	if withProfile {
		pprof.StopCPUProfile()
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

	img, _, err = image.Decode(in)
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
