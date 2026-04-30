package analyzer

import (
	"fmt"
	"io"

	"config_analyzer/internal/config"
	"config_analyzer/internal/model"
	"config_analyzer/internal/rules"
)

type Analyzer struct {
	configPath string
}

func New() *Analyzer {
	return &Analyzer{}
}

func (a *Analyzer) SetConfigPath(path string) {
	a.configPath = path
}

func (a *Analyzer) AnalyzeFile(path string) ([]model.Problem, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return a.runChecks(cfg, path), nil
}

func (a *Analyzer) AnalyzeReader(r io.Reader, formatHint string) ([]model.Problem, error) {
	cfg, err := config.LoadFromReader(r, formatHint)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return a.runChecks(cfg, ""), nil
}

func (a *Analyzer) AnalyzeBytes(data []byte) ([]model.Problem, error) {
	cfg, err := config.LoadFromReader(&byteReader{data: data}, "")
	if err != nil {
		return nil, err
	}
	return a.runChecks(cfg, ""), nil
}

func (a *Analyzer) runChecks(cfg map[string]interface{}, filePath string) []model.Problem {
	var problems []model.Problem

	allRules := rules.All()

	if filePath != "" && a.configPath == "" {
		a.configPath = filePath
	}

	if a.configPath != "" {
		allRules = append(allRules, &rules.FilePermRule{ConfigPath: a.configPath})
	}

	for _, rule := range allRules {
		problems = append(problems, rule.Check(cfg)...)
	}

	return problems
}

type byteReader struct {
	data []byte
	pos  int
}

func (r *byteReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
