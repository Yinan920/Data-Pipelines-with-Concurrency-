package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	imageprocessing "goroutines_pipeline/image_processing"
)

type Job struct {
	InputPath string
	OutPath   string
	Image     image.Image
	Err       error
}

var keepAspect bool

func loadImage(paths []string) <-chan Job {
	out := make(chan Job)
	go func() {
		defer close(out)
		for _, p := range paths {
			job := Job{
				InputPath: p,
				OutPath:   strings.Replace(p, "images/", "images/output/", 1),
			}
			img, err := imageprocessing.ReadImage(p)
			if err != nil {
				job.Err = err
			} else {
				job.Image = img
			}
			out <- job
		}
	}()
	return out
}

func resizeStage(in <-chan Job) <-chan Job {
	out := make(chan Job)
	go func() {
		defer close(out)
		for job := range in {
			if job.Err == nil {
				if keepAspect {
					job.Image = imageprocessing.ResizeKeepAspect(job.Image, 500)
				} else {
					job.Image = imageprocessing.Resize(job.Image)
				}
			}
			out <- job
		}
	}()
	return out
}

func grayscaleStage(in <-chan Job) <-chan Job {
	out := make(chan Job)
	go func() {
		defer close(out)
		for job := range in {
			if job.Err == nil {
				job.Image = imageprocessing.Grayscale(job.Image)
			}
			out <- job
		}
	}()
	return out
}

func saveStage(in <-chan Job) <-chan Job {
	out := make(chan Job)
	go func() {
		defer close(out)
		for job := range in {
			if job.Err == nil {
				if err := imageprocessing.WriteImage(job.OutPath, job.Image); err != nil {
					job.Err = err
				}
			}
			out <- job
		}
	}()
	return out
}

func RunConcurrent(paths []string) []Job {
	pipeline := saveStage(grayscaleStage(resizeStage(loadImage(paths))))
	var results []Job
	for j := range pipeline {
		results = append(results, j)
	}
	return results
}

func RunSequential(paths []string) []Job {
	results := make([]Job, 0, len(paths))
	for _, p := range paths {
		job := Job{
			InputPath: p,
			OutPath:   strings.Replace(p, "images/", "images/output/", 1),
		}
		img, err := imageprocessing.ReadImage(p)
		if err != nil {
			job.Err = err
			results = append(results, job)
			continue
		}
		if keepAspect {
			img = imageprocessing.ResizeKeepAspect(img, 500)
		} else {
			img = imageprocessing.Resize(img)
		}
		img = imageprocessing.Grayscale(img)
		if err := imageprocessing.WriteImage(job.OutPath, img); err != nil {
			job.Err = err
		}
		job.Image = img
		results = append(results, job)
	}
	return results
}

// ---------- main ----------

func main() {
	mode := flag.String("mode", "concurrent",
		"Running Mode: concurrent (goroutine pipeline) or sequential")
	flag.BoolVar(&keepAspect, "keep-aspect", false,
		"Keep original aspect ratio (scale longest side to 500px)")
	flag.Parse()

	paths := []string{
		"images/image1.jpeg",
		"images/image2.jpeg",
		"images/image3.jpeg",
		"images/image4.jpeg",
	}

	if err := os.MkdirAll("images/output", 0o755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	fmt.Printf("Mode: %s | Keep Aspect Ratio: %v\n", *mode, keepAspect)

	start := time.Now()
	var results []Job
	switch *mode {
	case "sequential":
		results = RunSequential(paths)
	case "concurrent":
		results = RunConcurrent(paths)
	default:
		fmt.Fprintf(os.Stderr, "Unknown mode=%q (should be concurrent or sequential)\n", *mode)
		os.Exit(2)
	}
	elapsed := time.Since(start)

	ok := 0
	for _, j := range results {
		base := filepath.Base(j.InputPath)
		if j.Err != nil {
			fmt.Printf("  ✗ %s : %v\n", base, j.Err)
		} else {
			fmt.Printf("  ✓ %s → %s\n", base, j.OutPath)
			ok++
		}
	}
	fmt.Printf("\nCompleted %d/%d, Total Time: %v\n", ok, len(results), elapsed)
}
