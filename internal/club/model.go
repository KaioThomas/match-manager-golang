package club

type Club struct {
	Id string `json:"id"`
	Name string `json:"name"`
	StateAcronym string `json:"stateAcronym"`
	CreationDate string `json:"creationDate"`
	Active bool `json:"active"`
}