package rules

import (
	"config_analyzer/internal/model"
	"os"
)

type FilePermRule struct {
	ConfigPath string
}

func (r *FilePermRule) Name() string { return "file_permissions" }

func (r *FilePermRule) Severity() model.Severity { return model.SeverityMedium }

func (r *FilePermRule) Check(cfg map[string]any) []model.Problem {
	if r.ConfigPath == "" {
		return nil
	}

	info, err := os.Stat(r.ConfigPath)
	if err != nil {
		return nil
	}

	perm := info.Mode().Perm()
	var problems []model.Problem

	if perm&0004 != 0 {
		problems = append(problems, model.Problem{
			Severity:       model.SeverityMedium,
			RuleName:       r.Name(),
			Field:          r.ConfigPath,
			Value:          perm.String(),
			Description:    "Конфигурационный файл доступен на чтение всем",
			Recommendation: "Установите права 640 или 600: chmod 640 " + r.ConfigPath,
		})
	}

	if perm&0002 != 0 {
		problems = append(problems, model.Problem{
			Severity:       model.SeverityHigh,
			RuleName:       r.Name(),
			Field:          r.ConfigPath,
			Value:          perm.String(),
			Description:    "Конфигурационный файл доступен на запись всем",
			Recommendation: "Установите права 640 или 600: chmod 640 " + r.ConfigPath,
		})
	}

	return problems
}
