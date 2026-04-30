package rules

import (
	"strings"

	"config_analyzer/internal/model"
)

type WeakAlgoRule struct{}

func (r *WeakAlgoRule) Name() string { return "weak_algorithm" }

func (r *WeakAlgoRule) Severity() model.Severity { return model.SeverityHigh }

var modernAlgorithms = map[string]bool{
	"sha-256": true,
	"sha256":  true,
	"sha-384": true,
	"sha384":  true,
	"sha-512": true,
	"sha512":  true,
}

func (r *WeakAlgoRule) Check(cfg map[string]any) []model.Problem {
	v, ok := cfg["algorithm"]
	if !ok {
		return nil
	}

	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}

	lower := strings.ToLower(strings.TrimSpace(s))
	if modernAlgorithms[lower] {
		return nil
	}

	return []model.Problem{{
		Severity:       r.Severity(),
		RuleName:       r.Name(),
		Field:          "algorithm",
		Value:          s,
		Description:    "Используется нерекомендованный алгоритм: " + s,
		Recommendation: "Используйте один из современных: SHA-256, SHA-3, AES-GCM, ChaCha20, BLAKE2, Argon2",
	}}
}
