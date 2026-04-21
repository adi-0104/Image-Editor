package scheduler

import (
	"encoding/json"
	"log"
	"os"
	"strings"
)

func RunSequential(config Config) {
	dirs := strings.Split(config.DataDirs, "+")
	for _, dir := range dirs {
		effectsFile, _ := os.Open("../data/effects.txt")
		defer effectsFile.Close()
		reader := json.NewDecoder(effectsFile)

		for reader.More() {
			var t Task

			if err := reader.Decode(&t); err != nil {
				log.Fatal(err)
			}
			processTask(t, dir)

		}
	}
}
