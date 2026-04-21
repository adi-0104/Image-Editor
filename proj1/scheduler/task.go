package scheduler

import (
	"fmt"
	"log"
	"proj1/png"
)

type Task struct {
	InPath  string `json:"inPath"`
	OutPath string `json:"outPath"`
	Effects []string `json:"effects"`
}

// helper for applying effects on a task
func applyEffect(img *png.Image, effect string) {
	switch effect {
	case "G":
		img.Grayscale()
	case "S":
		img.Sharpen()
	case "E":
		img.Edge()
	case "B":
		img.Blur()
	}
}

func processTask(t Task, dir string) {
	// process task
	inPath := "../data/in/" + dir + "/" + t.InPath
	outPath := "../data/out/" + dir + "_" + t.OutPath
	fmt.Println(outPath)
	img, err := png.Load(inPath)
	if err != nil {
		log.Fatal(err)
	}

	for i, effect := range t.Effects {
		applyEffect(img, effect)
		// swap in and out img for multiple effects
		if i < len(t.Effects)-1 {
			img.Swap()
		}
	}
	if err := img.Save(outPath); err != nil {
		log.Fatal(err)
	}
}
