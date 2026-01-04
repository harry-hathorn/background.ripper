package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var videoExtensions = map[string]bool{
	".mp4":  true,
	".mkv":  true,
	".avi":  true,
	".mov":  true,
	".webm": true,
	".flv":  true,
	".wmv":  true,
	".m4v":  true,
}

func main() {
	path := flag.String("path", ".", "Path to scan for video files")
	output := flag.String("output", "backgrounds", "Path to save screenshots")
	steps := flag.Int("step", 5, "Increment in minutes between screenshots")

	flag.Parse()

	if *steps < 0 {
		log.Fatal("step must be non-negative")
	}

	if err := os.MkdirAll(*output, 0755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	videoPaths := getAllVideoPaths(*path)

	fmt.Printf("Found %d video file(s)\n", len(videoPaths))
	for _, p := range videoPaths {
		fmt.Printf("  - %s\n", p)
	}
}

func getAllVideoPaths(path string) []string {
	var videos []string

	err := filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		if videoExtensions[strings.ToLower(filepath.Ext(p))] {
			videos = append(videos, p)
		}
		return nil
	})

	if err != nil {
		log.Fatalf("error walking directory: %v", err)
	}

	return videos
}
