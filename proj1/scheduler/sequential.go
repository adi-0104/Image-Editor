package scheduler

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func RunSequential(config Config) {
	dirs := strings.Split(config.DataDirs, "+")
	for _, dir := range dirs {
		effectsFile, _ := os.Open("../data/effects.txt")
		defer effectsFile.Close()
		reader := json.NewDecoder(effectsFile)
		var tp time.Duration
		for reader.More() {
			var t Task

			if err := reader.Decode(&t); err != nil {
				log.Fatal(err)
			}
			// measure parallelizable portion for Amdahl's law
			start := time.Now()
			processTask(t, dir)
			tp += time.Since(start)
		}
		fmt.Printf("Tp=%.4f\n", tp.Seconds())
	}
}
