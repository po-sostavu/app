//go:build integration

package analysishttp

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	ledgerdb "github.com/po-sostavu/app/apps/api/internal/analysis/infrastructure/postgres"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	"github.com/po-sostavu/app/apps/api/internal/platform/httpserver"
	"github.com/po-sostavu/app/apps/api/internal/platform/postgres"
)

func TestProfileTransfer(t *testing.T) {
	if os.Getenv("POSOSTAVU_TEST_DB") != "1" {
		t.Fatal("requires isolated database")
	}
	ctx := t.Context()
	cfg, err := config.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	db, err := postgres.Open(ctx, cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := ledgerdb.Ledger{DB: db, Timeout: cfg.Database.QueryTimeout}
	service := command.Profiles{Store: store, Identity: command.DemoIdentity{}}
	app := httpserver.New(ctx, cfg.HTTP, db, cfg.Database.QueryTimeout, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	RegisterProfiles(app, service)
	var guests [3]command.Session
	for i := range guests {
		guests[i] = command.NewSession()
		id := guests[i].Owner()
		if _, err = store.Create(ctx, id); err != nil {
			t.Fatal(err)
		}
		defer func() { _, _ = db.Exec("DELETE FROM analysis_guest WHERE guest_hash=$1", id[:]) }()
	}
	const origin = "https://profile.example"
	call := func(who int, origin, key, body string, status int) profileResponse {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		req := httptest.NewRequest(method, "/v1/profile", strings.NewReader(body))
		req.Host = "profile.example"
		req.Header.Set("X-PoSostavu", "1")
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		if who >= 0 {
			req.AddCookie(&http.Cookie{Name: cookieName, Value: guests[who].CookieValue()})
		}
		res, err := app.Test(req, 5000)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != status || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("expected %d, received %d", status, res.StatusCode)
		}
		var r profileResponse
		if status == 200 {
			if cookies := res.Cookies(); len(cookies) > 0 {
				next, err := command.ParseSession(cookies[0].Value)
				if err != nil {
					t.Fatal(err)
				}
				guests[who] = next
				owner := next.Owner()
				t.Cleanup(func() { _, _ = db.Exec("DELETE FROM analysis_guest WHERE guest_hash=$1", owner[:]) })
			}
			if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
				t.Fatal(err)
			}
		}
		return r
	}
	call(-1, origin, "", "", 401)
	call(0, "https://other.example", "", "", 403)
	call(0, "https://other.example", uuid.NewString(), `{"action":"login","provider":"vk"}`, 403)
	for _, body := range []string{
		`{"action":"logout"}`,
		`{"action":"logout","provider":"vk"}`,
		`{"action":"login","provider":"unknown"}`,
		`{"action":"login","provider":"vk","profile_id":"foreign"}`,
		`{"action":"save","settings":{"preferences":"a","price_categories":["premium","premium"]}}`,
		`{"action":"save","settings":{"preferences":"a","price_categories":["other"]}}`,
		`{"action":"save","settings":{"preferences":"  ","price_categories":[]}}`,
		`{"action":"save","settings":{"preferences":"` + strings.Repeat("ж", 501) + `","price_categories":[]}}`,
	} {
		call(0, origin, uuid.NewString(), body, 400)
	}
	login := `{"action":"login","provider":"vk","settings":{"preferences":"O'Brien","price_categories":["luxury","premium","midrange","affordable"]}}`
	key := uuid.NewString()
	before := guests[0]
	first := call(0, origin, key, login, 200)
	after := guests[0]
	if after == before {
		t.Fatal("login did not rotate cookie")
	}
	guests[0] = before
	call(0, origin, "", "", 401)
	if call(0, origin, key, login, 200).Revision != first.Revision || guests[0] != after {
		t.Fatal("lost login response created another session")
	}
	if first.Provider != "vk" || first.Preferences != "O'Brien" || len(first.Categories) != 4 || first.Revision == "" {
		t.Fatal("wrong stored settings")
	}
	if call(0, origin, key, login, 200).Revision != first.Revision {
		t.Fatal("login not idempotent")
	}
	call(0, origin, key, `{"action":"login","provider":"yandex"}`, 409)
	if call(1, origin, "", "", 200).Preferences != "" {
		t.Fatal("different guest saw profile")
	}
	del := fmt.Sprintf(`{"action":"delete","revision":%q}`, first.Revision)
	call(1, origin, uuid.NewString(), del, 409)
	share := fmt.Sprintf(`{"action":"share","revision":%q}`, first.Revision)
	k := uuid.NewString()
	link := call(0, origin, k, share, 200)
	if len(link.Token) != 43 || link.Expires == nil || time.Until(*link.Expires) < 14*time.Minute || call(0, origin, k, share, 200).Token != link.Token {
		t.Fatal("invalid link")
	}
	if call(0, origin, "", "", 200).Token != "" {
		t.Fatal("read returned token")
	}
	redeem := func(token string) string { return fmt.Sprintf(`{"action":"import","token":%q}`, token) }
	id := guests[0].Owner()
	if _, err = db.Exec("UPDATE analysis_profile SET share_expires=now() WHERE guest_hash=$1", id[:]); err != nil {
		t.Fatal(err)
	}
	call(1, origin, uuid.NewString(), redeem(link.Token), 410)
	expired := call(0, origin, uuid.NewString(), share, 200)
	valid := call(0, origin, uuid.NewString(), share, 200)
	call(2, origin, uuid.NewString(), redeem(expired.Token), 410)
	call(0, origin, uuid.NewString(), fmt.Sprintf(`{"action":"import","revision":%q,"token":%q}`, first.Revision, valid.Token), 410)
	start := make(chan struct{})
	type result struct {
		n   int
		err error
		key string
	}
	done := make(chan result, 2)
	input := command.ProfileChange{Action: "import", Token: valid.Token}
	for _, i := range []int{1, 2} {
		go func() {
			<-start
			k := uuid.NewString()
			_, err := service.Change(ctx, guests[i], k, input)
			done <- result{i, err, k}
		}()
	}
	close(start)
	winner, loser := <-done, <-done
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || loser.err != command.LinkExpired {
		t.Fatalf("non-atomic transfer %v, %v", winner.err, loser.err)
	}
	copy := call(winner.n, origin, winner.key, redeem(valid.Token), 200)
	if copy.Provider != "guest" || copy.Preferences != first.Preferences || copy.Revision == first.Revision {
		t.Fatal("wrong copy")
	}
	call(winner.n, origin, uuid.NewString(), fmt.Sprintf(`{"action":"save","revision":%q,"settings":{"preferences":"other","price_categories":[]}}`, copy.Revision), 200)
	if call(0, origin, "", "", 200).Preferences != first.Preferences {
		t.Fatal("copy modified original")
	}
	link = call(0, origin, uuid.NewString(), share, 200)
	call(0, origin, uuid.NewString(), del, 200)
	call(loser.n, origin, uuid.NewString(), redeem(link.Token), 410)
	if call(0, origin, "", "", 200).Revision != "" {
		t.Fatal("delete failed")
	}

	empty := call(0, origin, uuid.NewString(), `{"action":"login","provider":"vk"}`, 200)
	if guest := call(0, origin, uuid.NewString(), fmt.Sprintf(`{"action":"logout","revision":%q}`, empty.Revision), 200); guest.Provider != "guest" || guest.Revision != "" {
		t.Fatal("logout before editing")
	}
	saved := call(0, origin, uuid.NewString(), login, 200)
	shared := call(0, origin, uuid.NewString(), fmt.Sprintf(`{"action":"share","revision":%q}`, saved.Revision), 200)
	logout := fmt.Sprintf(`{"action":"logout","revision":%q}`, saved.Revision)
	logoutKey := uuid.NewString()
	out := call(0, origin, logoutKey, logout, 200)
	if out.Revision != "" {
		t.Fatal("logout did not change revision")
	}
	for _, response := range []profileResponse{out, call(0, origin, logoutKey, logout, 200), call(0, origin, "", "", 200)} {
		if response.Provider != "guest" || response.Preferences != "" || len(response.Categories) != 0 || response.Revision != out.Revision {
			t.Fatal("profile visible after logout")
		}
	}
	call(loser.n, origin, uuid.NewString(), redeem(shared.Token), 410)
	call(0, origin, uuid.NewString(), fmt.Sprintf(`{"action":"share","revision":%q}`, saved.Revision), 409)
	back := call(0, origin, uuid.NewString(), fmt.Sprintf(`{"action":"login","provider":"vk","revision":%q}`, out.Revision), 200)
	if back.Provider != "vk" || back.Preferences != "" || len(back.Categories) != 0 || back.Revision == saved.Revision {
		t.Fatal("login inherited settings")
	}
	call(0, origin, logoutKey, logout, 409)
	call(0, origin, uuid.NewString(), logout, 409)
}
