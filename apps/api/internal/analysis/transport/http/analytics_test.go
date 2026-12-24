package analysishttp

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type analyticsStore struct{ command.Store }

func (analyticsStore) Balance(context.Context, command.Owner) (domain.Balance, error) {
	return domain.Balance{}, nil
}

type captured struct {
	count int
	actor [16]byte
}

func (c *captured) Capture(actor [16]byte, _ tracking.Interaction) { c.count++; c.actor = actor }
func TestCaptureBoundary(t *testing.T) {
	app := httpserver.New(t.Context(), config.HTTP{RequestTimeout: time.Second, BodyLimit: 1 << 20}, nil, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sink := new(captured)
	RegisterAnalytics(app, command.Ledger{Store: analyticsStore{}}, sink)
	s := command.NewSession()
	const base = `{"source":"pwa","version":1,"platform":"web","eventId":"45c9c818-3fe8-478e-9243-a8fad51355af","kind":"app_opened"`
	for _, tc := range []struct {
		origin string
		cookie bool
		body   string
		status int
	}{
		{"https://foreign.invalid", true, base + "}", 403},
		{"https://app.example", false, base + "}", 401},
		{"https://app.example", true, base + `,"preferences":"private"}`, 400},
		{"https://app.example", true, strings.Replace(base, "app_opened", "trial_pack_activated", 1) + "}", 400},
		{"https://app.example", true, base + "}", 204},
	} {
		r := httptest.NewRequest(http.MethodPost, "/v1/events", strings.NewReader(tc.body))
		r.Host = "app.example"
		r.Header.Set("X-PoSostavu", "1")
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", "application/json")
		if tc.cookie {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: s.CookieValue()})
		}
		res, err := app.Test(r, 3000)
		if err != nil {
			t.Fatal("request did not reach test handler")
		}
		_ = res.Body.Close()
		if res.StatusCode != tc.status {
			t.Fatalf("status %d, want %d", res.StatusCode, tc.status)
		}
	}
	if sink.count != 1 || sink.actor != s.AnalyticsID() || sink.actor == command.NewSession().AnalyticsID() {
		t.Fatal("unexpected capture or correlation")
	}
}
