# Quizlet по Второй мировой войне

Интерактивный Telegram-бот для проверки знаний по истории Второй мировой войны. Проект по истории.

Бот задаёт вопросы с вариантами ответов, считает правильные ответы и показывает итоговый результат в конце викторины.

## Стек технологий

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.24 |
| База данных | PostgreSQL 16 |
| Контейнеризация | Docker + Docker Compose |
| Telegram API | [go-telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api) |
| Конфигурация | godotenv |
| Драйвер БД | lib/pq |

## Запуск

**1. Клонировать репозиторий**

```bash
git clone https://github.com/ogrock3t/tg-quizlet-golang.git
cd tg-quizlet-golang
```

**2. Создать `.env` файл**

```bash
cp env.example .env
```

Заполнить переменные:

```env
TELEGRAM_TOKEN=your_bot_token_here

DB_HOST=postgres
DB_PORT=5432
DB_USER=quizlet
DB_PASSWORD=quizlet_pass
DB_NAME=quizlet
```

**3. Запустить через Docker Compose**

```bash
docker compose up --build
```

Бот запустится вместе с PostgreSQL. Миграции применяются автоматически при старте.

## Структура проекта

```
.
├── cmd/bot/          # Точка входа
├── internal/
│   ├── bot/          # Логика бота и обработчики
│   ├── db/           # Работа с базой данных
│   └── models/       # Модели данных
├── migrations/       # SQL-миграции и seed-данные
├── Dockerfile
└── docker-compose.yml
```
