package auth

import (
	"os"
	"testing"
)

func TestSaveAndLoadViaKeychain(t *testing.T) {
	UseMockKeychain()
	warned, err := Save("k1", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if warned {
		t.Fatal("mock keychain should not warn")
	}
	k, tok, err := storeLoad()
	if err != nil || k != "k1" || tok != "t1" {
		t.Fatalf("k=%q tok=%q err=%v", k, tok, err)
	}
}

func TestPlaintextFallbackIsReadableAndWarns(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	forceKeychainError = true
	t.Cleanup(func() { forceKeychainError = false })

	warned, err := Save("kf", "tf")
	if err != nil {
		t.Fatal(err)
	}
	if !warned {
		t.Fatal("fallback must warn (never silent)")
	}
	p, _ := credFallbackPath()
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("fallback file missing: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("fallback perms = %o, want 600", info.Mode().Perm())
	}
	// fallback must be readable back so later commands authenticate
	k, tok, err := storeLoad()
	if err != nil || k != "kf" || tok != "tf" {
		t.Fatalf("readback k=%q tok=%q err=%v", k, tok, err)
	}
}
