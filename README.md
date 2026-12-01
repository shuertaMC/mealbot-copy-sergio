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
- Build the project ('go build ./')
- Run the executable ('./mealbot' or './mealbot pair')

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

# Miscellanea
- Package management is handled w/ Go Modules (https://blog.golang.org/using-go-modules)

