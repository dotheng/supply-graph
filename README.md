# Supply Graph

A data-driven supply-chain resilience analyzer. Supply Graph validates directed supply networks, simulates operational shocks with lead times and inventory buffers, and exposes the same engine through a CLI and HTTP API.

The repository deliberately separates **network data**, **scenario data**, and **simulation code** so contributors can add industries and risk scenarios without changing the engine.

## What it does

- Validates node and edge references, edge shares, duplicate IDs, and directed cycles.
- Detects nodes that are disconnected from every source.
- Simulates daily disruption propagation through weighted, delayed dependencies.
- Models inventory buffers as disruption coverage measured in days.
- Reports peak loss, first impact day, cumulative lost-output days, and final inventory.
- Provides `validate`, `simulate`, and `serve` commands.
- Runs tests and dataset validation in GitHub Actions.

## Requirements

- Go 1.23 or newer
- No third-party Go dependencies

## Quick start

```bash
go test ./...
go run ./cmd/supply-graph validate --dataset datasets/lithium-battery --scenario datasets/lithium-battery/scenarios/chile-port-closure.json
go run ./cmd/supply-graph simulate \
  --dataset datasets/lithium-battery \
  --scenario datasets/lithium-battery/scenarios/chile-port-closure.json
```

Build a binary:

```bash
go build -o bin/supply-graph ./cmd/supply-graph
```

## HTTP API

Start the local API:

```bash
go run ./cmd/supply-graph serve --addr :8080
```

Health check:

```bash
curl http://localhost:8080/health
```

Run a simulation using JSON embedded in the request:

```bash
curl -X POST http://localhost:8080/v1/simulate \
  -H "Content-Type: application/json" \
  --data-binary @examples/api-request.json
```

The request contains `nodes`, `edges`, and `scenario`; see `docs/api.md`.

## Repository layout

```text
.
├── cmd/supply-graph/       # CLI entry point
├── datasets/               # Version-controlled industry networks
├── docs/                   # Model, data format, and API documentation
├── examples/               # Ready-to-run API request
├── internal/
│   ├── api/                 # HTTP handlers
│   ├── dataset/             # Loading and validation
│   └── simulation/          # Discrete-time engine
└── .github/workflows/       # Continuous integration
```

## Model in one paragraph

An edge `A -> B` means that disruption at A can reduce the input available to B. `share` is the fraction of B's modeled supply exposure attributed to A, and `lead_time_days` delays that exposure. Each node starts with `buffer_days` of inventory coverage. A daily shortage first consumes available inventory; only shortage that cannot be covered becomes node output loss. When supply is restored, inventory replenishes gradually up to its initial buffer level. This is a transparent scenario model, not a calibrated forecast.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [docs/data-format.md](docs/data-format.md). New datasets should include a short source note and at least one scenario. Keep assumptions explicit; do not present illustrative values as measured facts.

## License

MIT. See [LICENSE](LICENSE).
