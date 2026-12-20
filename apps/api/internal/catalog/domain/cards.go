package domain

type Stock string

const (
	InStock     Stock = "in_stock"
	Unknown     Stock = "unknown"
	Unavailable Stock = "unavailable"
)

// Card describes one pack at a particular shop. A missing price is not zero.
type Card struct {
	ID            int
	Title         string
	VolumeML      int
	Shop          string
	URL           string
	CheckedOn     string
	PriceRUB      *int
	PriceVerified bool
	Indexed       bool
	Stock         Stock
	Components    []string
}

// WithEvidence distinguishes an approximate price from a recent direct
// observation. An old positive stock report cannot promise availability.
func (c Card) WithEvidence(source string, ageDays int) Card {
	c.Indexed = source == "indexed"
	fresh := source == "direct" && ageDays >= 0 && ageDays <= 7
	c.PriceVerified = fresh && c.PriceRUB != nil
	if !fresh && c.Stock == InStock {
		c.Stock = Unknown
	}
	return c
}
