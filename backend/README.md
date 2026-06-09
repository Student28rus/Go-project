# Backend for movie-search-app

## Запуск

1. Перейти в каталог backend:

```bash
cd backend
```

2. Установить зависимости и собрать модуль:

```bash
go mod tidy
go build ./...
```

3. Запустить сервер:

```bash
go run cmd/main.go
```

## Swagger

Документация доступна по адресу:

```text
http://localhost:8081/swagger/index.html
```

## API

- `GET /api/projects`
- `GET /api/projects/:id`
- `GET /api/services`
- `GET /api/reviews`
- `GET /api/gallery`
- `POST /api/order`
- `GET /api/movies?query={query}`
- `GET /api/movies/:id`

## Переменные среды

- `PORT` — порт сервера, по умолчанию `8081`
- `ALLOWED_ORIGINS` — разрешённый источник CORS, по умолчанию `http://localhost:5173`
- `OMDB_API_KEY` — ключ OMDB для поиска фильмов
