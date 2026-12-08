# HTTP API

All responses are JSON. The service keeps state in memory, so restarting it clears accounts, sessions, rooms, and messages.

| Method | Path | Authentication | Purpose |
| --- | --- | --- | --- |
| GET | `/healthz` | No | Readiness check |
| POST | `/api/auth/signup` | No | Create an account |
| POST | `/api/auth/signin` | No | Create a bearer session |
| GET | `/api/me` | Bearer | Read the current account |
| GET | `/api/rooms` | No | List rooms |
| POST | `/api/rooms` | Bearer | Create a room with `title` |
| GET | `/api/rooms/{id}` | No | Read a room |
| GET | `/api/rooms/{id}/messages` | No | Read room messages |
| POST | `/api/rooms/{id}/messages` | Bearer | Add a message with `text` |

The service accepts `OPTIONS` requests and exposes permissive CORS headers for local demos. Production deployments should put an authenticated gateway and a persistent store in front of the example implementation.

