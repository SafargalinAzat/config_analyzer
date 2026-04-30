package recursive

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"config_analyzer/internal/analyzer"
	"config_analyzer/internal/config"
	"config_analyzer/internal/model"
)

type FileResult struct {
	Path     string          `json:"path"`
	Problems []model.Problem `json:"problems"`
	Error    string          `json:"error,omitempty"`
}

func AnalyzeDir(dir string) ([]FileResult, error) {
	var results []FileResult

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !config.IsConfigFile(path) {
			return nil
		}

		a := analyzer.New()
		a.SetConfigPath(path)
		problems, err := a.AnalyzeFile(path)
		if err != nil {
			results = append(results, FileResult{Path: path, Error: err.Error()})
		} else {
			results = append(results, FileResult{Path: path, Problems: problems})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk directory: %w", err)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})

	return results, nil
}

func PrintResults(results []FileResult) {
	totalProblems := 0
	totalFiles := 0
	totalErrors := 0

	for _, r := range results {
		if r.Error != "" {
			fmt.Fprintf(os.Stderr, "%s: %s\n", r.Path, r.Error)
			totalErrors++
			continue
		}
		totalFiles++

		if len(r.Problems) == 0 {
			continue
		}
		totalProblems += len(r.Problems)

		fmt.Printf("\n%s\n", r.Path)
		for _, p := range r.Problems {
			fmt.Printf("  [%s] %s\n", p.Severity, p.Description)
			fmt.Printf("  Field: %s\n", p.Field)
			if p.Value != "" {
				fmt.Printf("  Value: %s\n", p.Value)
			}
			fmt.Printf("  -> %s\n", p.Recommendation)
		}
	}

	fmt.Printf("\nSummary: %d files, %d problems, %d errors\n", totalFiles, totalProblems, totalErrors)
}
