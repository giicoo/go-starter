# Starter

## Libs
- Марштутизатор [go-chi](https://github.com/go-chi/chi)
- БД [pgxpool](https://github.com/jackc/pgx)
- Конфиг [cleanenv](https://github.com/ilyakaznacheev/cleanenv)
- Миграции [goose](https://github.com/pressly/goose)
___

## Architecture
### Layer Architecture
1. Transport - DTO
2. Service(usecase) - Entity
3. Repository - DAO
---
## Structure
```
.
├── bin/                    # Скомпилированные бинарные файлы
├── cmd/
│   └── app/
│       └── main.go         # Точка входа: инициализация конфига, логгера и запуск сервера
├── configs/
│   └── config.yaml         # Конфигурационные файлы приложения
├── docs/                   # Сгенерированная документация API (Swagger/OpenAPI)
├── internal/               # Приватный код приложения (нельзя импортировать извне)
│   ├── app/                # "Оркестратор": сборка всех слоев (DI контейнер, инициализация зависимостей)
│   ├── config/             # Код для парсинга и валидации конфигурации
│   ├── domain/             # Бизнес-сущности (Entity) 
│   ├── infra/              # Реализации внешних систем:
│   │   ├── postgres/       # Работа с БД 
│   │   ├── redis/          # Кэширование (сейчас нет)
│   │   └── kafka/          # Очередь сообщений (продюсеры/консьюмеры) (сейчас нет)
│   ├── repository/         # Реализация репозиториев и DAO
│   ├── service/            # Бизнес-логика (UseCases): связывает domain и infra
│   └── transport/          # Внешние интерфейсы:
│       └── http/           # Маршруты (chi), хендлеры и DTO
├── migrations/             # SQL файлы для миграции базы данных (Goose, Migrate)
├── .env.example            # Пример переменных окружения для команды
├── .gitignore              # Список игнорируемых файлов для Git
├── docker-compose.yaml     # Описание окружения (Postgres, Redis, Kafka) для локальной разработки
├── go.mod                  # Зависимости проекта
├── go.sum                  # Контрольные суммы зависимостей
├── README.md               # Документация проекта
└── Taskfile.yml            # Альтернатива Makefile: команды для запуска, сборки и тестов
```

## Launch
```
docker-compose up -d 
task run
```
