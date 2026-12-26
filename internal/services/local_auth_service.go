package services

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"assess/internal/store"

	"golang.org/x/crypto/argon2"
)

const (
	authSaltLength = 16
	authKeyLength  = 32

	argonTime    uint32 = 3
	argonMemory  uint32 = 64 * 1024
	argonThreads uint8  = 2
)

var (
	ErrPasswordAlreadySet = errors.New("password has already been configured")
	ErrPasswordNotSet     = errors.New("password has not been configured")
	ErrInvalidPassword    = errors.New("incorrect password")
)

type AuthService struct {
	store *store.Store
	mu    sync.Mutex
}

func NewAuthService(appStore *store.Store) (*AuthService, error) {
	if appStore == nil {
		return nil, errors.New("application store is required")
	}

	return &AuthService{
		store: appStore,
	}, nil
}

// IsPasswordSet reports whether an initial password has been configured.
func (s *AuthService) IsPasswordSet() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	passwordHash := s.store.GetSchool().Password

	return strings.TrimSpace(passwordHash) != "", nil
}

// SetInitialPassword configures the password during first-time setup.
func (s *AuthService) SetInitialPassword(password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(s.store.GetSchool().Password) != "" {
		return ErrPasswordAlreadySet
	}

	if len(password) < 8 {
		return errors.New("password must contain at least 8 bytes")
	}

	salt := make([]byte, authSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("generate password salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		authKeyLength,
	)

	// Store both the salt and hash in the Password field.
	// The plaintext password is never stored.
	encodedPassword := "argon2id$v=1$" +
		base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(hash)

	if err := s.store.SetSchool(store.SchoolPatch{
		Password: store.String(encodedPassword),
	}); err != nil {
		return fmt.Errorf("save password hash: %w", err)
	}

	return nil
}

// VerifyPassword checks a supplied password against the saved hash.
func (s *AuthService) VerifyPassword(password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	encodedPassword := s.store.GetSchool().Password

	if strings.TrimSpace(encodedPassword) == "" {
		return ErrPasswordNotSet
	}

	parts := strings.Split(encodedPassword, "$")
	if len(parts) != 4 || parts[0] != "argon2id" || parts[1] != "v=1" {
		return errors.New("stored password hash is invalid")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return errors.New("stored password salt is invalid")
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return errors.New("stored password hash is invalid")
	}

	if len(salt) != authSaltLength || len(expectedHash) != authKeyLength {
		return errors.New("stored password hash has an invalid format")
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		authKeyLength,
	)

	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		return ErrInvalidPassword
	}

	return nil
}
