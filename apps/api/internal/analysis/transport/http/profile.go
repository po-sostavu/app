package analysishttp

import (
	"encoding/json/v2"
	"errors"
	"mime"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
)

type profileBody struct {
	Action   string `json:"action"`
	Revision string `json:"revision"`
	Provider string `json:"provider"`
	Token    string `json:"token"`
	Settings *struct {
		Preferences string   `json:"preferences"`
		Categories  []string `json:"price_categories"`
	} `json:"settings"`
}

type profileResponse struct {
	Provider    string     `json:"provider"`
	Revision    string     `json:"revision"`
	Preferences string     `json:"preferences"`
	Categories  []string   `json:"price_categories"`
	Token       string     `json:"token,omitempty"`
	Expires     *time.Time `json:"expires_at,omitempty"`
}

func sendProfile(c *fiber.Ctx, reply command.ProfileReply) error {
	p := reply.Profile
	result := profileResponse{Provider: p.Provider, Revision: p.Revision, Preferences: p.Preferences, Categories: append([]string{}, p.Categories...), Token: reply.Token}
	if !reply.Expires.IsZero() {
		result.Expires = &reply.Expires
	}
	return c.JSON(result)
}

func RegisterProfiles(app *fiber.App, profiles command.Profiles) {
	app.Get("/v1/profile", protect, func(c *fiber.Ctx) error {
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		p, err := profiles.Read(c.UserContext(), s)
		if err != nil {
			return problem(c, err)
		}
		return sendProfile(c, command.ProfileReply{Profile: p})
	})
	app.Post("/v1/profile", protect, func(c *fiber.Ctx) error {
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		raw := c.BodyRaw()
		defer clear(raw)
		ct, _, err := mime.ParseMediaType(c.Get("Content-Type"))
		var body profileBody
		if err != nil || ct != "application/json" || c.Get("Content-Encoding") != "" || len(raw) > 8192 ||
			json.Unmarshal(raw, &body, json.RejectUnknownMembers(true)) != nil {
			return fiber.ErrBadRequest
		}
		input := command.ProfileChange{Action: body.Action, Revision: body.Revision, Provider: body.Provider, Token: body.Token}
		if v := body.Settings; v != nil {
			if v.Categories == nil {
				return fiber.ErrBadRequest
			}
			input.Values = &command.Settings{Preferences: v.Preferences, Categories: v.Categories}
		}
		reply, err := profiles.Change(c.UserContext(), s, c.Get("Idempotency-Key"), input)
		switch {
		case errors.Is(err, domain.ErrProfile):
			return httpserver.RespondError(c, 400, "invalid_profile", "Проверьте параметры профиля")
		case errors.Is(err, command.ProfileConflict):
			return httpserver.RespondError(c, 409, string(command.ProfileConflict), "Загрузите текущую версию профиля")
		case errors.Is(err, command.LinkExpired):
			return httpserver.RespondError(c, 410, string(command.LinkExpired), "Ссылка недоступна. Запросите новую ссылку")
		case err != nil:
			return problem(c, err)
		}
		if reply.Rotated {
			setSession(c, reply.Session)
		}
		return sendProfile(c, reply)
	})
}
