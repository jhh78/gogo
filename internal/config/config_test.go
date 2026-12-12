package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAddr(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gogo.json")
	if err := os.WriteFile(path, []byte(`{"addr":":9090"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9090" {
		t.Fatalf("addr = %q", cfg.Addr)
	}
}

func TestParseOmittedAddr(t *testing.T) {
	cfg, err := parse("gogo.json", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8090" {
		t.Fatalf("addr = %q", cfg.Addr)
	}
}

func TestParseEmptyAddr(t *testing.T) {
	_, err := parse("gogo.json", []byte(`{"addr":"   "}`))
	if err == nil {
		t.Fatal("expected error for empty addr")
	}
}

func TestParseUnknownField(t *testing.T) {
	_, err := parse("gogo.json", []byte(`{"addr":":9090","nope":1}`))
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
