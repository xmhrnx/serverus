package domain

// CardSize is how much of a dashboard row a card takes.
type CardSize string

const (
	CardSmall  CardSize = "small"  // a quarter of a wide row
	CardMedium CardSize = "medium" // half
	CardLarge  CardSize = "large"  // the whole row
	// CardFill takes what's left of its row, or the whole of a new one.
	CardFill CardSize = "fill"
)

// Span is the card's width in twelfths of a row; 0 for CardFill, whose
// width depends on its row.
func (s CardSize) Span() int {
	switch s {
	case CardSmall:
		return 3
	case CardLarge:
		return 12
	case CardFill:
		return 0
	}
	return 6
}

// DashboardCard is one card placed on a dashboard.
type DashboardCard struct {
	Kind string   `json:"kind"`
	Size CardSize `json:"size"`
}

// Dashboard names the dashboards whose cards the user arranges.
const (
	DashboardFleet  = "fleet"  // every server at once
	DashboardServer = "server" // one server's overview, shared by all servers
)
