package auth

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Broco98/trello-cli/internal/config"
	"github.com/zalando/go-keyring"
)

const service = "trello-cli"

// forceKeychainError lets tests exercise the plaintext fallback path.
var forceKeychainError bool

// UseMockKeychain switches go-keyring to its in-memory mock (tests only).
func UseMockKeychain() { keyring.MockInit() }

// Save stores creds in the keychain; on failure it writes a chmod-600 plaintext
// file and returns warned=true so callers surface the downgrade (never silent).
func Save(key, token string) (warned bool, err error) {
	if !forceKeychainError {
		if e1 := keyring.Set(service, "api_key", key); e1 == nil {
			if e2 := keyring.Set(service, "token", token); e2 == nil {
				return false, nil
			}
		}
	}
	p, perr := credFallbackPath()
	if perr != nil {
		return false, perr
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	content := "TRELLO_API_KEY=" + key + "\nTRELLO_TOKEN=" + token + "\n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		return false, err
	}
	return true, nil
}

func storeLoad() (key, token string, err error) {
	if !forceKeychainError {
		k, e1 := keyring.Get(service, "api_key")
		if e1 == nil {
			t, e2 := keyring.Get(service, "token")
			if e2 == nil {
				return k, t, nil
			}
		}
	}
	return loadFallback()
}

func storeDelete() error {
	_ = keyring.Delete(service, "api_key")
	_ = keyring.Delete(service, "token")
	if p, err := credFallbackPath(); err == nil {
		_ = os.Remove(p)
	}
	return nil
}

func Delete() error { return storeDelete() }

func credFallbackPath() (string, error) {
	cp, err := config.Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(cp), "credentials"), nil
}

func loadFallback() (key, token string, err error) {
	p, err := credFallbackPath()
	if err != nil {
		return "", "", err
	}
	f, err := os.Open(p)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if k, ok := strings.CutPrefix(line, "TRELLO_API_KEY="); ok {
			key = k
		}
		if t, ok := strings.CutPrefix(line, "TRELLO_TOKEN="); ok {
			token = t
		}
	}
	if key == "" || token == "" {
		return "", "", errors.New("incomplete fallback credentials")
	}
	return key, token, nil
}
