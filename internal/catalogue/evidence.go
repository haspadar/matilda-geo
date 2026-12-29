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

type Membership struct {
	ID          string  `json:"id"`
	Level       string  `json:"level"`
	Date        string  `json:"date"`
	Status      string  `json:"status"`
	ParentID    string  `json:"parent_id,omitempty"`
	Claims      []Claim `json:"claims"`
	OtherClaims []Claim `json:"other_claims,omitempty"`
}

func (key relationship) resolve(claims []Claim, date, cutoff string) Membership {
	m := Membership{ID: key.child, Level: key.level, Date: date, Status: "insufficient_evidence", Claims: []Claim{}}
	for _, claim := range claims {
		if date > cutoff || !claim.supports(date) {
			m.OtherClaims = append(m.OtherClaims, claim)
			continue
		}
		m.Claims = append(m.Claims, claim)
		switch m.Status {
		case "insufficient_evidence":
			m.Status = "confirmed"
			m.ParentID = claim.Parent
		case "confirmed":
			if m.ParentID != claim.Parent {
				m.Status = "conflict"
				m.ParentID = ""
			}
		}
	}
	return m
}

func (c Claim) supports(date string) bool {
	switch c.Kind {
	case "snapshot":
		return c.Observed == date
	case "interval":
		// An undated start cannot extend proof back before the observation.
		start := c.From
		if start == "" {
			start = c.Observed
		}
		return start != "" && start <= date && (c.Until == "" || date < c.Until)
	default:
		return false
	}
}
