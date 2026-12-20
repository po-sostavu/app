package domain

import "errors"

// IDs identify a particular price and number of checks. A different offer
// must use a new ID so an old confirmation cannot authorize a different price.
const LegacyPackID = "checks-20-v1"

var ErrPack = errors.New("unknown check pack")

type Pack struct {
	ID       string
	Checks   int
	PriceRUB int
}

func Packs() []Pack {
	return []Pack{
		{"checks-5-v1", 5, 69},
		{"checks-10-v1", 10, 119},
		{LegacyPackID, 20, 199},
	}
}

func FindPack(id string) (Pack, bool) {
	for _, pack := range Packs() {
		if pack.ID == id {
			return pack, true
		}
	}
	return Pack{}, false
}

// Purchase credits a simulated checkout only. No payment data is accepted.
func (b Balance) Purchase(pack Pack) (Balance, error) {
	if known, ok := FindPack(pack.ID); !ok || known != pack {
		return b, ErrPack
	}
	if !b.Empty() {
		return b, ErrRemaining
	}
	b.Paid = pack.Checks
	return b, nil
}
