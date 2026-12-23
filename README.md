# Way of working

This repository is read-only, click on "Use this template" => "Create a new repository" and work on your copy just as you would on a live one. \
Please make sure the first commit on your repo is the fresh copy of the original repository, please start your work from the second commit only. \
Once you are satisfied with your work, please send your public repository url to the hiring manager.

# Hiring instructions

Please refer to [these instructions](INSTRUCTIONS.md).

# Ads API

A small Go HTTP API around a single domain: *ads* (classified ads).

The API needs an up-and-running postgres database, which can be launched via the provided Docker Compose file.

## Requirements

- Go 1.26 or later
- Docker with the Compose plugin

## Launching the stack

```bash
docker compose up -d
```

This starts PostgreSQL with the schema and seed data already applied, as well as the `ads` and `users` APIs.

## Model

There are 2 entities in this sample:
- ad (title, price, etc...)
- user (id and nickname only)

## API

| Method | Path          | Auth | Description                                                                       |
|--------|---------------|------|-----------------------------------------------------------------------------------|
| `POST` | `/ads`        | yes | Create an ad                                                                      |
| `GET` | `/ads/{id}`   | no | Get a single ad                                                                   |
| `GET` | `/ads`        | no | List ads (filterable by `title`, `user_id`, `min_price`, `max_price`)             |
| `DELETE` | `/ads/{id}` | yes | Delete an ad (owner only)                                                         |
| `POST` | `/ads/import` | yes | Bulk ad import                                                                    |

```bash
# Health check
curl -s -v http://localhost:8080/health

# List ads (with optional filters)
curl -s 'http://localhost:8080/ads?title=bike&min_price=10'

# Get a single ad
curl -s http://localhost:8080/ads/1

# Create an ad (requires Authorization header)
curl -s -X POST http://localhost:8080/ads \
  -H 'Authorization: 00000000-0000-0000-0000-000000000001' \
  -H 'Content-Type: application/json' \
  -d '{"title":"Mountain bike","price":120.00,"photo_url":"https://example.com/photos/bike.jpg"}'

# Delete an ad (only its owner can)
curl -s -X DELETE http://localhost:8080/ads/1 \
  -H 'Authorization: 00000000-0000-0000-0000-000000000002'
```

## Listing ads

`GET /ads` returns the newest ads first, **at most 100 per response** (`limit` lowers it). When there are more, the response contains `next_cursor`: send it back as `cursor`, with the same filters, to get the next page.

```bash
curl -s 'http://localhost:8080/ads?title=bike&limit=20&cursor=<next_cursor>'
```

Clients that relied on getting every ad in a single response must follow `next_cursor`.

## Errors

Errors have a JSON body: `{"error": "invalid ad: title is required"}`. The cause of a `500` is only written to the logs.

## Publication quota

A user can create at most 5 ads per rolling 24 hours through `POST /ads`. Beyond that, the API answers `429` with a `Retry-After` header, in seconds.

- Deleting an ad does not give its slot back.
- The bulk import neither uses the quota nor is limited by it.

## Bulk import

`POST /ads/import` creates up to 1000 ads in a single transaction: either all of them are created, or none.

Send an `Idempotency-Key` header, unique per import, to retry safely when the response was lost: the same key with the same ads returns the ads already created instead of creating them again.

```bash
curl -s -X POST http://localhost:8080/ads/import \
  -H 'Authorization: 00000000-0000-0000-0000-000000000001' \
  -H 'Idempotency-Key: 5f0c7a52-3a57-4c39-9d0e-0f0f4a1f3b1e' \
  -H 'Content-Type: application/json' \
  -d '{"ads":[{"title":"Desk","price":80,"photo_url":"https://example.com/photos/desk.jpg"}]}'
```

## Prices

`price` is a decimal number of euros, with at most 2 decimals. Prices are stored and processed as integer cents.

`price_cents` (and the `min_price_cents` / `max_price_cents` filters) is **deprecated** but still supported, since renaming it at once would break the mobile apps already installed:

- responses contain both `price` and `price_cents`;
- requests accept either one, but not both.

It can be removed once the web app and every supported mobile version use `price`.

## Authentication

To pass authentication information to a call, simply add the `Authorization` header with the user ID (a UUID) in plain text.

It will be extracted by the service.

```
Authorization: 00000000-0000-0000-0000-000000000001
```

## Tests

To launch all the tests:

```shell
go test ./...
```

The integration tests are skipped unless `TEST_DATABASE_URL` points to a migrated database, for example the one of the Compose file:

```shell
TEST_DATABASE_URL='postgres://ads:ads@localhost:5432/ads?sslmode=disable' go test ./...
```

The SQL files in `migrations` are only applied when the database is created. After adding one, recreate it with `docker compose down -v`.
