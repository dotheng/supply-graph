# Dataset format

Each dataset directory contains `nodes.json`, `edges.json`, and a `scenarios/` directory.

## nodes.json

```json
[
  {
    "id": "lithium-brine-cl",
    "name": "Lithium brine extraction",
    "kind": "origin",
    "region": "CL",
    "buffer_days": 12
  }
]
```

`kind` is descriptive (for example `origin`, `refinery`, `port`, `factory`, or `market`). `buffer_days` is inventory coverage in days.

## edges.json

```json
[
  {
    "from": "lithium-brine-cl",
    "to": "chemical-refinery-cn",
    "share": 0.6,
    "lead_time_days": 28,
    "mode": "sea"
  }
]
```

Outgoing shares from one source node must sum to no more than 1. Shares are model assumptions, not automatically inferred market shares.

## Scenario

```json
{
  "name": "example-shock",
  "horizon_days": 90,
  "shocks": [
    {
      "target_node": "chemical-refinery-cn",
      "severity": 0.8,
      "start_day": 3,
      "duration_days": 10
    }
  ]
}
```

Severity is a fraction from 0 to 1. A shock is active from `start_day` through `start_day + duration_days - 1`.
