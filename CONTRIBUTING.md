# Contributing

Thanks for helping improve Supply Graph.

## Adding a dataset

1. Create a directory under `datasets/` using a short kebab-case industry name.
2. Add `nodes.json`, `edges.json`, and at least one scenario under `scenarios/`.
3. Add `SOURCES.md` describing where the network assumptions came from. Mark estimates and illustrative values clearly.
4. Run:

   ```bash
   go test ./...
   go run ./cmd/supply-graph validate --dataset datasets/YOUR-DATASET
   go run ./cmd/supply-graph simulate --dataset datasets/YOUR-DATASET --scenario datasets/YOUR-DATASET/scenarios/YOUR-SCENARIO.json
   ```

5. Open a Pull Request explaining the scope, assumptions, and limitations.

## Data principles

- Use stable, human-readable IDs.
- Shares must be between 0 and 1. Outgoing shares from a node may not exceed 1.
- Lead times and inventory buffers cannot be negative.
- Do not include credentials, personal data, or confidential commercial information.
- Cite public sources where possible and distinguish facts from assumptions.

## Code changes

Add tests for new behavior. Keep the core engine deterministic and dependency-light.
