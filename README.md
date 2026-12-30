# CMS API

A REST API for managing pages, blog posts, and shared media. Gin handles HTTP requests, GORM maps Go models to PostgreSQL, and a `post_media` table links posts to existing media records.

## Run locally

Install Go (the module declares Go 1.20), PostgreSQL, and the PostgreSQL command-line tools. Start PostgreSQL and run these commands from the repository root. Skip database creation for databases you already have.

```sh
go mod download
createdb -h localhost -U postgres cms
createdb -h localhost -U postgres cms_test
cp -n .env.example .env
cp -n .env.example .env.test
```

Set `DB_PASSWORD` in `.env` and `TEST_DB_PASSWORD` in `.env.test` to your local credentials. Adjust the host, port, and user if needed. Keep both files out of Git. The tests read `.env.test` separately and give exported environment variables priority.

```sh
go run .
```

With `ENV=development`, startup creates missing tables using GORM. In a second terminal, check the API and inspect the tables.

```sh
curl -i http://localhost:8080/api/v1/pages
psql -h localhost -U postgres -d cms -c '\dt'
```

An empty database returns `200 OK` and `[]`. The tables are `pages`, `posts`, `media`, and `post_media`. Set `PORT` to change the HTTP port.

## API reference

All paths use the prefix `/api/v1`. Send JSON with `Content-Type: application/json`. IDs are positive integers.

| Resource | Collection | Single record | Create fields |
| --- | --- | --- | --- |
| Pages | GET, POST `/pages` | GET, PUT, DELETE `/pages/:id` | `title`, `content` |
| Posts | GET, POST `/posts` | GET, PUT, DELETE `/posts/:id` | `title`, `content`, optional `author` and `media_ids` |
| Media | GET, POST `/media` | GET, DELETE `/media/:id` | `url`, `type` |

Titles and media URLs accept up to 255 characters. Authors accept 100 and media types accept 50. Media records reference a URL or file path. The API does not upload or delete files.

Creation returns `201`. Reads, updates, and deletes return `200`. Errors contain `code` and `message`. Expect `400` for invalid input, `404` for a missing record, and `500` for a database failure.

### Create a post with media

```sh
api=http://localhost:8080/api/v1
curl -i "$api/media" -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com/cover.jpg","type":"image"}'
```

Replace `1` in `media_ids` with the returned media ID. The response includes the linked media objects.

```sh
curl -i "$api/posts" -H 'Content-Type: application/json' \
  -d '{"title":"Learning Go","content":"First post","author":"Ada","media_ids":[1]}'
curl -i -G "$api/posts" --data-urlencode 'title=go' --data-urlencode 'author=Ada'
```

Title filtering uses a case-insensitive substring match. Author filtering uses an exact match. Supplying both requires both to match.

### Update a post

Use the returned **post ID** in the URL. PUT preserves omitted fields. Supplying `media_ids` replaces the links, and an empty array removes them all.

```sh
curl -i -X PUT "$api/posts/1" -H 'Content-Type: application/json' \
  -d '{"title":"Learning Gin","media_ids":[]}'
```

Deleting a post removes its links while keeping the media records available to other posts.

## Tests

```sh
go test ./controllers -cover
go test -count=1 ./tests/integrations/...
make test
```

The first command runs unit tests with mocked SQL. The second runs the API and migration tests against PostgreSQL. `make test` runs both suites. Use `go test -short ./...` to skip database tests.

The test database name must end in `_test`. The role needs permission to create schemas. Each test creates a schema within a transaction and rolls it back on completion. The migration test applies the SQL files in order, verifies cascading deletes, then reverses the migrations.

## SQL migrations and production mode

Choose one schema setup method per database. Development uses GORM. For a fresh database managed through SQL, install the `golang-migrate` CLI with PostgreSQL support and set `MIGRATION_URL` to its PostgreSQL connection URL. Set the application's `DB_*` variables to the same database.

```sh
migrate -path ./migrations -database "$MIGRATION_URL" up
ENV=production go run .
```

### Database startup settings

`utils.ConnectDB()` reads `ENV` and `DB_SSLMODE`. Leave `DB_SSLMODE` unset to use the environment default.

| ENV | Default SSL mode | Schema updates |
| --- | --- | --- |
| `development` (default) | `disable` | GORM runs AutoMigrate for Page, Post, and Media. A migration failure stops startup. |
| `production` | `require` | Startup skips AutoMigrate. Apply the SQL migrations before starting the API. |

Production requires a TLS-capable PostgreSQL server. Set `DB_SSLMODE=verify-full` with a trusted CA and a matching database hostname to verify server identity. Production accepts only `require`, `verify-ca`, or `verify-full`. An unsupported `ENV` stops startup. The migration CLI uses its own connection URL, so set its SSL mode separately.

Production mode enables Gin release mode. The API has no built-in authentication. Configure access control before exposing it publicly.
