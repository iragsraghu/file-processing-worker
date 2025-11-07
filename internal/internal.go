package processor

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/iragsraghu/file-processing-worker/utils"
)

type FileResult struct {
	Filename  string `json:"filename"`
	Status    string `json:"status"`
	MD5       string `json:"md5,omitempty"`
	Error     string `json:"error,omitempty"`
	Timestamp string `json:"timestamp"`
}

// ProcessInputDir scans the input folder for r directories
func ProcessInputDir(inputDir string, maxConcurrency int) (int, error) {
	count := 0
	entries, err := os.ReadDir(inputDir)
	if err != nil {
		return count, fmt.Errorf("read input dir: %w", err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		name := e.Name()
		if strings.HasPrefix(name, "r_") {
			count++
			folderPath := filepath.Join(inputDir, name)
			log.Printf("\nProcessing folder: %s", folderPath)
			if err := processFolder(folderPath, maxConcurrency); err != nil {
				log.Printf("Error processing folder %s: %v", folderPath, err)
			}
		}
	}
	return count, nil
}

// processFolder handles each r folder concurrently
func processFolder(folderPath string, maxConcurrency int) error {
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return fmt.Errorf("read folder: %w", err)
	}

	var wg sync.WaitGroup
	resultsCh := make(chan FileResult, len(entries))
	workers := make(chan int, maxConcurrency)

	// initialize worker pool with IDs 1..maxConcurrency
	for i := 1; i <= maxConcurrency; i++ {
		workers <- i
	}

	totalFiles := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		totalFiles++
		fname := entry.Name()
		fullpath := filepath.Join(folderPath, fname)

		wg.Add(1)
		go func(fp, fn string) {
			defer wg.Done()

			workerID := <-workers // assigning workers
			fmt.Printf("worker %d ---> processing %s\n", workerID, fn)

			res := FileResult{
				Filename:  fn,
				Timestamp: time.Now().String(),
			}

			md5sum, err := utils.MD5File(fp)
			if err != nil {
				res.Status = "error"
				res.Error = err.Error()
			} else {
				res.Status = "success"
				res.MD5 = md5sum
			}

			resultsCh <- res
			fmt.Printf("worker %d finished ---> %s (%s)\n", workerID, fn, res.Status)
			workers <- workerID // release worker ID
		}(fullpath, fname)
	}

	wg.Wait()
	close(resultsCh) // closing result channel

	// collect results and count stats
	var results []FileResult
	successCount, failedCount := 0, 0
	for r := range resultsCh {
		results = append(results, r)
		if r.Status == "error" {
			failedCount++
		} else {
			successCount++
		}
	}

	// Write atomic log: log.tmp -> log.json
	tmp := filepath.Join(folderPath, "log.tmp")
	final := filepath.Join(folderPath, "log.json")

	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create log.tmp: %w", err)
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(results); err != nil {
		f.Close()
		return fmt.Errorf("encode log: %w", err)
	}
	f.Close()

	if err := os.Rename(tmp, final); err != nil {
		return fmt.Errorf("rename log: %w", err)
	}

	// Rename folder based on result
	base := filepath.Base(folderPath)
	var newName string
	if failedCount > 0 {
		newName = "f_" + strings.TrimPrefix(base, "r_")
	} else {
		newName = "d_" + strings.TrimPrefix(base, "r_")
	}

	newPath := filepath.Join(filepath.Dir(folderPath), newName)
	if err := os.Rename(folderPath, newPath); err != nil {
		return fmt.Errorf("rename folder: %w", err)
	}

	fmt.Printf("Summary for %s → %s: %d success, %d failed\n", base, newName, successCount, failedCount)
	fmt.Println()
	return nil
}
