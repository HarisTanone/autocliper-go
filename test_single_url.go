package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run test_single_url.go \"https://www.youtube.com/watch?v=VIDEO_ID\"")
		fmt.Println("Example: go run test_single_url.go \"https://www.youtube.com/watch?v=_4ZZs3y8x60\"")
		return
	}

	url := os.Args[1]
	fmt.Printf("Testing pipeline with URL: %s\n", url)
	fmt.Println("Running full automated pipeline...")
	fmt.Println("This will:")
	fmt.Println("1. Download the video")
	fmt.Println("2. Analyze with Gemini AI")
	fmt.Println("3. Auto-cut best segments")
	fmt.Println("4. Generate captions")
	fmt.Println("5. Save clips to data/temp/")
	fmt.Println()

	cmd := exec.Command("go", "run", "test_pipeline.go", url)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error running pipeline: %v\n", err)
		return
	}

	fmt.Println()
	fmt.Println("✅ Pipeline completed!")
	fmt.Println("Check data/temp/ for generated clips:")
	
	// List generated clips
	listCmd := exec.Command("ls", "-la", "data/temp/clip_*.mp4")
	listCmd.Stdout = os.Stdout
	listCmd.Run()
}