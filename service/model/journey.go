package model

type Journey struct {
	ID         uint `json:"id"`
	Passengers uint `json:"passengers"`
	AssignedTo *Car `json:"assignedTo"`
}
