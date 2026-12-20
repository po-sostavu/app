package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

type Catalog struct {
	DB *sqlx.DB
}

// A single snapshot keeps component order, source and offer consistent.
const cardsSQL = `SELECT c.id, c.title, c.volume_ml, s.name, s.host, c.path,
 c.price_rub, c.stock, c.source, c.checked_on,
 ($1::timestamptz AT TIME ZONE 'Europe/Moscow')::date - c.checked_on,
 i.position, i.label
FROM catalog_card c
JOIN catalog_store s ON c.store_host = s.host
JOIN catalog_component i ON c.id = i.card_id
ORDER BY c.id, i.position`

func (c Catalog) Cards(ctx context.Context, now time.Time) ([]query.Card, error) {
	rows, err := c.DB.QueryContext(ctx, cardsSQL, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	cards := make([]query.Card, 0, 10)
	var current *query.Card
	var invalid bool
	var id int
	for rows.Next() {
		var card query.Card
		var host, path, source, label string
		var date time.Time
		var age, position int
		if err := rows.Scan(&card.ID, &card.Title, &card.VolumeML, &card.Shop, &host, &path,
			&card.PriceRUB, &card.Stock, &source, &date, &age, &position, &label); err != nil {
			return nil, err
		}
		if current == nil || card.ID != id {
			if current != nil && !invalid {
				cards = append(cards, *current)
			}
			id = card.ID
			card.URL = shopURL(host, path)
			card.CheckedOn = date.Format(time.DateOnly)
			applyFreshness(&card, source, age)
			current = &card
			invalid = card.URL == ""
		}
		if position != len(current.Components)+1 || strings.TrimSpace(label) == "" {
			invalid = true
			continue
		}
		current.Components = append(current.Components, label)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if current != nil && !invalid {
		cards = append(cards, *current)
	}
	return cards, nil
}

func applyFreshness(c *query.Card, source string, age int) {
	c.Indexed = source == "indexed"
	fresh := source == "direct" && age >= 0 && age <= 7
	c.PriceVerified = fresh && c.PriceRUB != nil
	if !fresh && c.Stock == query.InStock {
		c.Stock = query.Unknown
	}
}

func shopURL(host, path string) string {
	switch {
	case host == "www.letu.ru" && strings.HasPrefix(path, "/product/"):
	case host == "aravia.ru" && strings.HasPrefix(path, "/catalog/"):
	default:
		return ""
	}
	if strings.ContainsAny(path, "?#\\%\r\n") || strings.Contains(path, "..") || strings.Contains(path, "//") {
		return ""
	}
	return "https://" + host + path
}
