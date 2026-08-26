# Backend

This directory is the Go module `wind-turbine-service-log`.
The application entry point is `main.go`; runtime web assets are under `web/`.

```bash
go test ./...
go build ./...
go run .
```

The service listens on port `8080` by default and supports `PORT`.

The module contains two API surfaces:

1. Service log tracking (`store.go`, `http.go`, `validation.go`, `domain.go`):
   `GET /api/logs`, `POST /api/logs/{id}/status`.
2. Service work order operations (`ops_*` files plus `ops_api.go`):
   `GET/POST /api/ops/records`, transitions, audit trail, snapshot, rules,
   plus batch workflows, exports/imports, notifications and background
   maintenance used by the operations layer.
