package model

type Severity string

const (
	SeverityLow    Severity = "LOW"
	SeverityMedium Severity = "MEDIUM"
	SeverityHigh   Severity = "HIGH"
)

type Problem struct {
	Severity       Severity `json:"severity" yaml:"severity"`
	RuleName       string   `json:"rule_name" yaml:"rule_name"`
	Field          string   `json:"field,omitempty" yaml:"field,omitempty"`
	Value          string   `json:"value,omitempty" yaml:"value,omitempty"`
	Description    string   `json:"description" yaml:"description"`
	Recommendation string   `json:"recommendation" yaml:"recommendation"`
}
