package scheduler

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

func worker(q *Queue, dir string, wg *sync.WaitGroup) {
	defer wg.Done()
	// loop until q is empty
	for {
		// TAS lock contention handled in pop
		t, ok := q.pop()
		// check if queue is empty
		if !ok {
			return
		}
		// one thread works on one image at a time
		processTask(t, dir)
	}
}

func RunParallelFiles(config Config) {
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

		var wg sync.WaitGroup

		// no of threads - min(numthreads, numImages)
		numThreads := minInt(config.ThreadCount, len(q.tasks))

		tpStart := time.Now()
		for i := 0; i < numThreads; i++ {
			wg.Add(1)
			// spawn go routine
			go worker(&q, dir, &wg)
		}
		wg.Wait()
		Tp := time.Since(tpStart)
		T := time.Since(tStart)

		fmt.Printf("T=%d ms Tp=%d ms\n", T.Milliseconds(), Tp.Milliseconds())
	}

}
