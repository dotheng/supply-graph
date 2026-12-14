# Simulation model

## Network

The network is a directed graph. An edge `u -> v` represents an upstream dependency that can transmit an input shortage from `u` to `v`.

- `share`: modeled fraction of downstream exposure attributed to the upstream node.
- `lead_time_days`: number of daily steps before a disruption at the source can affect the destination.
- `buffer_days`: initial inventory coverage held by a node.

The engine uses a topological ordering. Cyclic networks are rejected because this version models one-way propagation within a daily step and does not solve simultaneous circular dependencies.

## Daily simulation

For each day and node:

1. Read active direct shocks affecting that node.
2. Sum delayed upstream losses multiplied by edge shares.
3. Clamp combined upstream exposure to `[0, 1]`.
4. Use the larger of direct shock severity and upstream exposure as the day's supply shortage.
5. Consume inventory coverage by the shortage amount. If inventory is exhausted, uncovered shortage becomes output loss.
6. When there is no shortage, replenish inventory at 0.25 coverage-days per day, up to the initial buffer.

This is a deliberately interpretable abstraction. It does not model prices, substitution, nonlinear production recipes, multi-echelon optimization, or endogenous rerouting.

## Metrics

- `peak_loss`: maximum daily output loss fraction.
- `first_impact_day`: first day with non-zero output loss; zero means no impact.
- `cumulative_loss_days`: sum of daily output-loss fractions across the horizon.
- `ending_inventory_days`: remaining inventory coverage at the end of the horizon.
