package rules

import "config_analyzer/internal/model"

type Rule interface {
	Name() string
	Severity() model.Severity
	Check(cfg map[string]any) []model.Problem
}

func GetString(cfg map[string]any, keys ...string) string {
	current := cfg
	for i, key := range keys {
		if i == len(keys)-1 {
			if v, ok := current[key]; ok {
				if s, ok := v.(string); ok {
					return s
				}
			}
			return ""
		}
		if nested, ok := current[key].(map[string]any); ok {
			current = nested
		} else {
			return ""
		}
	}
	return ""
}
