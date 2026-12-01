# Intro (for people new to Go)
- Check out [A Tour of Go](https://tour.golang.org/welcome/1) to learn Go syntax
- Download Go [Downloads](https://golang.org/dl/)
- Walk through [How to Write Go Code](https://golang.org/doc/code.html) to learn how to fetch, build, and install Go code on your local machine

# Get Started
## Database
- Download Postgres (i.e the database that Mealbot uses) [here](https://www.postgresql.org/download/). See link for specific instructions for your OS.
- Create a Postgres database, and set `DB_USER` and `DB_NAME` (or `DATABASE_URL`) to match; see Configuration below
- Setup the database schema by executing 'schema.sql'
- NOTE: If the steps above for the database aren't super clear, please check out official Postgres documentation. For help on SQL syntax, check out [PostgreSQL Tutorial](http://www.postgresqltutorial.com/)

## Go 
- Layout: the `main` package lives in `cmd/mealbot/`, shared helpers in `internal/`
- Build the project from the repository root (`go build -o bin/mealbot ./cmd/mealbot`)
- Run the executable from the repository root so `./static` and `./csv` resolve (`bin/mealbot`, `bin/mealbot pair` or `bin/mealbot migrate`); the static directory can be changed with `STATIC_DIR`
- `GET /health` returns `{"status":"ok"}` without authentication or a database connection
- The server shuts down gracefully on SIGINT/SIGTERM
- Run the tests with `go test ./...`
- Postgres integration tests (testcontainers-go, need Docker; they skip when Docker is unavailable or with `-short`): `go test -tags integration ./cmd/mealbot/`
- Provenance: `internal/dbconn`, `internal/jsonb` and `internal/httpx` replace the former `github.com/johnamadeo/server` dependency. They were reimplemented rather than copied from that module; its vendored copy shipped no LICENSE file, so its license is unverified. The JSONB type follows the pattern from a public gorm issue comment that the original module also credited.
- Container image: `docker build -t mealbot .` then `docker run -p 8080:8080 -e DATABASE_URL=... mealbot`

## Configuration
Mealbot is configured through environment variables (see `.env.example`, which the app does not load itself; export the variables or use your process manager). Defaults equal the previously hardcoded values.

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | unset | Full Postgres URL; overrides `DB_USER`/`DB_NAME` |
| `DB_USER` | `johnamadeodaniswara` | Postgres user (local connection) |
| `DB_NAME` | `mealbot` | Postgres database (local connection) |
| `AUTH0_ISSUER` | `https://mealbot.auth0.com/` | Required JWT `iss` |
| `AUTH0_AUDIENCE` | `https://mealbot-2.herokuapp.com/` | Required JWT `aud` |
| `AUTH0_JWKS_URL` | `https://mealbot.auth0.com/.well-known/jwks.json` | JWKS used to verify RS256 signatures |
| `CORS_ALLOWED_ORIGINS` | empty (reflect request `Origin`) | Comma-separated allowed origins |
| `CORS_ALLOWED_HEADERS` | `Authorization, Content-Type, Origin, Accept, token` | `Access-Control-Allow-Headers` |
| `CORS_ALLOWED_METHODS` | `GET, POST, DELETE` | `Access-Control-Allow-Methods` |
| `MAILGUN_SMTP_LOGIN`, `MAILGUN_DOMAIN`, `MAILGUN_API_KEY` | none (required by `mealbot pair`) | Mailgun credentials |
| `PORT` | `8080` | HTTP port |
| `STATIC_DIR` | `./static` | Directory of static files served at `/` |

# Miscellanea
- Package management is handled w/ Go Modules (https://blog.golang.org/using-go-modules)

