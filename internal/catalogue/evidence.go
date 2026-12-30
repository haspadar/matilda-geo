package catalogue

type relationship struct {
	child, level string
}

type Claim struct {
	Child    string `json:"child"`
	Parent   string `json:"parent"`
	Level    string `json:"level"`
	Kind     string `json:"kind"`
	Source   string `json:"source"`
	From     string `json:"from,omitempty"`
	Until    string `json:"until,omitempty"`
	Observed string `json:"observed"`
}

// ClaimIndex groups claims by child and level in observation order.
type ClaimIndex map[relationship][]Claim

func (index ClaimIndex) Add(claim Claim) {
	key := relationship{claim.Child, claim.Level}
	index[key] = append(index[key], claim)
}
