package rules

import "config_analyzer/internal/model"

type DebugLogRule struct{}

func (r *DebugLogRule) Name() string { return "debug_log" }

func (r *DebugLogRule) Severity() model.Severity { return model.SeverityLow }

func (r *DebugLogRule) Check(cfg map[string]any) []model.Problem {
	level := GetString(cfg, "log", "level")

	if level == "debug" {
		return []model.Problem{{
			Severity:       r.Severity(),
			RuleName:       r.Name(),
			Field:          "log.level",
			Value:          level,
			Description:    "Логирование в debug-режиме",
			Recommendation: "Поменяйте режим на более избирательный (info+)",
		}}
	}
	return nil
}
