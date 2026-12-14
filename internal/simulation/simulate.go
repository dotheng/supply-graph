package simulation

import (
	"math"

	"github.com/dotheng/supply-graph/internal/dataset"
)

type NodeResult struct {
	NodeID              string  `json:"node_id"`
	PeakLoss            float64 `json:"peak_loss"`
	FirstImpactDay      int     `json:"first_impact_day"`
	CumulativeLossDays  float64 `json:"cumulative_loss_days"`
	EndingInventoryDays float64 `json:"ending_inventory_days"`
}

type Result struct {
	Scenario    string       `json:"scenario"`
	HorizonDays int          `json:"horizon_days"`
	Nodes       []NodeResult `json:"nodes"`
}

func Run(v *dataset.Validated, s dataset.Scenario) Result {
	losses := make(map[string][]float64, len(v.Nodes))
	inventory := make(map[string]float64, len(v.Nodes))
	capacity := make(map[string]float64, len(v.Nodes))
	for _, n := range v.Nodes {
		losses[n.ID] = make([]float64, s.HorizonDays+1)
		inventory[n.ID] = n.BufferDays
		capacity[n.ID] = n.BufferDays
	}

	for day := 1; day <= s.HorizonDays; day++ {
		for _, id := range v.Order {
			direct := 0.0
			for _, shock := range s.Shocks {
				if shock.TargetNode == id && day >= shock.StartDay && day < shock.StartDay+shock.DurationDays {
					direct = math.Max(direct, shock.Severity)
				}
			}

			upstream := 0.0
			for _, edge := range v.Incoming[id] {
				sourceDay := day - edge.LeadTimeDays
				if sourceDay >= 1 {
					upstream += edge.Share * losses[edge.From][sourceDay]
				}
			}
			if upstream > 1 {
				upstream = 1
			}
			shortage := math.Max(direct, upstream)

			if shortage > 0 {
				if inventory[id] > 0 {
					inventory[id] = math.Max(0, inventory[id]-shortage)
					losses[id][day] = 0
				} else {
					losses[id][day] = shortage
				}
			} else if inventory[id] < capacity[id] {
				inventory[id] = math.Min(capacity[id], inventory[id]+0.25)
			}
		}
	}

	result := Result{Scenario: s.Name, HorizonDays: s.HorizonDays}
	for _, n := range v.Nodes {
		var peak, total float64
		first := 0
		for day := 1; day <= s.HorizonDays; day++ {
			loss := losses[n.ID][day]
			if loss > peak {
				peak = loss
			}
			if loss > 0 && first == 0 {
				first = day
			}
			total += loss
		}
		result.Nodes = append(result.Nodes, NodeResult{
			NodeID: n.ID, PeakLoss: round3(peak), FirstImpactDay: first,
			CumulativeLossDays: round3(total), EndingInventoryDays: round3(inventory[n.ID]),
		})
	}
	return result
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
