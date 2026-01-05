package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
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
	workers := flag.Int("workers", 3, "Number of concurrent video processors")
	flag.Parse()

	if *steps < 0 {
		log.Fatal("step must be non-negative")
	}

	if *workers < 1 {
		log.Fatal("workers must be at least 1")
	}

	if err := os.MkdirAll(*output, 0755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	videoPaths := getAllVideoPaths(*path)
	fmt.Printf("Found %d video file(s)\n", len(videoPaths))
	fmt.Printf("Processing with %d workers...\n\n", *workers)

	processVideosParallel(videoPaths, *output, *steps, *workers)

	fmt.Println("\n✓ All done!")
}

func processVideosParallel(videoPaths []string, outputDir string, stepMinutes, numWorkers int) {
	jobs := make(chan string, len(videoPaths))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for videoPath := range jobs {
				prefix := pathToPrefix(videoPath)

				// Check if screenshots already exist
				if screenshotsExist(outputDir, prefix) {
					fmt.Printf("[Worker %d] ⏭  Skipping (already exists): %s\n", workerID, videoPath)
					continue
				}

				fmt.Printf("[Worker %d] Processing: %s\n", workerID, videoPath)
				if err := extractScreenshots(videoPath, outputDir, stepMinutes); err != nil {
					log.Printf("[Worker %d] Error: %v", workerID, err)
				} else {
					fmt.Printf("[Worker %d] ✓ Completed: %s\n", workerID, videoPath)
				}
			}
		}(i + 1)
	}

	// Send jobs
	for _, videoPath := range videoPaths {
		jobs <- videoPath
	}
	close(jobs)

	// Wait for completion
	wg.Wait()
}

// screenshotsExist checks if any screenshots with the given prefix already exist
func screenshotsExist(outputDir, prefix string) bool {
	pattern := filepath.Join(outputDir, prefix+"_*.jpg")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return false
	}
	return len(matches) > 0
}

func extractScreenshots(videoPath, outputDir string, stepMinutes int) error {
	prefix := pathToPrefix(videoPath)
	outputPattern := filepath.Join(outputDir, prefix+"_%04d.jpg")
	fpsFilter := fmt.Sprintf("fps=1/%d", stepMinutes*60)

	cmd := exec.Command("ffmpeg",
		"-hwaccel", "cuda",
		"-i", videoPath,
		"-vf", fpsFilter,
		"-q:v", "2",
		outputPattern,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg error: %w\nOutput: %s", err, string(output))
	}

	return nil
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

func pathToPrefix(path string) string {
	path = strings.TrimSuffix(path, filepath.Ext(path))
	path = strings.ReplaceAll(path, string(filepath.Separator), "_")
	path = strings.ReplaceAll(path, "/", "_")
	path = strings.ReplaceAll(path, "\\", "_")

	replacer := strings.NewReplacer(
		" ", "_",
		":", "_",
		"(", "",
		")", "",
		"[", "",
		"]", "",
		"{", "",
		"}", "",
		"'", "",
		"\"", "",
		".", "",
	)
	path = replacer.Replace(path)
	path = strings.TrimLeft(path, "._-")

	for strings.Contains(path, "__") {
		path = strings.ReplaceAll(path, "__", "_")
	}

	return path
}
