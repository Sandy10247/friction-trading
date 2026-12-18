# Friction Trading — project map and agent roles

Personal algo-trading app. Go API on the standard library router (GOEXPERIMENT=jsonv2),
Vite + React frontend, PostgreSQL via sqlc and pgx, Zerodha Kite Connect for login,
instruments, and ticks. There is no agent runtime, agents package, or multi-agent
framework in this repo. The roles below are the working split of the code that exists.

## Directory map

```
friction-trading/
├── cmd/api/main.go                 process entry: load config, start server, graceful shutdown
├── internal/
│   ├── config/
│   │   ├── config.go               LoadConfig from .env + environment (server, database, Kite)
│   │   └── config_test.go          missing-port and load tests
│   ├── database/
│   │   ├── schema.sql              instruments table
│   │   ├── query/instruments.sql   Count, Insert, SearchSymbol, Truncate
│   │   ├── database.go             Connect, DSN, ConduitStore health/close
│   │   ├── db.go                   sqlc Queries
│   │   ├── models.go               sqlc models
│   │   ├── querier.go              sqlc Querier interface
│   │   └── instruments.sql.go      generated query methods (do not edit by hand)
│   ├── server/
│   │   ├── server.go               Server, NewServer, HTTP server wiring
│   │   ├── routes.go               mux, /api auth mount, React SPA fallback
│   │   ├── handlers.go             ping, health, login, Kite callback, check-login
│   │   ├── user.go                 profile
│   │   ├── trade.go                instruments, symbol search, Nifty option watch, Supertrend
│   │   ├── middleware.go           request log, recover, CORS, Kite auth
│   │   ├── utils.go                JSON responses, graceful shutdown
│   │   └── routes_test.go          handler test
│   └── utils/helpers.go            Abs, OpenBrowser
├── frontend/
│   ├── index.html
│   ├── vite.config.ts
│   ├── package.json                Vite, React 19, Redux Toolkit, React Router, axios
│   ├── public/friction_trading_logo.jpg
│   └── src/
│       ├── main.tsx                React entry
│       ├── App.tsx                 shell, ping button
│       ├── constants.ts
│       ├── components/Nav.tsx
│       ├── components/Dashboard.tsx
│       ├── components/SearchBar.tsx
│       ├── routes/routes.ts        / and /profile
│       ├── store/store.ts          Redux store
│       ├── store/userSlice.ts
│       ├── store/types.ts
│       └── utils/api.ts            axios client
├── sqlc.yaml                       PostgreSQL, queries → internal/database
├── Makefile                        build, run, test, docker-run, docker-down, gen, clean
├── Dockerfile
├── docker-compose.yml              app, frontend, psql_bp
├── go.mod                          module friction-trading
├── .env.example
├── currentTradindTickers.txt
└── README.md
```

Generated and vendored trees are not source of truth: `frontend/node_modules`,
`frontend/dist` (SPA the API serves), and `internal/database/instruments.sql.go`
(regenerate with `make gen`).

## HTTP surface

Public:
- GET /ping
- GET /health
- POST /login
- GET /check-login
- GET /api/user/callback/kite/   exact match, outside the auth mount
- GET /                           React SPA from frontend/dist

Behind AuthWithServerCtx:
- GET /api/user/profile
- GET /api/watch-nifty50-option
- GET /api/instruments
- GET /api/symbol_search

Middleware order on the root mux: request logger, recoverer, CORS.

## Data

One table, `instruments`: instrument_token, exchange_token, tradingsymbol, name,
last_price, expiry, strike, tick_size, lot_size, instrument_type, segment, exchange.

Config groups in internal/config: Server (port, env), Database (host, port, name,
user, password, schema, sslmode), Kite (API key, secret, token). Environment wins
over .env.

## Agent roles

Roles follow the packages. A change stays inside one role unless the route, schema,
or config contract forces a handoff.

### Planner
Reads README, Makefile, routes.go, schema.sql, and sqlc.yaml before any edit.
Decides which role owns the change and whether sqlc generate or a frontend build
is required. Does not implement handlers or components.

### Config
Owns internal/config and .env.example. Loads process settings only. Does not open
database connections or call Kite.

### Data
Owns schema.sql, internal/database/query, database.go, and sqlc.yaml.
Edits SQL, then runs `make gen`. Does not hand-edit instruments.sql.go, db.go,
models.go, or querier.go.

### API
Owns cmd/api/main.go, server.go, routes.go, handlers.go, user.go, middleware.go,
and server/utils.go. Wires HTTP, auth, JSON, shutdown, and the SPA file server.
Trading math and SQL stay out of this role.

### Trading
Owns internal/server/trade.go and currentTradindTickers.txt. Kite instrument sync,
symbol search, tick callbacks, and Supertrend / ATR / signal helpers live here.
New market endpoints are registered by API after Trading defines the handler.

### Frontend
Owns frontend/src, Vite config, and package.json scripts. Talks to the API through
src/utils/api.ts. Routes today: / (App) and /profile (Dashboard). State is Redux
(store, userSlice). The API serves the production build from frontend/dist.

### Shared
Owns internal/utils/helpers.go. Small helpers used across packages. No HTTP, SQL,
or Kite calls.

### Tester
Owns *_test.go and `make test` (`GOEXPERIMENT=jsonv2 go test ./...`).
Existing coverage: internal/config/config_test.go, internal/server/routes_test.go.
Makefile `vitest` is a stub and does not run a suite. Frontend lint is `npm run lint`
inside frontend/.

### Operator
Owns Makefile, Dockerfile, and docker-compose.yml. Builds the frontend, compiles
cmd/api into ./main, runs Postgres (psql_bp) plus app and frontend services.
Does not change request or query behavior.

## Handoff

1. Planner names the owning role and the files.
2. Config, Data, API, Trading, Frontend, or Shared makes the change in its tree.
3. Data runs `make gen` when SQL changes. Frontend build runs when the SPA must update.
4. Tester runs `make test` for Go. API route changes update routes_test.go.
5. Operator only when Docker, Make, or the process entry command changes.
