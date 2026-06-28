package config

import "testing"

func TestSaveThenLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := Save(Config{DefaultBoard: "board123"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultBoard != "board123" {
		t.Fatalf("DefaultBoard = %q, want board123", got.DefaultBoard)
	}
}

func TestLoadMissingFileIsZero(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	got, err := Load()
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if got.DefaultBoard != "" {
		t.Fatalf("want zero config, got %+v", got)
	}
}
