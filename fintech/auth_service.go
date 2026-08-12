package fintech

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSession     = errors.New("invalid session")
)

type CaptchaVerifier interface {
	VerifyCaptcha(context.Context, string, string) error
}

type user struct {
	ID           string
	Email        string
	PasswordHash [32]byte
	Salt         [16]byte
}

type session struct {
	UserID    string
	ExpiresAt time.Time
}

type Service struct {
	mu            sync.Mutex
	usersByEmail  map[string]user
	sessions      map[string]session
	payments      map[string]PaymentEvent
	notifications []Notification
	verify        CaptchaVerifier
	now           func() time.Time
}

func NewService(verify CaptchaVerifier, now func() time.Time) *Service {
	return &Service{
		usersByEmail: make(map[string]user), sessions: make(map[string]session),
		payments: make(map[string]PaymentEvent), verify: verify, now: now,
	}
}

func (s *Service) Signup(ctx context.Context, email, password, captchaToken, ip string) (string, error) {
	if err := s.verify.VerifyCaptcha(ctx, captchaToken, ip); err != nil {
		return "", err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(password) < 12 {
		return "", errors.New("email and a 12-character password are required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.usersByEmail[email]; exists {
		return "", errors.New("account already exists")
	}

	u := user{ID: randomID(), Email: email}
	if _, err := rand.Read(u.Salt[:]); err != nil {
		return "", err
	}
	u.PasswordHash = passwordDigest(password, u.Salt)
	s.usersByEmail[email] = u
	return u.ID, nil
}

func (s *Service) Login(email, password string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.usersByEmail[strings.ToLower(strings.TrimSpace(email))]
	digest := passwordDigest(password, u.Salt)
	if !ok || subtle.ConstantTimeCompare(digest[:], u.PasswordHash[:]) != 1 {
		return "", ErrInvalidCredentials
	}
	id := randomID()
	s.sessions[id] = session{UserID: u.ID, ExpiresAt: s.now().Add(30 * time.Minute)}
	return id, nil
}

func (s *Service) UserForSession(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.sessions[id]
	if !ok || !current.ExpiresAt.After(s.now()) {
		delete(s.sessions, id)
		return "", ErrInvalidSession
	}
	return current.UserID, nil
}

func passwordDigest(password string, salt [16]byte) [32]byte {
	return sha256.Sum256(append(salt[:], []byte(password)...))
}

func randomID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(value[:])
}
