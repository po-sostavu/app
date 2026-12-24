package command

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

const (
	ProfileConflict Problem = "profile_changed"
	LinkExpired     Problem = "share_unavailable"
	LinkLifetime            = 15 * time.Minute
)

type Settings struct {
	Preferences string
	Categories  []string
}

type SavedProfile struct {
	Settings
	Provider, Revision string
}

type ProfileChange struct {
	Action, Revision, Provider, Token string
	Values                            *Settings
}

type ProfileWrite struct {
	Owner, NextOwner           Owner
	NextFingerprint            [32]byte
	Key                        string
	Action, Revision, Provider string
	Values                     *Settings
	Fingerprint, ShareHash     [32]byte
}

type ProfileReply struct {
	Profile SavedProfile
	Rotated bool
	Session Session
	Token   string
	Expires time.Time
}

type ProfileStore interface {
	ReadProfile(context.Context, Owner) (SavedProfile, error)
	WriteProfile(context.Context, ProfileWrite) (ProfileReply, error)
}

// A provider name by itself never proves ownership. A future adapter can
// resolve a verified identity to the existing owner without changing settings.
type ProfileIdentity interface {
	Resolve(context.Context, Session, string) (Owner, error)
}

type DemoIdentity struct{}

func (DemoIdentity) Resolve(_ context.Context, s Session, provider string) (Owner, error) {
	if s == (Session{}) {
		return Owner{}, ErrSession
	}
	switch provider {
	case "", "vk", "yandex":
		return s.Owner(), nil
	default:
		return Owner{}, domain.ErrProfile
	}
}

type Profiles struct {
	Store    ProfileStore
	Identity ProfileIdentity
}

func (p Profiles) Read(ctx context.Context, s Session) (SavedProfile, error) {
	id, err := p.Identity.Resolve(ctx, s, "")
	if err != nil {
		return SavedProfile{}, err
	}
	return p.Store.ReadProfile(ctx, id)
}

func (p Profiles) Change(ctx context.Context, s Session, key string, change ProfileChange) (ProfileReply, error) {
	var empty ProfileReply
	owner, err := p.Identity.Resolve(ctx, s, change.Provider)
	if err != nil {
		return empty, err
	}
	if !ValidKey(key) {
		return empty, ErrInvalidKey
	}
	if change.Revision != "" && !ValidKey(change.Revision) {
		return empty, domain.ErrProfile
	}
	write := ProfileWrite{Owner: owner, Key: key, Action: change.Action, Revision: change.Revision, Provider: change.Provider}
	if change.Action != "login" && change.Provider != "" || change.Action != "import" && change.Token != "" {
		return empty, domain.ErrProfile
	}
	if change.Values != nil && change.Action != "login" && change.Action != "save" {
		return empty, domain.ErrProfile
	}
	var prefs, prices, share string
	switch change.Action {
	case "login":
		if change.Provider == "" {
			return empty, domain.ErrProfile
		}
	case "save":
		if change.Values == nil {
			return empty, domain.ErrProfile
		}
	case "delete", "share", "logout":
		if change.Revision == "" {
			return empty, domain.ErrProfile
		}
		if change.Action == "share" {
			token := s.Fingerprint([]byte("profile-share/v1"), []byte(key))
			share = base64.RawURLEncoding.EncodeToString(token[:])
			write.ShareHash = sha256.Sum256(token[:])
		}
	case "import":
		token, err := base64.RawURLEncoding.Strict().DecodeString(change.Token)
		if err != nil || len(token) != 32 || len(change.Token) != 43 {
			return empty, LinkExpired
		}
		write.ShareHash = sha256.Sum256(token)
	default:
		return empty, domain.ErrProfile
	}
	if v := change.Values; v != nil {
		if len(v.Categories) > 4 {
			return empty, domain.ErrProfile
		}
		checked, err := domain.NewProfileWithCategories(v.Preferences, v.Categories)
		if err != nil {
			return empty, domain.ErrProfile
		}
		prefs = checked.Preferences
		values := &Settings{Preferences: prefs}
		// The evaluator treats all four choices as unrestricted. Keep explicit checkmarks in the editor.
		for i, yes := range checked.Categories {
			if yes || len(v.Categories) == 4 {
				values.Categories = append(values.Categories, domain.PriceCategory(i+1))
			}
		}
		write.Values = values
		prices = strings.Join(values.Categories, ",")
	}
	fields := [][]byte{[]byte("profile/v1"), []byte(change.Action), []byte(change.Provider), []byte(change.Revision), []byte(prefs), []byte(prices), write.ShareHash[:]}
	write.Fingerprint = s.Fingerprint(fields...)
	var next Session
	switch change.Action {
	case "login", "logout", "delete":
		// A lost Set-Cookie can be retried with the original secret and key.
		// The key alone never grants access to the resulting session.
		next = Session(s.Fingerprint([]byte("session-transition/v1"), []byte(key)))
		write.NextOwner = next.Owner()
		write.NextFingerprint = next.Fingerprint(fields...)
	}
	out, err := p.Store.WriteProfile(ctx, write)
	if err == nil {
		out.Token = share
		if out.Rotated {
			out.Session = next
		}
	}
	return out, err
}
