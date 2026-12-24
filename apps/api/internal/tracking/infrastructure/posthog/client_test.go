package posthog

import (
	"context"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

func TestAnonymousBatchRetriesWithSameEventID(t *testing.T) {
	var first string
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		b, err := io.ReadAll(r.Body)
		if err != nil || r.Method != "POST" || r.URL.Path != "/batch/" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected request")
		}
		if calls == 1 {
			first = string(b)
			w.WriteHeader(503)
			return
		}
		if first != string(b) {
			t.Error("event identifiers or timestamps changed")
		}
		w.WriteHeader(200)
	}))
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if New("https://untrusted.invalid", "phc_test_only_000", logger) != nil {
		t.Fatal("untrusted destination")
	}
	c := &Client{host: srv.URL, token: "test_only", http: srv.Client(), queue: make(chan event, 4)}
	actor := [16]byte{1}
	nps := 0
	answers := tracking.Interaction{Source: "pwa", Platform: "standalone", Version: 1, EventID: "45c9c818-3fe8-478e-9243-a8fad51355af", Kind: "feedback_submitted", NPS: &nps, CSAT: 5, CES: 4}
	c.Capture(actor, answers)
	answers.CES = 6
	c.Capture(actor, answers)
	answers.Kind = "check_completed"
	c.Capture(actor, answers)
	ctx := tracking.StartFor(context.Background(), c, tracking.Check, actor)
	tracking.Record(ctx, tracking.Finished{Outcome: tracking.Success})
	if len(c.queue) != 2 {
		t.Fatal("invalid score or spoofed server event captured")
	}
	batch := []event{<-c.queue, <-c.queue}
	if !c.send(batch) {
		t.Fatal("retry failed")
	}
	srv.Close()
	var dto struct {
		Batch []event `json:"batch"`
	}
	if calls != 2 || json.Unmarshal([]byte(first), &dto) != nil || len(dto.Batch) != 2 {
		t.Fatal("bad batch")
	}
	a, b := dto.Batch[0], dto.Batch[1]
	if a.Actor == "" || a.Actor != b.Actor || a.ID == b.ID || a.Name != "feedback_submitted" || b.Name != "check_completed" || a.Properties["nps"] != float64(0) || a.Properties["$process_person_profile"] != false || a.Properties["$geoip_disable"] != true || strings.Contains(first, "preferences") {
		t.Fatal("incorrect anonymous envelope")
	}
}
