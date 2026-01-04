package main

import (
	"flag"
	"fmt"
)

func main() {
	path := flag.String("path", ".", "This is the path that should be scanned for video.")

	output := flag.String("output", "/backgrounds", "This is the path that screenshots should be saved to.")
	steps := flag.Int("step", 5, "The increments in minutes that a screenshot should be captured.")
	// validate and return errors here
	// increment has min of 0
	// create output path if it doesnt exist

	// load all paths to videos in the path recursively
	videoPaths = getAllVideoPaths(path)
	// iterate over all video
}

func getAllVideoPaths(path string) []string {

}
