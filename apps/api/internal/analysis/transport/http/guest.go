package analysishttp

import (
	"encoding/json/v2"
	"errors"
	"mime"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
)

const cookieName = "__Host-posostavu"

type packOffer struct {
	ID      string `json:"id"`
	Checks  int    `json:"checks"`
	Price   int    `json:"price_rub"`
	Payment string `json:"payment"`
}

type balanceResponse struct {
	Guest   bool        `json:"guest"`
	Free    int         `json:"free"`
	Paid    int         `json:"paid"`
	Demo    int         `json:"demo"` // v1 clients read the same checks from this field.
	ResetAt time.Time   `json:"reset_at"`
	Offers  []packOffer `json:"offers"`
}

func balance(b domain.Balance) balanceResponse {
	if b.Guest {
		return balanceResponse{Guest: true, ResetAt: b.NextReset(), Offers: []packOffer{}}
	}
	packs := domain.Packs()
	offers := make([]packOffer, 0, len(packs))
	for _, p := range packs {
		offers = append(offers, packOffer{ID: p.ID, Checks: p.Checks, Price: p.PriceRUB, Payment: "test"})
	}
	return balanceResponse{Free: b.Free, Paid: b.Paid, Demo: b.Paid, ResetAt: b.NextReset(), Offers: offers}
}

func session(c *fiber.Ctx) (command.Session, error) {
	return command.ParseSession(c.Cookies(cookieName))
}

func setSession(c *fiber.Ctx, s command.Session) {
	c.Cookie(&fiber.Cookie{Name: cookieName, Value: s.CookieValue(), Secure: true, HTTPOnly: true, SameSite: "Strict", Path: "/"})
}

func protect(c *fiber.Ctx) error {
	if c.Get("X-PoSostavu") != "1" || !sameOrigin(c) {
		return httpserver.RespondError(c, 403, "origin_denied", "Запрос разрешён только из приложения")
	}
	return c.Next()
}

func sameOrigin(c *fiber.Ctx) bool {
	if site := c.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return false
	}
	origin := c.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || !strings.EqualFold(u.Host, string(c.Request().Header.Host())) {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")
}

func RegisterGuest(app *fiber.App, ledger command.Ledger) {
	app.Post("/v1/session", protect, func(c *fiber.Ctx) error {
		if len(c.BodyRaw()) != 0 {
			return fiber.ErrBadRequest
		}
		old, _ := session(c)
		s, b, err := ledger.Open(c.UserContext(), old)
		if err != nil {
			return problem(c, err)
		}
		if s != old {
			setSession(c, s)
		}
		return c.JSON(balance(b))
	})
	app.Get("/v1/limits", func(c *fiber.Ctx) error {
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		b, err := ledger.Limits(c.UserContext(), s)
		if err != nil {
			return problem(c, err)
		}
		return c.JSON(balance(b))
	})
	app.Post("/v1/packs", protect, func(c *fiber.Ctx) error {
		body := c.BodyRaw()
		defer clear(body)
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		var req struct {
			Offer string `json:"offer_id"`
		}
		kind, _, err := mime.ParseMediaType(c.Get("Content-Type"))
		if err != nil || kind != "application/json" || c.Get("Content-Encoding") != "" || len(body) > 256 || json.Unmarshal(body, &req, json.RejectUnknownMembers(true)) != nil || req.Offer == "" {
			return fiber.ErrBadRequest
		}
		b, err := ledger.Purchase(c.UserContext(), s, c.Get("Idempotency-Key"), req.Offer)
		if err != nil {
			return problem(c, err)
		}
		return c.JSON(balance(b))
	})
	app.Post("/v1/demo-packs", protect, func(c *fiber.Ctx) error {
		if len(c.BodyRaw()) != 0 {
			return fiber.ErrBadRequest
		}
		s, err := session(c)
		if err != nil {
			return problem(c, err)
		}
		b, err := ledger.Activate(c.UserContext(), s, c.Get("Idempotency-Key"))
		if err != nil {
			return problem(c, err)
		}
		return c.JSON(balance(b))
	})
}

func problem(c *fiber.Ctx, err error) error {
	if errors.Is(err, domain.LoginRequired) {
		return httpserver.RespondError(c, 403, string(domain.LoginRequired), "Войдите в профиль, чтобы продолжить")
	}
	if errors.Is(err, domain.ErrPack) {
		return httpserver.RespondError(c, 400, "invalid_pack", "Такого пакета нет. Обновите список и выберите пакет заново")
	}
	var issue command.Problem
	if !errors.As(err, &issue) {
		return httpserver.RespondError(c, 503, "dependency_unavailable", "Сервис временно недоступен")
	}
	status := 409
	var message string
	switch issue {
	case command.ErrSession:
		status, message = 401, "Откройте гостевую сессию"
	case command.ErrInvalidKey:
		status, message = 400, "Нужен корректный ключ операции"
	case command.ErrBalanceFull:
		message = "Весь пакет не поместится на счёте. Выберите меньший пакет или используйте часть проверок"
	case command.ErrRemaining:
		message = "Сначала используйте оставшиеся проверки"
	case command.ErrKeyConflict:
		message = "Этот ключ уже использован для другого запроса"
	case command.ErrBusy:
		message = "Дождитесь окончания текущей проверки"
	case command.ErrRunning:
		message = "Проверка ещё идёт"
	case command.ErrNotFound:
		status, message = 404, "Результат недоступен или срок хранения истёк"
	case command.ErrUnknown:
		message = "Исход проверки неизвестен. Автоматического повтора не будет"
	case command.ErrCapacity:
		status, message = 429, "Сервис загружен. Попробуйте позже"
	case command.ErrLabel:
		status, message = 422, "Не удалось прочитать весь состав. Переснимите этикетку при хорошем освещении"
	case command.ErrAnalysis:
		status, message = 502, "Не удалось подтвердить разбор состава"
	case command.ErrProcessing:
		status, message = 503, "Обработка остановлена. Проверку не списали"
	case command.ErrProvider:
		status, message = 503, "Сервис анализа временно недоступен"
	case command.ErrUnsupported:
		message = "Общий разбор недоступен. Пересчитать эту оценку не получится"
	case command.ErrNoChecks:
		message = "Проверки закончились. Выберите пакет"
	default:
		return httpserver.RespondError(c, 503, "dependency_unavailable", "Сервис временно недоступен")
	}
	return httpserver.RespondError(c, status, string(issue), message)
}
