package dataset

type Node struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Region     string  `json:"region"`
	BufferDays float64 `json:"buffer_days"`
}

type Edge struct {
	From         string  `json:"from"`
	To           string  `json:"to"`
	Share        float64 `json:"share"`
	LeadTimeDays int     `json:"lead_time_days"`
	Mode         string  `json:"mode"`
}

type Shock struct {
	TargetNode   string  `json:"target_node"`
	Severity     float64 `json:"severity"`
	StartDay     int     `json:"start_day"`
	DurationDays int     `json:"duration_days"`
}

type Scenario struct {
	Name        string  `json:"name"`
	HorizonDays int     `json:"horizon_days"`
	Shocks      []Shock `json:"shocks"`
}

type Input struct {
	Nodes    []Node   `json:"nodes"`
	Edges    []Edge   `json:"edges"`
	Scenario Scenario `json:"scenario"`
}
