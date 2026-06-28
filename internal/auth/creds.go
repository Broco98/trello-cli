package auth

import (
	"os"

	"github.com/Broco98/trello-cli/internal/output"
)

type Creds struct {
	Key, Token, Source string
}

// Resolve picks key and token using precedence flag > env > stored (per value).
func Resolve(flagKey, flagToken string) (Creds, error) {
	key, keySrc := flagKey, "flag"
	token, tokSrc := flagToken, "flag"

	if key == "" {
		if v := os.Getenv("TRELLO_API_KEY"); v != "" {
			key, keySrc = v, "env"
		}
	}
	if token == "" {
		if v := os.Getenv("TRELLO_TOKEN"); v != "" {
			token, tokSrc = v, "env"
		}
	}
	if key == "" || token == "" {
		if k, t, err := storeLoad(); err == nil {
			if key == "" {
				key, keySrc = k, "keychain"
			}
			if token == "" {
				token, tokSrc = t, "keychain"
			}
		}
	}
	if key == "" || token == "" {
		return Creds{}, output.NewError(output.ExitAuth, "no credentials found; run `trello auth login` or set TRELLO_API_KEY and TRELLO_TOKEN")
	}
	src := tokSrc
	if keySrc != tokSrc {
		src = keySrc + "+" + tokSrc
	}
	return Creds{Key: key, Token: token, Source: src}, nil
}
