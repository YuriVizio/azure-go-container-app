
# Go (plain container) — Three endpoints in one app

This is a Go HTTP server (containerized) exposing:
- `GET /api/f1` → `Hello from f1`
- `GET /api/f2` → `Hello from f2`
- `GET /api/f3` → `Hello from f3`

**Port** configurable via `APP_PORT` (default `8444`). Dev profile includes **Azurite** and **Cosmos DB Emulator**.

## Run (Dev — default)
```bash
docker compose up --build -d
curl http://localhost:8444/api/f1
curl http://localhost:8444/api/f2
curl http://localhost:8444/api/f3
```

## Run (Stage — app only)
```bash
COMPOSE_PROFILES=stage docker compose up --build -d
curl http://localhost:8444/api/f1
```

## Unit tests (Go)
```bash
go test ./src/app/tests/unit -v
```

## Integration tests (Go)
Make sure the dev stack is running (or stage):
```bash
# dev stack
cd env && docker compose up -d && cd -
# run tests
APP_PORT=8444 go test ./src/app/tests/integration -v
```

## CI (GitHub Actions)
The workflow at `.github/workflows/ci.yml` executes:
1. **Unit tests**
2. `docker compose up` (dev profile) to start the app + emulators
3. **Integration tests** hitting `http://localhost:${APP_PORT}`
4. Teardown

## Notes
- Azurite and Cosmos emulator are included for dev but the app doesn’t use them yet.
- For Apple Silicon, you may need `--platform linux/amd64` for containers.
- When deploying to **Azure Container Apps**, use this same image and set ingress to `APP_PORT`.
