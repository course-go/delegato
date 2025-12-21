package status

type Status struct {
	Name       string           `json:"name"`
	Components map[string]State `json:"components"`
}
