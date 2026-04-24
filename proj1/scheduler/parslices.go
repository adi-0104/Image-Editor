package scheduler

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"proj1/png"
	"strings"
	"sync"
	"time"
)

func processImageParallel(t Task, dir string, threadCount int) time.Duration {
	inPath := "../data/in/" + dir + "/" + t.InPath
	img, err := png.Load(inPath)
	if err != nil {
		log.Fatal(err)
	}

	var tpAccum time.Duration

	for i, effect := range t.Effects {

		// spawn threads
		var wg sync.WaitGroup

		tpStart := time.Now()
		for threadID := 0; threadID < threadCount; threadID++ {

			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				// derive img height
				bounds := img.Bounds
				imgHeight := bounds.Max.Y - bounds.Min.Y

				// chunk height for each thread
				chunkSize := imgHeight / threadCount

				// thread bounds
				startY := bounds.Min.Y + id*chunkSize
				endY := startY + chunkSize
				if id == threadCount-1 {
					endY = bounds.Max.Y
				}

				img.Apply(effect, startY, endY)

			}(threadID)
		}
		wg.Wait()
		tpAccum += time.Since(tpStart)

		// swap in and out img for multiple effects
		if i < len(t.Effects)-1 {
			img.Swap()
		}
	}

	outPath := "../data/out/" + dir + "_" + t.OutPath
	if err := img.Save(outPath); err != nil {
		log.Fatal(err)
	}

	return tpAccum
}

func RunParallelSlices(config Config) {
	var tpTotal time.Duration
	tStart := time.Now()
	dirs := strings.Split(config.DataDirs, "+")
	for _, dir := range dirs {
		effectsFile, _ := os.Open("../data/effects.txt")
		defer effectsFile.Close()
		reader := json.NewDecoder(effectsFile)

		// initialise queue
		var q Queue

		for reader.More() {
			var t Task

			if err := reader.Decode(&t); err != nil {
				log.Fatal(err)
			}
			// populate queue sequentially
			q.push(t)
		}

		// iterate over queue
		for {
			currTask, ok := q.pop()

			if !ok {
				break
			}

			// process image with multiple threads
			tpTotal += processImageParallel(currTask, dir, config.ThreadCount)
		}

	}
	T := time.Since(tStart)
	fmt.Printf("T=%d ms Tp=%d ms\n", T.Milliseconds(), tpTotal.Milliseconds())
}
