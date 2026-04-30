package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func Load(path string) (map[string]interface{}, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		return parseYAML(f)
	case ".json":
		return parseJSON(f)
	default:
		return nil, fmt.Errorf("неподдерживаемый формат файла: %s (поддерживаемые форматы: .json, .yaml, .yml)", ext)
	}
}

func LoadFromReader(r io.Reader, formatHint string) (map[string]interface{}, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения из reader: %w", err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, fmt.Errorf("пустой ввод")
	}

	switch strings.ToLower(formatHint) {
	case "json":
		return parseJSONBytes(data)
	case "yaml", "yml":
		return parseYAMLBytes(data)
	default:
		if cfg, err := parseJSONBytes(data); err == nil {
			return cfg, nil
		}
		if cfg, err := parseYAMLBytes(data); err == nil {
			return cfg, nil
		}
		return nil, fmt.Errorf("ошибка парсинга как JSON или YAML")
	}
}

func parseJSON(r io.Reader) (map[string]interface{}, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return parseJSONBytes(data)
}

func parseJSONBytes(data []byte) (map[string]interface{}, error) {
	var cfg map[string]interface{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}
	return cfg, nil
}

func parseYAML(r io.Reader) (map[string]interface{}, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return parseYAMLBytes(data)
}

func parseYAMLBytes(data []byte) (map[string]interface{}, error) {
	var cfg map[string]interface{}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("ошибка парсинга YAML: %w", err)
	}
	return cfg, nil
}

func IsConfigFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".json" || ext == ".yaml" || ext == ".yml"
}
