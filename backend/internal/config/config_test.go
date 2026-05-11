package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfigDir lays out a minimal config dir with the three required files.
// Returns the absolute path.
func writeConfigDir(t *testing.T, tokens, sources, contracts string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"tokens.json":    tokens,
		"sources.json":   sources,
		"contracts.json": contracts,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestLoad_HappyPath(t *testing.T) {
	dir := writeConfigDir(t,
		`[{"symbol":"USDC","address":"0x1","decimals":6}]`,
		`[{"name":"mock","baseUrl":"http://localhost:8081","marketIds":["MOCK-USDC"],"apiKeyEnv":"MOCK_API_KEY","apiSecretEnv":"MOCK_API_SECRET"}]`,
		`{"146":{"rfqSettlement":"0x1","accountLedger":"0x2","vault":"0x3"}}`,
	)
	t.Setenv("BACKEND_CONFIG_DIR", dir)
	t.Setenv("MOCK_API_KEY", "k")
	t.Setenv("MOCK_API_SECRET", "s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ChainID != 146 {
		t.Errorf("default chain id: got %d want 146", cfg.ChainID)
	}
	if len(cfg.Sources) != 1 || cfg.Sources[0].APIKey != "k" || cfg.Sources[0].APISecret != "s" {
		t.Errorf("source not resolved: %+v", cfg.Sources)
	}
	addrs, ok := cfg.ContractsForChain()
	if !ok || addrs.RfqSettlement != "0x1" {
		t.Errorf("contracts lookup: %+v ok=%v", addrs, ok)
	}
}

func TestLoad_MissingSecretEnv(t *testing.T) {
	dir := writeConfigDir(t,
		`[]`,
		`[{"name":"mock","baseUrl":"http://x","marketIds":["X"],"apiKeyEnv":"K","apiSecretEnv":"S"}]`,
		`{}`,
	)
	t.Setenv("BACKEND_CONFIG_DIR", dir)
	// neither K nor S set
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing secret env")
	}
	if !strings.Contains(err.Error(), "env K is empty") || !strings.Contains(err.Error(), "env S is empty") {
		t.Errorf("error should call out both missing vars: %v", err)
	}
}

func TestLoad_DuplicateSourceName(t *testing.T) {
	dir := writeConfigDir(t,
		`[]`,
		`[
		  {"name":"a","baseUrl":"http://x","marketIds":["X"],"apiKeyEnv":"K","apiSecretEnv":"S"},
		  {"name":"a","baseUrl":"http://y","marketIds":["Y"],"apiKeyEnv":"K","apiSecretEnv":"S"}
		]`,
		`{}`,
	)
	t.Setenv("BACKEND_CONFIG_DIR", dir)
	t.Setenv("K", "k")
	t.Setenv("S", "s")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "duplicate name") {
		t.Errorf("expected duplicate-name error, got %v", err)
	}
}

func TestLoad_ContractsTolerateUnknownFields(t *testing.T) {
	dir := writeConfigDir(t,
		`[]`,
		`[]`,
		// `comment` is intentionally allowed in contracts.json.
		`{"146":{"rfqSettlement":"0x1","accountLedger":"0x2","vault":"0x3","comment":"mainnet"}}`,
	)
	t.Setenv("BACKEND_CONFIG_DIR", dir)
	if _, err := Load(); err != nil {
		t.Fatalf("contracts.json comment field should be ignored: %v", err)
	}
}
