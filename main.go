package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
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

	if err := os.MkdirAll(*output, 0755); err != nil {
		log.Fatal("cannot make outpath path")
	}

	for i, videoPath := range videoPaths {
		fmt.Printf("\n[%d/%d] Processing: %s\n", i+1, len(videoPaths), videoPath)
		if err := extractScreenshots(videoPath, *output, *steps); err != nil {
			log.Printf("Error processing %s: %v", videoPath, err)
			continue
		}
	}
}

func extractScreenshots(videoPath, outputDir string, stepMinutes int) error {
	// Create a unique prefix from the video path
	prefix := pathToPrefix(videoPath)

	// Output pattern: prefix_0001.jpg, prefix_0002.jpg, etc.
	outputPattern := filepath.Join(outputDir, prefix+"_%04d.jpg")

	// FFmpeg command to extract screenshots every N minutes
	// -i: input file
	// -vf fps=1/300: extract 1 frame every 300 seconds (5 minutes)
	//    adjust the denominator: 60 = 1 min, 300 = 5 min, 600 = 10 min
	// -q:v 2: high quality (1-31, lower is better)

	fpsFilter := fmt.Sprintf("fps=1/%d", stepMinutes*60)

	cmd := exec.Command("ffmpeg",
		"-i", videoPath,
		"-vf", fpsFilter,
		"-q:v", "2",
		outputPattern,
	)

	// Capture output for debugging
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg error: %w\nOutput: %s", err, string(output))
	}

	fmt.Printf("  ✓ Screenshots saved with prefix: %s\n", prefix)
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

// pathToPrefix converts a file path into a filesystem-safe prefix
// Example: "videos/movies/action/film.mp4" -> "videos_movies_action_film"
func pathToPrefix(path string) string {
	// Remove file extension
	path = strings.TrimSuffix(path, filepath.Ext(path))

	// Replace path separators with underscores
	path = strings.ReplaceAll(path, string(filepath.Separator), "_")
	path = strings.ReplaceAll(path, "/", "_")  // Unix
	path = strings.ReplaceAll(path, "\\", "_") // Windows

	// Replace other problematic characters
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

	// Remove leading dots and dashes
	path = strings.TrimLeft(path, "._-")

	// Collapse multiple underscores
	for strings.Contains(path, "__") {
		path = strings.ReplaceAll(path, "__", "_")
	}

	return path
}
