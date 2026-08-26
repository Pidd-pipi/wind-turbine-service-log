# Wind Turbine Service Log

风机现场服务记录和跟进状态服务，默认监听 `8080`，可由 `PORT` 环境变量调整。

## Layout

```text
.
├── backend/                 # Go module, application, tests, static assets, Dockerfile
├── database/                # persistence extension point
├── output/                  # verification record
├── runtime_smoke.json       # startup contract
└── .env.example
```

## API and Health

- `GET /healthz` - health check
- `GET /api/logs` - list service logs
- `POST /api/logs/{id}/status` - update a service log status
- `GET /api/ops/records` - list/search service work orders
- `POST /api/ops/records` - create a service work order
- `GET /api/ops/records/{id}` - fetch one work order
- `POST /api/ops/records/{id}/transition` - change work order status
- `GET /api/ops/records/{id}/audit` - audit trail of a work order
- `GET /api/ops/snapshot` - aggregated summary
- `GET /api/ops/rules` - compliance rule list
- `GET /` - static operator page

The status request body is `{"status":"reported|assigned|completed"}` for logs;
work order transitions use `{"to":"queued|active|paused|closed","expected":<revision>,"actor":"<name>"}`.

## Run

```bash
cd backend
go test ./...
go build ./...
go run .
```
