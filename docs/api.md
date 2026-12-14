# HTTP API

Run `go run ./cmd/supply-graph serve --addr :8080`.

## `GET /health`

Returns:

```json
{"status":"ok"}
```

## `POST /v1/simulate`

Accepts a JSON object with three fields: `nodes`, `edges`, and `scenario`. Their structures match the dataset and scenario formats documented in `data-format.md`.

Example:

```json
{
  "nodes": [{"id":"source","name":"Source","kind":"origin","region":"XX","buffer_days":2}],
  "edges": [],
  "scenario": {
    "name":"demo",
    "horizon_days":5,
    "shocks":[{"target_node":"source","severity":1,"start_day":1,"duration_days":2}]
  }
}
```

Returns a JSON simulation result. Invalid graphs or scenarios return HTTP 400.
