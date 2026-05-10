# LitePrompt Configurator

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen)]()

**LitePrompt Configurator** — консольный инструмент на Go для сборки исполняемых промптов из набора декларативных модулей. Позволяет управлять сложными системными инструкциями через модульную архитектуру с поддержкой приоритетов, фильтрации и шаблонизации.

## 🚀 Возможности

- **Модульная архитектура**: Разбивайте промпты на логические блоки (task, output, style, constraint, tools)
- **Два формата модулей**: YAML frontmatter (`---`) и компактный формат (`@id:...`)
- **Приоритизация**: Контролируйте порядок применения модулей (1 = высший приоритет)
- **Фильтрация**: Включайте/исключайте модули через флаг `active`
- **Шаблонизация**: Подстановка переменных `{{MODULES_BLOCK}}` и `{{USER_QUERY}}`
- **Валидация**: Проверка ID, приоритетов и форматов данных
- **Детерминизм**: Одинаковый вход → идентичный выход
- **Офлайн-работа**: Никаких внешних зависимостей и сетевых запросов
- **Кроссплатформенность**: Linux, macOS, Windows

## 📦 Установка

### Из исходников
```bash
git clone https://github.com/satarics/LitePrompt.git
cd LitePrompt
go build -o liteprompt-config ./cmd/liteprompt-config
```

### Через Go install
```bash
go install github.com/satarics/LitePrompt/cmd/liteprompt-config@latest
```

### Готовые бинарники
Скачайте предустановленный бинарный файл из [Releases](https://github.com/satarics/LitePrompt/releases).

## 🚀 Быстрый старт

### 1. Создайте структуру проекта
```bash
mkdir -p my-project/{modules,templates}
cd my-project
```

### 2. Создайте модуль (modules/task_basic.md)
```markdown
---
id: TASK_BASIC
active: true
priority: 1
scope: task
---
Ты — полезный ассистент. Отвечай точно и по делу.
```

### 3. Создайте ещё один модуль (modules/format_json.md)
```markdown
---
id: FORMAT_JSON
active: true
priority: 2
scope: output
---
Твой ответ должен быть в формате JSON с полями: status, message, data.
```

### 4. Создайте шаблон (templates/meta.txt)
```text
# СИСТЕМНАЯ ИНСТРУКЦИЯ
{{MODULES_BLOCK}}

# ПОЛЬЗОВАТЕЛЬСКИЙ ЗАПРОС
{{USER_QUERY}}
```

### 5. Создайте конфигурацию (modules.list)
```text
modules/task_basic.md
modules/format_json.md
# modules/style_brief.md  # закомментировано — не включается
```

### 6. Соберите промпт
```bash
./liteprompt-config modules.list templates/meta.txt "Привет, как дела?" > prompt.txt
```

### Результат (prompt.txt)
```text
# СИСТЕМНАЯ ИНСТРУКЦИЯ
### [1] TASK_BASIC
Ты — полезный ассистент. Отвечай точно и по делу.

### [2] FORMAT_JSON
Твой ответ должен быть в формате JSON с полями: status, message, data.

# ПОЛЬЗОВАТЕЛЬСКИЙ ЗАПРОС
Привет, как дела?
```

## 📖 Использование

### Синтаксис командной строки
```bash
liteprompt-config [FLAGS] <config-file> <template-file> [user-query]
```

### Позиционные аргументы
| Аргумент | Описание | Обязательный |
|----------|----------|--------------|
| `config-file` | Путь к файлу конфигурации со списком модулей | ✅ Да |
| `template-file` | Путь к файлу шаблона мета-промпта | ✅ Да |
| `user-query` | Текст пользовательского запроса | ❌ Нет* |

\* Если не указан, запрос читается из `stdin`

### Флаги
| Флаг | Тип | Описание | По умолчанию |
|------|-----|----------|--------------|
| `--output, -o` | string | Путь для записи результата (stdout если не указан) | `""` |
| `--verbose, -v` | bool | Вывод отладочной информации в stderr | `false` |
| `--strict` | bool | Прерывать сборку при первой ошибке валидации | `false` |
| `--version` | bool | Вывод версии и завершение | `false` |
| `--help, -h` | bool | Вывод справки и завершение | `false` |

### Примеры

#### Базовое использование
```bash
./liteprompt-config modules.list template.txt "Какая погода?"
```

#### Чтение запроса из stdin
```bash
echo "Расскажи анекдот" | ./liteprompt-config modules.list template.txt
```

#### Запись в файл
```bash
./liteprompt-config -o output.txt modules.list template.txt "Запрос"
```

#### Режим строгой валидации
```bash
./liteprompt-config --strict modules.list template.txt "Запрос"
```

#### Отладочный вывод
```bash
./liteprompt-config -v modules.list template.txt "Запрос" 2>&1
```

## 📝 Форматы модулей

### Frontmatter (основной формат)
```yaml
---
id: MODULE_ID
active: true
priority: 2
scope: output
---
Текст инструкции модели...
```

### Компактный формат
```text
@id:MODULE_ID @active:true @priority:2 @scope:output
Текст инструкции модели...
```

### Чистый текст (без метаданных)
```text
Просто текст инструкции без метаданных.
```
*Для чистого текста требуются обязательные поля в других источниках или будут использованы значения по умолчанию.*

### Поля метаданных

| Поле | Тип | Обязательное | По умолчанию | Описание |
|------|-----|--------------|--------------|----------|
| `id` | string | ✅ Да | — | Уникальный ID: `^[A-Z][A-Z0-9_]{2,63}$` |
| `active` | bool | ❌ Нет | `true` | Флаг включения модуля |
| `priority` | int | ✅ Да | — | Приоритет: [1, 1000] |
| `scope` | string | ❌ Нет | `""` | Область: `task`, `output`, `style`, `constraint`, `tools` |

## 🔧 Конфигурационный файл

Текстовый файл, одна строка — один путь к модулю:
```text
# modules.list
modules/task_basic.md
modules/format_json.md
# modules/style_brief.md  # закомментировано — не включается
modules/advanced/reasoning.md
```

- Пустые строки игнорируются
- Строки, начинающиеся с `#`, считаются комментариями
- Пути могут быть относительными или абсолютными

## 🎯 Шаблоны

Шаблоны поддерживают переменные для подстановки:

| Переменная | Описание |
|------------|----------|
| `{{MODULES_BLOCK}}` | Отформатированный блок всех активных модулей |
| `{{USER_QUERY}}` | Пользовательский запрос из аргумента или stdin |

### Экранирование
Используйте двойные фигурные скобки для экранирования:
```text
Это literal {{VARIABLE}} не будет заменён.
```

## ⚠️ Обработка ошибок

| Сценарий | Код выхода |
|----------|------------|
| Успешная сборка | `0` |
| Файл не найден | `1` |
| Ошибка парсинга frontmatter | `2` |
| Некорректное значение поля | `3` |
| Ошибка подстановки в шаблон | `4` |

Дублирующийся `id` модулей вызывает предупреждение (код `0`), используется первое вхождение.

## 🧪 Тестирование

```bash
# Запустить все тесты
go test ./...

# Запустить с покрытием
go test -cover ./...

# Запустить тесты конкретного пакета
go test ./internal/module/...

# Запустить с verbose выводом
go test -v ./...
```

## 📁 Структура проекта

```
LitePrompt/
├── cmd/
│   └── liteprompt-config/
│       └── main.go          # Точка входа CLI
├── internal/
│   ├── config/              # Загрузка конфигурации
│   ├── module/              # Парсинг и валидация модулей
│   ├── sort/                # Сортировка модулей
│   ├── builder/             # Сборка промпта
│   └── output/              # Вывод результата
├── testdata/                # Тестовые данные
│   ├── modules/             # Примеры модулей
│   ├── templates/           # Примеры шаблонов
│   └── expected/            # Ожидаемые результаты
├── examples/                # Примеры использования
├── go.mod
├── go.sum
├── README.md
├── CHANGELOG.md
└── Makefile
```

## 🛠 Разработка

### Требования
- Go ≥ 1.21
- Git

### Сборка
```bash
# Локальная сборка
go build -o liteprompt-config ./cmd/liteprompt-config

# Кросс-компиляция
GOOS=linux GOARCH=amd64 go build -o dist/liteprompt-config-linux-amd64 ./cmd/liteprompt-config
GOOS=darwin GOARCH=arm64 go build -o dist/liteprompt-config-darwin-arm64 ./cmd/liteprompt-config
GOOS=windows GOARCH=amd64 go build -o dist/liteprompt-config-windows-amd64.exe ./cmd/liteprompt-config
```

### Линтинг
```bash
go fmt ./...
go vet ./...
```

## 📄 Лицензия

MIT License — см. файл [LICENSE](LICENSE) для деталей.

## 🤝 Вклад в проект

1. Форкните репозиторий
2. Создайте ветку (`git checkout -b feature/amazing-feature`)
3. Закоммитьте изменения (`git commit -m 'Add amazing feature'`)
4. Запушьте ветку (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📞 Контакты

- **GitHub**: [@satarics](https://github.com/satarics)
- **Issues**: [Сообщить о проблеме](https://github.com/satarics/LitePrompt/issues)

## 🗺 Дорожная карта

- [ ] Поддержка зависимостей между модулями (`depends_on`)
- [ ] Условная логика в шаблонах
- [ ] Плагины для кастомных процессоров
- [ ] GUI для визуальной сборки промптов
- [ ] Интеграция с популярными LLM-клиентами

---

**LitePrompt Configurator v1.0** — Собирайте промпты как конструктор! 🧩
