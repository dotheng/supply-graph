package dataset

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func Load(dir, scenarioPath string) (Input, error) {
	var in Input
	nodes, err := os.ReadFile(filepath.Join(dir, "nodes.json"))
	if err != nil {
		return in, fmt.Errorf("read nodes: %w", err)
	}
	edges, err := os.ReadFile(filepath.Join(dir, "edges.json"))
	if err != nil {
		return in, fmt.Errorf("read edges: %w", err)
	}
	scenario, err := os.ReadFile(scenarioPath)
	if err != nil {
		return in, fmt.Errorf("read scenario: %w", err)
	}

	if err := json.Unmarshal(nodes, &in.Nodes); err != nil {
		return in, fmt.Errorf("decode nodes: %w", err)
	}
	if err := json.Unmarshal(edges, &in.Edges); err != nil {
		return in, fmt.Errorf("decode edges: %w", err)
	}
	if err := json.Unmarshal(scenario, &in.Scenario); err != nil {
		return in, fmt.Errorf("decode scenario: %w", err)
	}
	return in, nil
}
