package rules

import "config_analyzer/internal/model"

type PlainPasswordRule struct{}

func (r *PlainPasswordRule) Name() string { return "plain_password" }

func (r *PlainPasswordRule) Severity() model.Severity { return model.SeverityHigh }

func (r *PlainPasswordRule) Check(cfg map[string]any) []model.Problem {
	v, ok := cfg["plain_password"]
	if !ok {
		return nil
	}

	if b, ok := v.(bool); ok && b {
		return []model.Problem{{
			Severity:       r.Severity(),
			RuleName:       r.Name(),
			Field:          "plain_password",
			Value:          "true",
			Description:    "Пароль указан в открытом виде в конфигурации",
			Recommendation: "Используйте переменные окружения или секретное хранилище",
		}}
	}

	return nil
}
