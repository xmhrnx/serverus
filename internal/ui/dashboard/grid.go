package dashboard

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/serverus/internal/domain"
)

const columns = 12

// span is how many twelfths a card of size takes in a row width dp
// wide: four small cards across a wide window, two on a medium one, and
// one per row on a phone.
func span(size domain.CardSize, width int) int {
	s := size.Span()
	switch {
	case size == domain.CardFill:
		return 0 // what's left of the row, worked out as it's packed
	case width >= 920:
		return s
	case width >= 520:
		if size == domain.CardSmall {
			return 6
		}
		return columns
	}
	return columns
}

type cell struct {
	span int
	el   giode.Element
}
