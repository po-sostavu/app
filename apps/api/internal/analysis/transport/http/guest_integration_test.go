//go:build integration

package analysishttp

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	ledgerdb "github.com/po-sostavu/app/apps/api/internal/analysis/infrastructure/postgres"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
	"github.com/po-sostavu/app/apps/api/internal/platform/postgres"
)

func TestSessionBoundary(t *testing.T) {
	if os.Getenv("POSOSTAVU_TEST_DB") != "1" {
		t.Fatal("requires isolated database")
	}
	cfg, err := config.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	db, err := postgres.Open(t.Context(), cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	app := httpserver.New(t.Context(), cfg.HTTP, db, cfg.Database.QueryTimeout, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	store := ledgerdb.Ledger{DB: db, Timeout: cfg.Database.QueryTimeout}
	ledger := command.Ledger{Store: store}
	RegisterGuest(app, ledger)
	RegisterProfiles(app, command.Profiles{Store: store, Identity: command.DemoIdentity{}})
	RegisterChecks(app, nil, ledger)
	const origin = "https://guest.example"
	var cookie *http.Cookie
	call := func(method, path, from, key string, status int, payload ...string) balanceResponse {
		t.Helper()
		req := httptest.NewRequest(method, "/v1/"+path, strings.NewReader(strings.Join(payload, "")))
		if len(payload) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Host = "guest.example"
		if from != "" {
			req.Header.Set("Origin", from)
			req.Header.Set("X-PoSostavu", "1")
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res, err := app.Test(req, 5000)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != status || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Request-ID") == "" {
			t.Fatalf("%s: got %d instead of %d", path, res.StatusCode, status)
		}
		var b balanceResponse
		if status != 200 {
			return b
		}
		if err = json.NewDecoder(res.Body).Decode(&b); err != nil {
			t.Fatal(err)
		}
		if cookies := res.Cookies(); len(cookies) > 0 {
			if cookie != nil && (path != "profile" || cookie.Value == cookies[0].Value) {
				t.Fatal("unexpected session change")
			}
			cookie = cookies[0]
			session, parseErr := command.ParseSession(cookie.Value)
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			owner := session.Owner()
			t.Cleanup(func() { _, _ = db.Exec("DELETE FROM analysis_guest WHERE guest_hash=$1", owner[:]) })
			if cookie.Name != cookieName || !cookie.HttpOnly || !cookie.Secure || cookie.Domain != "" || cookie.Path != "/" || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge != 0 || !cookie.Expires.IsZero() {
				t.Fatal("cookie attributes")
			}
		}
		return b
	}
	call("GET", "limits", "", "", 401)
	call("POST", "session", "", "", 403)
	call("POST", "session", "https://guest.example.invalid", "", 403)
	call("POST", "session", "http://guest.example", "", 403)
	b := call("POST", "session", origin, "", 200)
	if cookie == nil || !b.Guest || b.Free != 0 || b.Demo != 0 || b.Paid != 0 || len(b.Offers) != 0 {
		t.Fatal("session creation")
	}
	s, err := command.ParseSession(cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	id := s.Owner()
	currentID := func() command.Owner {
		active, parseErr := command.ParseSession(cookie.Value)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		return active.Owner()
	}
	call("POST", "session", origin, "", 200)
	call("POST", "demo-packs", origin, "invalid", 400)
	const key = "b4d1f616-93bd-4485-b578-e3d9945eef91"
	call("POST", "packs", origin, key, 403, `{"offer_id":"checks-5-v1"}`)
	call("POST", "demo-packs", origin, key, 403)
	call("POST", "checks", origin, key, 403)
	call("POST", "recalculations", origin, key, 403)
	call("GET", "checks/"+key, "", "", 403)
	call("POST", "profile", origin, "b4d1f616-93bd-4485-b578-e3d9945eefb1", 200, `{"action":"save","settings":{"preferences":"abc","price_categories":[]}}`)
	call("POST", "checks", origin, key, 403)
	if v := call("GET", "limits", "", "", 200); !v.Guest || len(v.Offers) > 0 || v.Free != 0 {
		t.Fatal("settings grant access")
	}
	saved, err := store.ReadProfile(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	call("POST", "profile", origin, "b4d1f616-93bd-4485-b578-e3d9945eefb2", 200, `{"action":"login","provider":"yandex","revision":"`+saved.Revision+`"}`)
	if _, err = ledger.Limits(t.Context(), s); err != command.ErrSession {
		t.Fatal("prior cookie still active")
	}
	id = currentID()
	b = call("GET", "limits", "", "", 200)
	if b.Guest || b.Free != 10 || len(b.Offers) != 3 || b.Offers[0].Price != 69 || b.Offers[0].Payment != "test" {
		t.Fatal("login did not unlock balance")
	}
	call("POST", "demo-packs", origin, key, 409)
	if _, err = db.Exec("UPDATE analysis_guest SET free_remaining=0 WHERE guest_hash=$1", id[:]); err != nil {
		t.Fatal(err)
	}
	call("POST", "demo-packs", origin, key, 409)
	const second = "e083b84f-77f7-423a-b725-c5c8acde5736"
	call("POST", "demo-packs", "https://other.example", second, 403)
	call("POST", "demo-packs", origin, second, 200)
	if got := call("GET", "limits", "", "", 200); got.Free != 0 || got.Demo != 20 {
		t.Fatal("pack missing")
	}
	const third = "78820723-39d2-48aa-be3b-d0f31c4d55ec"
	const choose = `{"offer_id":"checks-5-v1"}`
	call("POST", "packs", origin, second, 200, `{"offer_id":"checks-20-v1"}`)
	call("POST", "packs", origin, second, 409, choose)
	call("POST", "packs", "https://other.example", third, 403, choose)
	if _, err = db.Exec("UPDATE analysis_guest SET demo_remaining=0 WHERE guest_hash=$1", id[:]); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"", `null`, `{}`, `{"offer_id":"unknown"}`, `{"offer_id":"checks-5-v1","price_rub":1}`, `{"offer_id":"checks-5-v1","offer_id":"checks-5-v1"}`} {
		call("POST", "packs", origin, third, 400, invalid)
	}
	for range 2 {
		got := call("POST", "packs", origin, third, 200, choose)
		if got.Paid != 5 || got.Demo != got.Paid || got.Free != 0 {
			t.Fatal("wrong trial balance")
		}
	}
	call("POST", "demo-packs", origin, third, 409)
	saved, err = store.ReadProfile(t.Context(), currentID())
	if err != nil {
		t.Fatal(err)
	}
	call("POST", "profile", origin, "b4d1f616-93bd-4485-b578-e3d9945eefb3", 200, `{"action":"delete","revision":"`+saved.Revision+`"}`)
	if hidden := call("POST", "session", origin, "", 200); !hidden.Guest || hidden.Paid != 0 || len(hidden.Offers) != 0 {
		t.Fatal("prices visible after deletion")
	}
	call("POST", "packs", origin, third, 403, choose)
	call("POST", "profile", origin, "b4d1f616-93bd-4485-b578-e3d9945eefb4", 200, `{"action":"login","provider":"vk"}`)
	if current := call("GET", "limits", "", "", 200); current.Guest || current.Free != 10 || current.Paid != 0 {
		t.Fatal("login inherited stored balance")
	}
	saved, err = store.ReadProfile(t.Context(), currentID())
	if err != nil {
		t.Fatal(err)
	}
	call("POST", "profile", origin, "b4d1f616-93bd-4485-b578-e3d9945eefb5", 200, `{"action":"logout","revision":"`+saved.Revision+`"}`)
	if hidden := call("GET", "limits", "", "", 200); !hidden.Guest || hidden.Paid != 0 || len(hidden.Offers) != 0 {
		t.Fatal("balance visible after logout")
	}
	call("POST", "packs", origin, third, 403, choose)
	call("POST", "checks", origin, key, 403)
	call("GET", "checks/"+key, "", "", 403)
	call("POST", "profile", origin, "b4d1f616-93bd-4485-b578-e3d9945eefb6", 200, `{"action":"login","provider":"vk"}`)
	if current := call("GET", "limits", "", "", 200); current.Guest || current.Free != 10 || current.Paid != 0 {
		t.Fatal("logout inherited stored balance")
	}
}
