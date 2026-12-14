package dataset

import (
	"fmt"
	"math"
)

type Validated struct {
	Nodes    []Node
	Edges    []Edge
	Order    []string
	ByID     map[string]Node
	Incoming map[string][]Edge
}

func Validate(in Input) (*Validated, error) {
	if len(in.Nodes) == 0 {
		return nil, fmt.Errorf("dataset has no nodes")
	}
	v := &Validated{
		Nodes: in.Nodes, Edges: in.Edges,
		ByID: make(map[string]Node), Incoming: make(map[string][]Edge),
	}
	outgoing := make(map[string][]string)
	indegree := make(map[string]int)
	outgoingShare := make(map[string]float64)

	for _, n := range in.Nodes {
		if n.ID == "" {
			return nil, fmt.Errorf("node has empty id")
		}
		if _, ok := v.ByID[n.ID]; ok {
			return nil, fmt.Errorf("duplicate node id %q", n.ID)
		}
		if n.BufferDays < 0 || math.IsNaN(n.BufferDays) || math.IsInf(n.BufferDays, 0) {
			return nil, fmt.Errorf("node %q has invalid buffer_days", n.ID)
		}
		v.ByID[n.ID] = n
		indegree[n.ID] = 0
	}

	for _, e := range in.Edges {
		if _, ok := v.ByID[e.From]; !ok {
			return nil, fmt.Errorf("edge references unknown source %q", e.From)
		}
		if _, ok := v.ByID[e.To]; !ok {
			return nil, fmt.Errorf("edge references unknown target %q", e.To)
		}
		if e.From == e.To {
			return nil, fmt.Errorf("self-loop at node %q", e.From)
		}
		if e.Share < 0 || e.Share > 1 || math.IsNaN(e.Share) || math.IsInf(e.Share, 0) {
			return nil, fmt.Errorf("edge %s -> %s has share outside [0,1]", e.From, e.To)
		}
		if e.LeadTimeDays < 0 {
			return nil, fmt.Errorf("edge %s -> %s has negative lead_time_days", e.From, e.To)
		}
		outgoingShare[e.From] += e.Share
		outgoing[e.From] = append(outgoing[e.From], e.To)
		indegree[e.To]++
		v.Incoming[e.To] = append(v.Incoming[e.To], e)
	}
	for id, share := range outgoingShare {
		if share > 1.0000001 {
			return nil, fmt.Errorf("outgoing shares for %q sum to %.3f (maximum 1)", id, share)
		}
	}

	queue := make([]string, 0)
	for id, degree := range indegree {
		if degree == 0 {
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		v.Order = append(v.Order, id)
		for _, next := range outgoing[id] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(v.Order) != len(in.Nodes) {
		return nil, fmt.Errorf("network contains a directed cycle")
	}

	reachable := make(map[string]bool)
	for _, id := range v.Order {
		if len(v.Incoming[id]) == 0 {
			reachable[id] = true
		}
		for _, e := range v.Incoming[id] {
			if reachable[e.From] {
				reachable[id] = true
			}
		}
	}
	for _, n := range in.Nodes {
		if !reachable[n.ID] {
			return nil, fmt.Errorf("node %q is disconnected from every source", n.ID)
		}
	}
	if err := ValidateScenario(in.Scenario, v.ByID); err != nil {
		return nil, err
	}
	return v, nil
}

func ValidateScenario(s Scenario, nodes map[string]Node) error {
	if s.Name == "" {
		return fmt.Errorf("scenario name is required")
	}
	if s.HorizonDays <= 0 || s.HorizonDays > 3650 {
		return fmt.Errorf("horizon_days must be between 1 and 3650")
	}
	for i, sh := range s.Shocks {
		if _, ok := nodes[sh.TargetNode]; !ok {
			return fmt.Errorf("shock %d targets unknown node %q", i, sh.TargetNode)
		}
		if sh.Severity < 0 || sh.Severity > 1 || math.IsNaN(sh.Severity) || math.IsInf(sh.Severity, 0) {
			return fmt.Errorf("shock %d severity must be between 0 and 1", i)
		}
		if sh.StartDay < 1 || sh.DurationDays < 1 {
			return fmt.Errorf("shock %d start_day and duration_days must be positive", i)
		}
		if sh.StartDay+sh.DurationDays-1 > s.HorizonDays {
			return fmt.Errorf("shock %d extends beyond simulation horizon", i)
		}
	}
	return nil
}
