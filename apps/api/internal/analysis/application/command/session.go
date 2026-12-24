package command

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"regexp"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

type Session [32]byte
type Owner [32]byte

func NewSession() Session {
	var s Session
	rand.Read(s[:])
	return s
}

func ParseSession(value string) (Session, error) {
	var s Session
	if len(value) != base64.RawURLEncoding.EncodedLen(len(s)) {
		return s, ErrSession
	}
	n, err := base64.RawURLEncoding.Strict().Decode(s[:], []byte(value))
	if err != nil || n != len(s) || s == (Session{}) {
		return Session{}, ErrSession
	}
	return s, nil
}

// AnalyticsID is scoped to the guest lifetime and cannot be used as a session
// cookie, a database owner key or an operation ID.
func (s Session) AnalyticsID() [16]byte {
	id := s.Fingerprint([]byte("posostavu/analytics/actor/v1"))
	return [16]byte(id[:16])
}

func (s Session) CookieValue() string { return base64.RawURLEncoding.EncodeToString(s[:]) }
func (s Session) Owner() Owner        { return sha256.Sum256(s[:]) }

// Fingerprints are scoped to this guest. Length prefixes remove ambiguity between fields.
func (s Session) Fingerprint(fields ...[]byte) [32]byte {
	mac := hmac.New(sha256.New, s[:])
	_, _ = mac.Write([]byte("posostavu/command/v1"))
	for _, f := range fields {
		_, _ = mac.Write(binary.BigEndian.AppendUint64(nil, uint64(len(f))))
		_, _ = mac.Write(f)
	}
	return [32]byte(mac.Sum(nil))
}

func (s Session) receiptCipher() (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, s[:], nil, "posostavu/receipt/key/v1", 32)
	if err != nil {
		return nil, err
	}
	c, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(c)
}

var uuid4 = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

func ValidKey(key string) bool { return uuid4.MatchString(key) }

func (l Ledger) Open(ctx context.Context, s Session) (Session, domain.Balance, error) {
	if s != (Session{}) {
		b, err := l.Store.Balance(ctx, s.Owner())
		if !errors.Is(err, ErrSession) {
			return s, b, err
		}
	}
	s = NewSession()
	b, err := l.Store.Create(ctx, s.Owner())
	return s, b, err
}

func (l Ledger) Limits(ctx context.Context, s Session) (domain.Balance, error) {
	if s == (Session{}) {
		return domain.Balance{}, ErrSession
	}
	return l.Store.Balance(ctx, s.Owner())
}
