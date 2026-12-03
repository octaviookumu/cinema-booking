# Cinema Seat Booking: Backend

A Go HTTP API for holding, confirming and releasing cinema seats. Seat state lives in Redis, which gives atomic "first caller wins" holds and automatic expiry.

## Requirements

- Go 1.26+ (see `go.mod`)
- Docker (for Redis), or any Redis 7 instance on `localhost:6379`

## Run it

```bash
docker compose up -d     # Redis on :6379, Redis Commander UI on http://localhost:8081
go run ./cmd             # API on http://localhost:8080
```

The app exits at startup if it can't ping Redis.

Run the tests:

```bash
go test ./...
```

## Project layout

```
cmd/main.go                          entry point, routes, wiring
internal/booking/
  domain.go                          Booking type, BookingStore interface, request/response types, errors
  handler.go                         HTTP handlers
  service.go                         thin service layer over the store
  redis_store.go                     Redis implementation (used by main)
  concurrent_store.go                in-memory implementation (mutex-based) of the same interface
  service_test.go                    tests
internal/movie/movie.go              hardcoded movie list + GET /movies
internal/utils/utils.go              WriteJSON / Error helpers
internal/adapters/redis/redis.go     Redis client constructor
static/                              legacy vanilla-JS frontend (served at GET /)
docker-compose.yaml                  Redis + Redis Commander
```

## API

JSON in and out. IDs are strings.

| Method | Path                                    | Body                 | Success                                                                                |
| ------ | --------------------------------------- | -------------------- | -------------------------------------------------------------------------------------- |
| GET    | `/movies`                               | none                 | `200` `[{id, title, rows, seats_per_row}]`                                             |
| GET    | `/movies/{movieID}/seats`               | none                 | `200` `[{seat_id, user_id, booked, confirmed}]`, only seats that are held or confirmed |
| POST   | `/movies/{movieID}/seats/{seatID}/hold` | `{"user_id": "..."}` | `201` `{session_id, movie_id, seat_id, expires_at}`                                    |
| PUT    | `/sessions/{sessionID}/confirm`         | `{"user_id": "..."}` | `200` `{session_id, movie_id, seat_id, user_id, status}`                               |
| DELETE | `/sessions/{sessionID}`                 | `{"user_id": "..."}` | `204`                                                                                  |

Seat IDs are a row letter plus a number, e.g. `A1`, `C7`. Movies are defined in `internal/movie/movie.go` (`odyssey`, `dune`).

Example:

```bash
curl -X POST localhost:8080/movies/odyssey/seats/A1/hold -d '{"user_id":"alice"}'
curl localhost:8080/movies/odyssey/seats
```

## How booking works

Redis keys:

```
seat:{movieID}:{seatID}  → booking JSON   (TTL 2 min = held, no TTL = confirmed)
session:{sessionID}      → seat key       (reverse lookup, same TTL)
```

- **Hold**: `SET seat:... NX EX 120`. If the key already exists the hold fails with `ErrSeatAlreadyBooked`, so two simultaneous requests can't both win.
- **Confirm**: removes the TTL (`PERSIST`) and rewrites the booking with status `confirmed`.
- **Release**: deletes both keys.
- **Expiry**: an unconfirmed hold disappears when its TTL runs out (`defaultHoldTTL` in `redis_store.go`).

## Configuration

Currently hardcoded in `cmd/main.go`: Redis at `localhost:6379`, API on `:8080`. See the deployment issue for the plan to make these environment variables.

## Known issues / to do

- `HoldSeat`, `ConfirmSession` and `ReleaseSession` log errors and return an empty `200` instead of an HTTP error (a taken seat should be `409`, an expired session `404`).
- `getSession` accepts `userID` but never checks it, so any caller with a session ID can confirm or release someone else's hold.
- No CORS, so a frontend on another origin can't call the API yet.
- Releasing a confirmed booking is allowed.

All of these are tracked in the deployment issue (`github-issue-deploy.md`).
