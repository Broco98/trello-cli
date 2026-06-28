package ioutil

import (
	"io"
	"strings"
)

// ReadSecret reads a secret from r and trims surrounding whitespace.
func ReadSecret(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
