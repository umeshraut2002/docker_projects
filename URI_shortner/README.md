# Go URL Shortener API

Production-oriented URL Shortener REST API built with Go + Gin + GORM + PostgreSQL.

## Requirements

- Go 1.24+
- PostgreSQL

## Env vars

See `.env.example`.

Required:

- `APP_PORT`
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`
- `BASE_URL`

## Run locally

```bash
# from repo root
cp .env.example .env

# (optional) install deps
go mod tidy

go run ./cmd/server
```

The server listens on `APP_PORT` and exposes:

- `GET /health`
- `POST /api/v1/shorten`
- `GET /:shortCode` (redirect)
- `GET /api/v1/urls`
- `PUT /api/v1/urls/:id`
- `DELETE /api/v1/urls/:id`

## API

### Create short URL

`POST /api/v1/shorten`

Body:

```json
{ "originalUrl": "https://example.com" }
```

Response `201`:

```json
{
  "id": "...",
  "originalUrl": "https://example.com",
  "shortCode": "AbC123_-",
  "clickCount": 0,
  "shortUrl": "http://localhost:8080/AbC123_-"
}
```

### Redirect

`GET /:shortCode`

Returns `302` redirect to `originalUrl`.

### List all URLs

`GET /api/v1/urls`

Response `200`:

```json
{
  "urls": [
    {
      "id": "...",
      "originalUrl": "https://example.com",
      "shortCode": "AbC123_-",
      "clickCount": 12,
      "shortUrl": "http://localhost:8080/AbC123_-"
    }
  ]
}
```

### Update URL

`PUT /api/v1/urls/:id`

Body:

```json
{ "originalUrl": "https://example.com/new", "shortCode": "NewCode" }
```

Response `200` returns updated record.

### Delete URL

`DELETE /api/v1/urls/:id`

Response `200`:

```json
{ "status": "deleted" }
```

## Notes

- `migrations/` provides a SQL migration file.
- The code also enables `AutoMigrate(&models.URL{})` for easier local running.

