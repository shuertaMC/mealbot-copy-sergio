# Intro (for people new to Go)
- Check out [A Tour of Go](https://go.dev/tour/welcome/1) to learn Go syntax
- Download Go from [go.dev/dl](https://go.dev/dl/)
- Walk through [How to Write Go Code](https://go.dev/doc/code) to learn how to fetch, build, and install Go code on your local machine

# Get Started
## Prerequisites
- Go 1.23.x (the version declared in `go.mod`). Check your toolchain with `go version`
- PostgreSQL (the database that Mealbot uses)
- A C compiler (e.g. gcc) is only needed if you want to run tests with the race detector (`-race` requires cgo)

## Database
- Download Postgres [here](https://www.postgresql.org/download/). See link for specific instructions for your OS.
- Create a Postgres database named `mealbot`, and set the username and database name you chose in `db.go` (`LocalDBConnection`)
- Set up the database schema by executing `schema.sql`, e.g. `psql -d mealbot -f schema.sql`
  - NOTE: `schema.sql` begins with `DROP TABLE` statements for each table. On a brand new database these will report "does not exist" errors; they are harmless, and the `CREATE TABLE` statements that follow still run. On an existing database they delete all existing data
- NOTE: If the steps above for the database aren't super clear, please check out official Postgres documentation. For help on SQL syntax, check out [PostgreSQL Tutorial](http://www.postgresqltutorial.com/)

## Go
Mealbot is a single Go module (`github.com/johnamadeo/mealbot`) built in module mode. Dependencies are fetched from the module proxy and pinned by `go.mod` / `go.sum`; there is no `vendor/` or `Godeps/` directory and no `GOPATH` setup is needed. You can clone the repo anywhere.

- Download dependencies: `go mod download`
- Build the project: `go build ./...` (to produce the `mealbot` executable in the repo root, use `go build -o mealbot .`)
- Run the HTTP server: `./mealbot`
  - Listens on the port given by the `PORT` environment variable, defaulting to `8080` (e.g. `PORT=3000 ./mealbot`)
  - Serves the static frontend from `./static` at `/`, so run it from the repo root
  - API routes (`/members`, `/orgs`, `/org`, `/crossmatchtrait`, `/rounds`, `/round`, `/pairs`) are wrapped in JWT auth and CORS middleware
- Run pairing: `./mealbot pair` runs the pairing scheduler. `./mealbot migrate` runs the data migration in `migration.go`. Any other argument is rejected

## Authentication
API requests must carry a valid Auth0-issued JWT (RS256). The settings live as constants in `auth.go` (`Issuer`, `Audience`, `JSONWebKeySet`) and are not read from environment variables. Tokens are validated with [golang-jwt v5](https://github.com/golang-jwt/jwt): the issuer, audience, RS256 signing method and an expiration claim are all required, and the signing key is looked up in the JWKS by the token's `kid`. To point Mealbot at your own Auth0 tenant, edit those constants.

## Test
- Vet: `go vet ./...`
- Unit tests: `go test ./...`
- With the race detector (requires a C compiler): `go test -race ./...`

## Deploy
The `Procfile` declares the Heroku web process as `web: mealbot`, i.e. the binary produced by building the module, started without arguments (Heroku provides `PORT`).

# Miscellanea
- Requires Go 1.23+. Package management is handled w/ Go Modules; `vendor/` is not checked in
- Do not use `go mod tidy` blindly: `go.mod` pins some indirect dependencies (e.g. `github.com/pkg/errors`, `github.com/gobuffalo/envy`) that the mailgun-go v2 dependency needs but does not declare
- Internalized helpers live in `internal/server` and `internal/jwtmiddleware` (see NOTICE)
