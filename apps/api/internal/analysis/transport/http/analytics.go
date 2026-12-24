package analysishttp

import (
	"encoding/json/v2"
	"mime"

	"github.com/gofiber/fiber/v2"
	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

func RegisterAnalytics(app *fiber.App, ledger command.Ledger, sink tracking.InteractionPort) {
	app.Post("/v1/events", protect, func(c *fiber.Ctx) error {
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		body := c.BodyRaw()
		defer clear(body)
		var event tracking.Interaction
		kind, _, err := mime.ParseMediaType(c.Get("Content-Type"))
		if err != nil || kind != "application/json" || c.Get("Content-Encoding") != "" || len(body) > 512 || json.Unmarshal(body, &event, json.RejectUnknownMembers(true)) != nil || !event.Valid() {
			return fiber.ErrBadRequest
		}
		if sink != nil {
			if _, err = ledger.Limits(c.UserContext(), s); err != nil {
				return problem(c, err)
			}
			sink.Capture(s.AnalyticsID(), event)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
}
