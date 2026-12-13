package storage

import (
	"strings"
	"sync"
)

// CredentialKind identifies one of the 5 API key slots matching v0.1.15 ProviderCredentialKind.
type CredentialKind string

const (
	CredLLM       CredentialKind = "llm"
	CredTavily    CredentialKind = "tavily"
	CredBocha     CredentialKind = "bocha"
	CredExa       CredentialKind = "exa"
	CredAnySearch CredentialKind = "anysearch"
)

var AllCredentialKinds = []CredentialKind{
	CredLLM,
	CredTavily,
	CredBocha,
	CredExa,
	CredAnySearch,
}

func (k CredentialKind) dbKey() string {
	return "provider_credential_" + string(k) + "_api_key"
}

func (k CredentialKind) validationStateDBKey() string {
	return "provider_credential_" + string(k) + "_validation_state"
}

type ValidationState string

const (
	ValidationUnknown ValidationState = "unknown"
	ValidationValid   ValidationState = "valid"
	ValidationInvalid ValidationState = "invalid"
)

// CredentialStore persists API keys in the local 0600-permissioned SQLite app_settings table
// (1:1 parity with v0.1.15 DatabaseProviderCredentialStore) with an O(1) in-memory read cache,
// eliminating both macOS Keychain prompts/re-entrant main-thread deadlocks and per-frame SQLite reads.
// All provider_credential_* entries are strictly excluded from backup ZIP exports.
type CredentialStore struct {
	repo   *Repository
	mu     sync.Mutex
	loaded map[CredentialKind]bool
	mem    map[CredentialKind]string
}

// NewCredentialStore constructs a local SQLite-backed credential store (with in-memory fallback when repo is nil).
// The second parameter is retained for signature compatibility and no longer accesses macOS Keychain.
func NewCredentialStore(repo *Repository, _ bool) *CredentialStore {
	return &CredentialStore{
		repo:   repo,
		loaded: make(map[CredentialKind]bool),
		mem:    make(map[CredentialKind]string),
	}
}

func (s *CredentialStore) Read(kind CredentialKind) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.loaded[kind] {
		return s.mem[kind], nil
	}
	if s.repo != nil {
		var trimmed string
		if val, ok, err := s.repo.GetSetting(kind.dbKey()); err == nil && ok {
			trimmed = strings.TrimSpace(val)
		}
		s.mem[kind] = trimmed
		s.loaded[kind] = true
		return trimmed, nil
	}
	return s.mem[kind], nil
}

func (s *CredentialStore) Save(kind CredentialKind, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return s.Delete(kind)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.mem[kind] = trimmed
	s.loaded[kind] = true
	if s.repo != nil {
		return s.repo.SetSetting(kind.dbKey(), trimmed)
	}
	return nil
}

func (s *CredentialStore) Delete(kind CredentialKind) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.mem, kind)
	s.loaded[kind] = true
	if s.repo != nil {
		_ = s.repo.DeleteSetting(kind.dbKey())
		_ = s.repo.DeleteSetting(kind.validationStateDBKey())
	}
	return nil
}

func (s *CredentialStore) ReadValidationState(kind CredentialKind) ValidationState {
	if s.repo == nil {
		return ValidationUnknown
	}
	val, ok, err := s.repo.GetSetting(kind.validationStateDBKey())
	if err != nil || !ok {
		return ValidationUnknown
	}
	switch ValidationState(val) {
	case ValidationValid, ValidationInvalid:
		return ValidationState(val)
	default:
		return ValidationUnknown
	}
}

func (s *CredentialStore) SaveValidationState(kind CredentialKind, state ValidationState) error {
	if s.repo == nil {
		return nil
	}
	return s.repo.SetSetting(kind.validationStateDBKey(), string(state))
}
