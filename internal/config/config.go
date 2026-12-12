// Package config loads process settings from gogo.json.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const defaultAddr = ":8090"

// Config is the process configuration for one API node.
type Config struct {
	// Addr is the HTTP listen address. JSON field "addr", default ":8090".
	Addr string `json:"addr"`
}

// Load reads a JSON config file. An empty addr is an error.
// A missing addr field uses ":8090".
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return parse(path, data)
}

func parse(path string, data []byte) (Config, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var raw struct {
		Addr *string `json:"addr"`
	}
	if err := dec.Decode(&raw); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if dec.More() {
		return Config{}, fmt.Errorf("%s: extra data after JSON value", path)
	}
	cfg := Config{Addr: defaultAddr}
	if raw.Addr == nil {
		return cfg, nil
	}
	addr := strings.TrimSpace(*raw.Addr)
	if addr == "" {
		return Config{}, fmt.Errorf("%s: addr is empty", path)
	}
	cfg.Addr = addr
	return cfg, nil
}
