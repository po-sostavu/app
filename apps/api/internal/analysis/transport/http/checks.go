package analysishttp

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
)

func RegisterChecks(app *fiber.App, jobs *command.Jobs, ledger command.Ledger) {
	// Reject guests before decoding photos. The account checks again under the row lock.
	signedIn := func(c *fiber.Ctx) error {
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		b, err := ledger.Limits(c.UserContext(), s)
		if err != nil {
			return problem(c, err)
		}
		if b.Guest {
			return problem(c, domain.LoginRequired)
		}
		return c.Next()
	}
	decoder := new(command.PhotoReader)
	app.Post("/v1/checks", protect, signedIn, submit(jobs, func(ct string, body []byte) (command.Submission, error) {
		return parsePhoto(decoder, ct, body)
	}))
	app.Post("/v1/recalculations", protect, signedIn, submit(jobs, parseProfile))
	app.Get("/v1/checks/:key", signedIn, func(c *fiber.Ctx) error {
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		result, err := jobs.Get(c.UserContext(), s, c.Params("key"))
		if errors.Is(err, command.ErrRunning) {
			return processing(c)
		}
		if err != nil {
			return problem(c, err)
		}
		return sendResult(c, result)
	})
}

type parser func(string, []byte) (command.Submission, error)

func submit(jobs *command.Jobs, parse parser) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := c.BodyRaw()
		defer clear(raw)
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		key := c.Get("Idempotency-Key")
		if !command.ValidKey(key) {
			return problem(c, command.ErrInvalidKey)
		}
		if len(raw) > 1<<20 {
			return fiber.ErrRequestEntityTooLarge
		}
		if c.Get("Content-Encoding") != "" {
			return fiber.ErrBadRequest
		}
		in, err := parse(c.Get("Content-Type"), raw)
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrProfile):
				return httpserver.RespondError(c, 400, "invalid_profile", "Проверьте предпочтения и бюджет")
			case errors.Is(err, command.ErrPhoto):
				return httpserver.RespondError(c, 422, "invalid_photo", "Нужно чёткое фото состава в формате JPEG или PNG")
			case errors.Is(err, command.ErrPhotoBusy):
				return problem(c, command.ErrCapacity)
			case errors.Is(err, command.ErrInvalidKey):
				return problem(c, err)
			default:
				return fiber.ErrBadRequest
			}
		}
		in.Key, in.Session = key, s
		result, err := jobs.Submit(c.UserContext(), in)
		if err != nil {
			return problem(c, err)
		}
		if result == nil {
			return processing(c)
		}
		return sendResult(c, result)
	}
}

func processing(c *fiber.Ctx) error {
	c.Set("Retry-After", "1")
	return c.Status(fiber.StatusAccepted).JSON(struct {
		State string `json:"state"`
	}{"processing"})
}

func sendResult(c *fiber.Ctx, r *command.Result) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return c.Send(body)
}

func parseProfile(ct string, body []byte) (command.Submission, error) {
	var in command.Submission
	var input struct {
		Source     string         `json:"source_key"`
		Text       string         `json:"preferences"`
		Budget     jsontext.Value `json:"budget"`
		Categories jsontext.Value `json:"price_categories"`
	}
	kind, _, err := mime.ParseMediaType(ct)
	if err != nil || kind != "application/json" || len(body) > 8192 || json.Unmarshal(body, &input, json.RejectUnknownMembers(true)) != nil {
		return in, fiber.ErrBadRequest
	}
	if !command.ValidKey(input.Source) {
		return in, command.ErrInvalidKey
	}
	in.Source = input.Source
	in.Profile, err = parsePrices(input.Text, input.Budget, input.Categories)
	return in, err
}

func parsePrices(text string, budget, categories []byte) (domain.Profile, error) {
	if (budget == nil) == (categories == nil) {
		return domain.Profile{}, domain.ErrProfile
	}
	if categories != nil {
		var selected []string
		if len(categories) > 256 || json.Unmarshal(categories, &selected) != nil || selected == nil {
			return domain.Profile{}, domain.ErrProfile
		}
		return domain.NewProfileWithCategories(text, selected)
	}
	value, err := strconv.Atoi(string(budget))
	if err != nil || strconv.Itoa(value) != string(budget) {
		return domain.Profile{}, domain.ErrProfile
	}
	return domain.NewProfile(text, value)
}

// Read at most three bounded parts from the in-memory body. Never use
// FormFile or ParseMultipartForm, which can create temporary files.
func parsePhoto(decoder *command.PhotoReader, ct string, body []byte) (command.Submission, error) {
	var in command.Submission
	kind, params, err := mime.ParseMediaType(ct)
	boundary := params["boundary"]
	if err != nil || kind != "multipart/form-data" || len(boundary) == 0 || len(boundary) > 70 {
		return in, fiber.ErrBadRequest
	}
	form := multipart.NewReader(bytes.NewReader(body), boundary)
	parts := make(map[string][]byte, 3)
	defer func() {
		for _, v := range parts {
			clear(v)
		}
	}()
	var format string
	for {
		part, err := form.NextRawPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return in, fiber.ErrBadRequest
		}
		name := part.FormName()
		if _, ok := parts[name]; ok || len(part.Header.Values("Content-Disposition")) != 1 || part.Header.Get("Content-Transfer-Encoding") != "" {
			return in, fiber.ErrBadRequest
		}
		var limit int
		switch name {
		case "photo":
			if len(part.Header.Values("Content-Type")) != 1 {
				return in, command.ErrPhoto
			}
			format = part.Header.Get("Content-Type")
			limit = command.MaxPhotoBytes
		case "preferences":
			limit = 2500
		case "budget":
			limit = 4
		case "price_categories":
			limit = 256
		default:
			return in, fiber.ErrBadRequest
		}
		if name != "photo" && part.FileName() != "" {
			return in, fiber.ErrBadRequest
		}
		parts[name], err = io.ReadAll(io.LimitReader(part, int64(limit+1)))
		if err != nil || len(parts[name]) > limit {
			if name == "photo" {
				return in, command.ErrPhoto
			}
			return in, fiber.ErrBadRequest
		}
		if err = part.Close(); err != nil {
			return in, fiber.ErrBadRequest
		}
	}
	if len(parts) != 3 {
		return in, fiber.ErrBadRequest
	}
	text := strings.ReplaceAll(string(parts["preferences"]), "\r\n", "\n")
	in.Profile, err = parsePrices(text, parts["budget"], parts["price_categories"])
	if err != nil {
		return in, err
	}
	in.Digest = sha256.Sum256(parts["photo"])
	in.Photo, err = decoder.Read(format, parts["photo"])
	return in, err
}
