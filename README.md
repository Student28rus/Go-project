# movie-search-app

## Фронтенд

React + Vite frontend запускается из корневой папки проекта.

```bash
npm install
npm run dev
```

По умолчанию frontend запустится на:

```text
http://localhost:5173
```

## Бэкенд

Сервер Go находится в папке `backend`.

```bash
cd backend
go mod tidy
go run cmd/main.go
```

По умолчанию backend доступен на:

```text
http://localhost:8081
```

Swagger документация:

```text
http://localhost:8081/swagger/index.html
```

## Запуск вместе

Откройте два терминала:

1. В одном терминале запустите backend:

```bash
cd backend
go run cmd/main.go
```

2. В другом терминале запустите frontend:

```bash
npm run dev
```

Frontend по умолчанию обращается к backend на `http://localhost:8081`.

Если нужно переопределить адрес backend, создайте файл `.env` с переменной:

```bash
VITE_API_URL=http://localhost:8081
```

## Backend API

- `GET /api/projects`
- `GET /api/projects/:id`
- `GET /api/services`
- `GET /api/reviews`
- `GET /api/gallery`
- `POST /api/order`
- `GET /api/movies?query={query}`
- `GET /api/movies/:id`
