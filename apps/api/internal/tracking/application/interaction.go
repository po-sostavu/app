package tracking

import (
	"github.com/google/uuid"
)

// Interaction is the complete allowlist for the public UI endpoint. There are
// no URLs, free-form properties, session identifiers or billing outcomes.
type Interaction struct {
	Version  int    `json:"version"`
	Source   string `json:"source"`
	Platform string `json:"platform"`
	EventID  string `json:"eventId"`
	Kind     string `json:"kind"`
	Count    *int   `json:"count"`
	Position int    `json:"position"`
	Reason   string `json:"reason"`
	NPS      *int   `json:"nps"`
	CSAT     int    `json:"csat"`
	CES      int    `json:"ces"`
	Partial  *bool  `json:"partial"`
}

type InteractionPort interface {
	Capture([16]byte, Interaction)
}

func (e Interaction) Valid() bool {
	id, err := uuid.Parse(e.EventID)
	if err != nil || id.Version() != 4 || id.Variant() != uuid.RFC4122 || id.String() != e.EventID ||
		e.Version != Version || e.Source != "pwa" || (e.Platform != "web" && e.Platform != "standalone") {
		return false
	}
	switch e.Kind {
	case "app_opened", "login_succeeded", "profile_saved", "profile_deleted", "photo_selected", "photo_submitted", "limits_opened", "trial_pack_requested":
	case "result_viewed":
		if e.Partial == nil {
			return false
		}
		e.Partial = nil
	case "alternatives_viewed":
		if e.Count == nil || *e.Count < 0 || *e.Count > 3 {
			return false
		}
		e.Count = nil
	case "compared", "store_opened":
		if e.Position < 1 || e.Position > 3 {
			return false
		}
		e.Position = 0
	case "request_failed":
		switch e.Reason {
		case "offline", "timeout", "invalid_file", "response":
		default:
			return false
		}
		e.Reason = ""
	case "feedback_submitted":
		if e.NPS == nil || *e.NPS < 0 || *e.NPS > 10 || e.CSAT < 1 || e.CSAT > 5 || e.CES < 1 || e.CES > 5 {
			return false
		}
		e.NPS = nil
		e.CSAT, e.CES = 0, 0
	default:
		return false
	}
	return e.Count == nil && e.Position == 0 && e.Reason == "" && e.NPS == nil && e.CES == 0 && e.CSAT == 0 && e.Partial == nil
}
