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

This starts PostgreSQL with the schema and seed data already applied, as well as the `ads` and `users` apis.

The migrations only run on an empty database. If you started the stack before migrations `003` to `006` were added, recreate it with `docker compose down -v` first.

## Model

There are 2 entities in this sample:
- ad (title, price, etc...)
- user (id and nickname only)

## API

| Method | Path          | Auth | Description                                                                       |
|--------|---------------|------|-----------------------------------------------------------------------------------|
| `POST` | `/ads`        | yes | Create an ad (at most 5 per user per rolling 24 hours)                            |
| `GET` | `/ads/{id}`   | no | Get a single ad, with the username of its owner                                   |
| `DELETE` | `/ads/{id}` | yes | Delete an ad (owner only)                                                      |
| `GET` | `/ads`        | no | List ads, newest first (paged with `limit` and `cursor`, filterable by `title`, `user_id`, `min_price`, `max_price`) |
| `POST` | `/ads/import` | yes | Bulk ad import, all or nothing (optional `Idempotency-Key` header)               |

The full contract is in the [OpenAPI specification](ads/internal/cmd/ads-api/specs/openapi.yaml).

```bash
# Health checks: is the process alive, and can it serve requests (database reachable)
curl -s -v http://localhost:8080/health
curl -s -v http://localhost:8080/health/ready

# List ads (with optional filters)
curl -s 'http://localhost:8080/ads?title=bike&min_price=10'

# First page of 20 ads. Send the next_cursor of the answer as cursor to get the next page
curl -s 'http://localhost:8080/ads?limit=20'

# Get a single ad
curl -s http://localhost:8080/ads/1

# Create an ad (requires Authorization header)
curl -s -X POST http://localhost:8080/ads \
  -H 'Authorization: 00000000-0000-0000-0000-000000000001' \
  -H 'Content-Type: application/json' \
  -d '{"title":"Mountain bike","price":120,"photo_url":"https://example.com/photos/bike.jpg"}'

# Delete an ad (only its owner can: ad 3 belongs to this user in the seed data)
curl -s -i -X DELETE http://localhost:8080/ads/3 \
  -H 'Authorization: 00000000-0000-0000-0000-000000000001'

# Import ads in bulk. Run it twice: the same Idempotency-Key returns the same ids, without creating the ads again
curl -s -X POST http://localhost:8080/ads/import \
  -H 'Authorization: 00000000-0000-0000-0000-000000000001' \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: my-first-import' \
  -d '{"ads":[{"title":"Desk","price":80,"photo_url":"https://example.com/photos/desk.jpg"},{"title":"Lamp","price":19.99,"photo_url":"https://example.com/photos/lamp.jpg"}]}'
```

## Authentication

To pass authentication information to a call, simply add the `Authorization` header with the user ID in plain text.

It will be extracted by the service.

```
Authorization: 00000000-0000-0000-0000-000000000001
```

## Tests

To launch all the tests:

```shell
go test ./...
```

The integration tests, which check the quota, the import and the paging on real data, are skipped unless they are given a database:

```shell
docker compose up -d ads-database
TEST_DATABASE_URL='postgres://ads:ads@localhost:5432/ads?sslmode=disable' go test ./...
```

They work in their own schema and leave the ads untouched.

On every push and pull request to `main`, the [CI](.github/workflows/ci.yml) checks the formatting, runs `go vet`, a vulnerability scan and every test, including the integration ones, builds the Docker images and scans the one of the `ads` api.

# What I did and why

1. **`GetAdByID`**: it always looked up ad `0`. The tests accepted any identifier, so they now expect the exact one.
2. **Delete**: only the owner can delete an ad. Anyone else gets a 403 rather than a 404, because ads are public and there is nothing to hide.
3. **Username**: ads are read a lot, so the users service must not slow them down or take them down. Calls time out after 500 ms, answers are kept in memory for 5 minutes, and the ad is returned without `username` when the service fails.
4. **`price_cents` to `price`**: I did not rename it. That would break every web and mobile app in use, including versions nobody can force to update. `price` is served and accepted next to `price_cents`, which is deprecated. Once the apps have moved and its usage has dropped, it can be removed. The database keeps whole cents, because floats cannot represent every amount exactly.
5. **Bulk import**: there were two ways to get duplicates.
   - An import failing halfway kept its first ads. It is now a single transaction: all or nothing.
   - The import succeeds, but its answer is lost and the client retries. With an `Idempotency-Key` header, the retry gets the first answer. The header is optional so existing clients keep working, but only those sending it are protected in this case.
6. **Quota**: publications are recorded in their own table. Deleting an ad therefore does not free a slot, and imported ads do not count. A lock per user makes simultaneous requests check the quota one after the other, even with several instances of the API. The answer is a 429 with `Retry-After`.

I also paged `GET /ads`, since reads are under heavy load. It returned every ad in no fixed order; it now sorts them from newest to oldest, and takes an optional `limit` and `cursor`. A cursor rather than a page number, so that ads published or deleted between two pages cause neither duplicates nor gaps. With 500,000 ads, a page takes about 3 ms, against 120 ms without the two indexes I added. Without `limit`, the full list is still returned, so that no app loses ads.

Finally, to be comfortable shipping it:

- **Input and errors**: the input is validated, and errors are answered as JSON.
- **Logs**: each request is logged as JSON with an identifier, also returned in `X-Request-Id`, so that a user's problem can be found in the logs.
- **Timeouts**: slow clients, slow queries and forgotten transactions cannot hold resources forever.
- **Health**: `/health/ready` fails when the database is unreachable, while `/health` only tells that the process is alive.
- **Docker**: the image only contains the binary and does not run as root.
- **Vulnerabilities**: the CI looks for known ones, in the code with `govulncheck` and in the Docker image with Trivy. It led me to require Go 1.26.12, which `go` downloads by itself if needed.
- **Tests**: a test of the DAO mock was failing from the start.

**To know before deploying:** ads published before the quota ships do not count, since nothing tells them from imported ones.

## Next steps

- Agree with the web and mobile developers on a default `limit` for `GET /ads`: without one, it still returns every matching ad.
- Add a text index (`pg_trgm`) for the search by title. Rare words still take about 200 ms with 500,000 ads.
- On a live database, create the indexes with `CREATE INDEX CONCURRENTLY`, so that nobody is blocked from publishing meanwhile.
- Delete old rows of `ad_publications` (after 24 hours) and `ad_imports` (after a few days).
- Use a migration tool, since the current migrations only run on an empty database.
- Add metrics and alerts: request times, error rate, and failures of the users service.

## Time spent

About 1 hour, working with an AI coding assistant. I set the direction, and reviewed and tested the result.
