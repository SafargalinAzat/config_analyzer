package rules

import "config_analyzer/internal/model"

type TLSDisabledRule struct{}

func (r *TLSDisabledRule) Name() string { return "tls_disabled" }

func (r *TLSDisabledRule) Severity() model.Severity { return model.SeverityHigh }

func (r *TLSDisabledRule) Check(cfg map[string]any) []model.Problem {
	v, ok := cfg["tls_disabled"]
	if !ok {
		return nil
	}

	if b, ok := v.(bool); ok && b {
		return []model.Problem{{
			Severity:       r.Severity(),
			RuleName:       r.Name(),
			Field:          "tls_disabled",
			Value:          "true",
			Description:    "TLS/SSL отключён - трафик передаётся в открытом виде",
			Recommendation: "Включите TLS и настройте сертификаты для шифрования трафика",
		}}
	}

	return nil
}
