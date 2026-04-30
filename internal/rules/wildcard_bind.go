package rules

import "config_analyzer/internal/model"

type WildcardBindRule struct{}

func (r *WildcardBindRule) Name() string { return "wildcard_bind" }

func (r *WildcardBindRule) Severity() model.Severity { return model.SeverityMedium }

func (r *WildcardBindRule) Check(cfg map[string]any) []model.Problem {
	v, ok := cfg["bind"]
	if !ok {
		return nil
	}

	s, ok := v.(string)
	if !ok || s != "0.0.0.0" {
		return nil
	}

	return []model.Problem{{
		Severity:       r.Severity(),
		RuleName:       r.Name(),
		Field:          "bind",
		Value:          "0.0.0.0",
		Description:    "Приложение слушает на всех сетевых интерфейсах (0.0.0.0)",
		Recommendation: "Ограничьте привязку до localhost (127.0.0.1) или укажите конкретный IP",
	}}
}
