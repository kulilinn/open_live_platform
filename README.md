# Open Live Platform

Open Live Platform is a small, dependency-free Go reference service for live rooms, chat, and account sessions. It is designed as a clean starting point for experiments, demos, and contributions.

The public edition intentionally keeps its scope to a few understandable building blocks.

- Account sign-up and bearer-token sessions
- Live-room creation and discovery
- Room messages with an in-memory store
- JSON HTTP endpoints and a health check

Organization-specific integrations, operational workflows, historical imports, and third-party credentials are outside this repository. The example service stores data in memory and is suitable for local development only.

## Quick start

The project requires Go 1.24 or newer.

```sh
go run ./cmd/platform
```

The server listens on `127.0.0.1:8080` by default. Set `HOST` and `PORT` to change the address. A ready-to-copy environment file is available at [.env.example](.env.example).

Check the service:

```sh
curl http://127.0.0.1:8080/healthz
```

Create an account, sign in, create a room, and post a message:

```sh
curl -X POST http://127.0.0.1:8080/api/auth/signup \
  -H 'content-type: application/json' \
  -d '{"email":"demo@example.test","password":"correct-horse","display_name":"Demo"}'

curl -X POST http://127.0.0.1:8080/api/auth/signin \
  -H 'content-type: application/json' \
  -d '{"email":"demo@example.test","password":"correct-horse"}'
```

The sign-in response contains a bearer token. Use it with `Authorization: Bearer <token>` for room creation and messages. The complete route list is kept in [docs/API.md](docs/API.md).

## Development

Run formatting and tests before opening a change.

```sh
gofmt -w cmd internal
go test ./...
```

Please read [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md) before publishing a change.

## Public-release boundary

This repository is deliberately self-contained. Do not add production credentials, customer data, internal hostnames, private API contracts, or exports from another system. Keep examples synthetic and use `.example`, `.test`, or `.invalid` domains.

