package simulation

import (
	"testing"

	"github.com/dotheng/supply-graph/internal/dataset"
)

func TestInventoryBufferDelaysOutputLoss(t *testing.T) {
	in := dataset.Input{
		Nodes: []dataset.Node{
			{ID: "source", BufferDays: 0},
			{ID: "factory", BufferDays: 2},
		},
		Edges: []dataset.Edge{
			{From: "source", To: "factory", Share: 1, LeadTimeDays: 1},
		},
		Scenario: dataset.Scenario{
			Name: "test", HorizonDays: 8,
			Shocks: []dataset.Shock{{TargetNode: "source", Severity: 1, StartDay: 1, DurationDays: 5}},
		},
	}
	graph, err := dataset.Validate(in)
	if err != nil {
		t.Fatal(err)
	}
	got := Run(graph, in.Scenario)
	if got.Nodes[1].FirstImpactDay == 0 {
		t.Fatal("expected factory to be impacted after buffer is consumed")
	}
	if got.Nodes[1].FirstImpactDay <= 2 {
		t.Fatalf("buffer should delay impact, got day %d", got.Nodes[1].FirstImpactDay)
	}
}

func TestRejectsCycle(t *testing.T) {
	in := dataset.Input{
		Nodes:    []dataset.Node{{ID: "a"}, {ID: "b"}},
		Edges:    []dataset.Edge{{From: "a", To: "b", Share: 1}, {From: "b", To: "a", Share: 1}},
		Scenario: dataset.Scenario{Name: "cycle", HorizonDays: 3},
	}
	if _, err := dataset.Validate(in); err == nil {
		t.Fatal("expected cycle validation error")
	}
}
