# Crematorium Oven Management API

Профессиональное API для управления кремационной печью с полным мониторингом, логированием и веб-интерфейсом.

## Quick Start

### Создание конфигурационного файла

Создайте `config.yml` файл в директории `./config` и настройте в соответствии `config.yml.example`

### Локальный запуск

```bash
# 1. Клонировать репозиторий
git clone https://github.com/RaevNur/cremation_oven.git
cd cremation_oven

# 2. Установить зависимости
go mod download

# 3. Запустить приложение
go run ./cmd/app/main.go
```

### Docker

```bash
docker build -t crematorium-api .
docker run -p 8080:8080 crematorium-api
```

## Функциональность

### Основные возможности

### Режимы работы

| Режим | Описание | Действия |
|-------|----------|----------|
| `standby` | Ожидание | Готов к работе |
| `heating` | Нагрев | Достижение целевой температуры |
| `cooling` | Охлаждение | Снижение до безопасной температуры |
| `error` | Ошибка | Требует вмешательства оператора |

### Диапазоны параметров

- **Температура**: 0°C - 100°C
- **Время работы**: 1 - 1440 минут

## API Документация

### Базовый URL: `http://localhost:8080/api/v1`

### Swagger UI: `http://localhost:8080/swagger/index.html`
