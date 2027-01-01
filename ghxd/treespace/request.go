package treespace

import "fmt"

type Request struct {
	Type       string  `json:"type"`
	DeliveryID string  `json:"delivery_id"`
	Scenario   string  `json:"scenario"`
	Repositories []RequestRepository `json:"repositories"`
}

type RequestRepository struct {
	Repository  string `json:"repository"`
	PullRequest int    `json:"pull_request"`
	Revision    string `json:"revision"`
}

func (r Request) Validate() error {
	if r.Type != "treespace.requested" || r.DeliveryID == "" || r.Scenario == "" || len(r.Repositories) == 0 {
		return fmt.Errorf("invalid treespace request")
	}
	for _, repo := range r.Repositories {
		if repo.Repository == "" || repo.PullRequest < 1 || (repo.Revision != "head" && repo.Revision != "merge") {
			return fmt.Errorf("invalid treespace request repository")
		}
	}
	return nil
}
