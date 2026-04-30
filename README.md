# config-analyzer

Утилита для анализа конфигурационных файлов (JSON/YAML), которая выявляет потенциально опасные настройки.

## Флаги

```
-s, --silent     не выходить с ошибкой если найдены проблемы
--stdin          читать конфигурацию из стандартного ввода
--dir            рекурсивно анализировать директорию
--server         запустить HTTP сервер
--grpc           запустить gRPC сервер
--http-addr      адрес HTTP сервера (по умолчанию :8080)
--grpc-addr      адрес gRPC сервера (по умолчанию :50051)
```

## Использование

```bash
go build -o config-analyzer .

# анализ одного файла
./config-analyzer config.yaml

# чтение из stdin
cat config.json | ./config-analyzer --stdin

# тихий режим - exit code 0, даже если есть проблемы
./config-analyzer -s config.yaml

# рекурсивный обход директории
./config-analyzer configs/
# или явно
./config-analyzer --dir configs/

# запуск серверов
./config-analyzer --server
./config-analyzer --grpc
```

Если передан путь к директории без флага `--dir`, утилита определяет это автоматически.

## Правила проверки

- **debug_log** (LOW) — логирование в debug-режиме, поле `log.level`
- **plain_password** (HIGH) — пароль в открытом виде, поле `plain_password`
- **wildcard_bind** (MEDIUM) — привязка к 0.0.0.0, поле `bind`
- **tls_disabled** (HIGH) — TLS отключён, поле `tls_disabled`
- **weak_algorithm** (HIGH) — алгоритм не из списка современных (SHA-256/384/512), поле `algorithm`
- **file_permissions** (MEDIUM) — файл конфига доступен на чтение всем (проверка через `os.Stat`)

Все правила проверяют конкретные поля в корне конфига.

## Как добавить правило

Написать структуру с методом `Check` и зарегистрировать в `registry.go`:

```go
type MyRule struct{}

func (r *MyRule) Name() string             { return "my_rule" }
func (r *MyRule) Severity() model.Severity { return model.SeverityMedium }
func (r *MyRule) Check(cfg map[string]any) []model.Problem {
    // ...
}
```

## REST API

```
POST /analyze
Content-Type: application/json

{"plain_password": true, "tls_disabled": true}
```

Ответ - JSON со списком проблем и их количеством.

## gRPC API

Один метод `Analyze`. Принимает конфиг строкой, возвращает список проблем. В случае ошибки парсинга возвращает gRPC статус `InvalidArgument`.