// Package posthog sends only the application's allowlisted events. Requests
// never wait for the collector, including when its queue is full.
package posthog

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type properties map[string]any
type event struct {
	ID         string     `json:"uuid"`
	Name       string     `json:"event"`
	Actor      string     `json:"distinct_id"`
	Time       time.Time  `json:"timestamp"`
	Properties properties `json:"properties"`
}

type Client struct {
	host, token string
	http        *http.Client
	log         *slog.Logger
	queue       chan event
	dropped     atomic.Uint64
	stop        chan struct{}
	done        chan struct{}
}

func New(host, token string, logger *slog.Logger) *Client {
	host = strings.TrimSuffix(host, "/")
	if token == "" && host == "" {
		return nil
	}
	if (host != "https://us.i.posthog.com" && host != "https://eu.i.posthog.com") || !strings.HasPrefix(token, "phc_") || len(token) < 16 || len(token) > 256 {
		logger.Warn("Analytics disabled", "code", "invalid_analytics_configuration")
		return nil
	}
	// The VPN proxy only accepts OpenAI. Use direct HTTPS for the collector.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.MaxConnsPerHost = 1
	c := &Client{host: host, token: token, log: logger, http: &http.Client{Transport: transport, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, queue: make(chan event, 256), stop: make(chan struct{}), done: make(chan struct{})}
	go c.run()
	c.enqueue("analytics_ready", "posostavu-api", uuid.NewString(), properties{"source": "api"})
	return c
}

func (c *Client) Close() {
	close(c.stop)
	select {
	case <-c.done:
	case <-time.After(4 * time.Second):
	}
	c.http.CloseIdleConnections()
}

func (c *Client) enqueue(name, actor, id string, p properties) {
	p["$process_person_profile"] = false
	p["$geoip_disable"] = true
	p["version"] = tracking.Version
	select {
	case c.queue <- event{ID: id, Name: name, Actor: actor, Time: time.Now().UTC(), Properties: p}:
	default:
		c.dropped.Add(1)
	}
}

func (c *Client) Capture(actor [16]byte, action tracking.Interaction) {
	if !action.Valid() || actor == [16]byte{} {
		return
	}
	p := properties{"source": "pwa", "platform": action.Platform}
	switch action.Kind {
	case "compared", "store_opened":
		p["position"] = action.Position
	case "alternatives_viewed":
		p["count"] = *action.Count
	case "result_viewed":
		p["partial"] = *action.Partial
	case "request_failed":
		p["reason"] = action.Reason
	case "feedback_submitted":
		p["nps"] = *action.NPS
		p["csat"] = action.CSAT
		p["ces"] = action.CES
	}
	c.enqueue(action.Kind, hex.EncodeToString(actor[:]), action.EventID, p)
}

var operations = [...]string{"", "check", "recalculation", "trial_pack"}
var outcomes = [...]string{"", "success", "invalid_input", "unreadable", "limit_reached", "busy", "provider_unavailable", "refused", "invalid_output", "timeout", "database_unavailable", "unknown"}
var stages = [...]string{"", "ocr", "common", "personal"}

func (c *Client) Observe(_ context.Context, e tracking.Event) {
	if e.Actor == [16]byte{} || e.Operation < tracking.Check || e.Operation > tracking.Activate {
		return
	}
	op := operations[e.Operation]
	p := properties{"source": "api", "operation": op, "execution": hex.EncodeToString(e.Ref[:])}
	var name string
	switch d := e.Detail.(type) {
	case tracking.Started:
		name = op + "_started"
	case tracking.Finished:
		if d.Outcome < tracking.Success || d.Outcome > tracking.UnknownOutcome {
			return
		}
		p["outcome"] = outcomes[d.Outcome]
		name = op + "_failed"
		if d.Outcome == tracking.Success {
			name = op + "_completed"
		}
	case tracking.Activated:
		name = "trial_pack_activated"
		p["checks"] = d.Checks
	case tracking.Debit:
		name = "check_debited"
		p["from_pack"] = d.Demo
	case tracking.Cache:
		name = "analysis_cache"
		p["hit"] = d.Hit
	case tracking.Resources:
		if d.Stage < tracking.OCR || d.Stage > tracking.Personal || d.Outcome < tracking.Success || d.Outcome > tracking.UnknownOutcome {
			return
		}
		name = "provider_call"
		p["stage"] = stages[d.Stage]
		p["outcome"] = outcomes[d.Outcome]
		p["duration_ms"] = d.Milliseconds
		p["tokens_known"] = d.TokensKnown
		if d.TokensKnown {
			p["input_tokens"] = d.InputTokens
			p["cached_input_tokens"] = d.CachedInputTokens
			p["output_tokens"] = d.OutputTokens
		}
	default:
		return
	}
	c.enqueue(name, hex.EncodeToString(e.Actor[:]), uuid.NewString(), p)
}

func (c *Client) run() {
	defer close(c.done)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	batch := make([]event, 0, 32)
	flush := func() {
		if n := c.dropped.Swap(0); n != 0 {
			c.log.Warn("Analytics queue full", "dropped", n)
		}
		if len(batch) == 0 {
			return
		}
		if !c.send(batch) {
			c.log.Warn("Analytics batch unavailable", "count", len(batch))
		}
		clear(batch)
		batch = batch[:0]
	}
	for {
		select {
		case e := <-c.queue:
			batch = append(batch, e)
			if len(batch) == cap(batch) {
				flush()
			}
		case <-tick.C:
			flush()
		case <-c.stop:
			for len(c.queue) > 0 {
				batch = append(batch, <-c.queue)
			}
			flush()
			return
		}
	}
}

func (c *Client) send(batch []event) bool {
	data, err := json.Marshal(struct {
		Key   string  `json:"api_key"`
		Batch []event `json:"batch"`
	}{c.token, batch})
	if err != nil {
		return false
	}
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, c.host+"/batch/", bytes.NewReader(data))
		if err != nil {
			return false
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := c.http.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
			_ = res.Body.Close()
			if res.StatusCode >= 200 && res.StatusCode < 300 {
				return true
			}
			if res.StatusCode < 500 {
				return false
			}
		}
		if attempt == 0 {
			time.Sleep(250 * time.Millisecond)
		}
	}
	return false
}
