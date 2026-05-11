// Package config loads aggregator configuration from environment variables
// and the JSON config files in BACKEND_CONFIG_DIR. The skeleton (#9) parses
// every required file and resolves the env-var-named secrets each source
// declares; the HTTP source implementation lives in #10.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	envHTTPAddr  = "BACKEND_HTTP_ADDR"
	envConfigDir = "BACKEND_CONFIG_DIR"
	envChainID   = "BACKEND_CHAIN_ID"

	defaultHTTPAddr  = ":8080"
	defaultConfigDir = "./config"
	defaultChainID   = uint64(146) // Sonic mainnet
)

// Config bundles environment and on-disk configuration. Construction is
// all-or-nothing: any missing required input fails Load before the server
// boots.
type Config struct {
	HTTPAddr  string
	ConfigDir string
	ChainID   uint64

	Tokens    []TokenConfig
	Sources   []SourceConfig
	Contracts map[string]ContractAddresses // keyed by chain id (string, matches JSON)
}

// TokenConfig mirrors one entry in config/tokens.json. Consumed by the
// frontend (decimals, logos) and the backend (validation + logging).
type TokenConfig struct {
	Symbol   string `json:"symbol"`
	Address  string `json:"address"`
	Decimals uint8  `json:"decimals"`
	LogoURI  string `json:"logoUri,omitempty"`
}

// SourceConfig mirrors one entry in config/sources.json plus the resolved
// API key + secret from the named env vars. The interface implementation in
// #10 turns this into a `Source`.
type SourceConfig struct {
	Name         string   `json:"name"`
	BaseURL      string   `json:"baseUrl"`
	MarketIDs    []string `json:"marketIds"`
	APIKeyEnv    string   `json:"apiKeyEnv"`
	APISecretEnv string   `json:"apiSecretEnv"`

	// HealthCheckPath is the source's liveness endpoint, appended to BaseURL
	// by the /readyz probe in internal/registry. The production CLOB exposes
	// `/health`; the mock-maker historically used `/healthz` (k8s
	// convention). Leave empty to fall back to the legacy `/healthz`.
	HealthCheckPath string `json:"healthCheckPath,omitempty"`

	// Populated after env-var resolution. Never marshalled back out — these
	// are read-only after Load returns.
	APIKey    string `json:"-"`
	APISecret string `json:"-"`
}

// HealthPath returns the configured probe path or the legacy default.
func (s SourceConfig) HealthPath() string {
	if s.HealthCheckPath == "" {
		return "/healthz"
	}
	return s.HealthCheckPath
}

// ContractAddresses mirrors one chain id's worth of config/contracts.json.
// Extra fields (e.g. `comment`) are dropped silently — the file is
// hand-edited and intentionally tolerates explanatory keys.
type ContractAddresses struct {
	RfqSettlement string `json:"rfqSettlement"`
	AccountLedger string `json:"accountLedger"`
	Vault         string `json:"vault"`
}

// Load reads env vars and the three JSON files under BACKEND_CONFIG_DIR.
// Returns one error aggregating every problem instead of failing on the
// first one — operators get one shot to fix their environment.
func Load() (*Config, error) {
	var errs []string

	cfg := &Config{
		HTTPAddr:  getEnvDefault(envHTTPAddr, defaultHTTPAddr),
		ConfigDir: getEnvDefault(envConfigDir, defaultConfigDir),
		ChainID:   defaultChainID,
	}

	if chainStr := os.Getenv(envChainID); chainStr != "" {
		if v, err := strconv.ParseUint(chainStr, 10, 64); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", envChainID, err))
		} else {
			cfg.ChainID = v
		}
	}

	dir, err := filepath.Abs(cfg.ConfigDir)
	if err != nil {
		errs = append(errs, fmt.Sprintf("%s: %v", envConfigDir, err))
	} else {
		cfg.ConfigDir = dir
	}

	if len(errs) == 0 {
		// File reads — only attempted once env parsing is clean.
		if err := readJSON(filepath.Join(cfg.ConfigDir, "tokens.json"), &cfg.Tokens); err != nil {
			errs = append(errs, err.Error())
		}
		if err := readJSON(filepath.Join(cfg.ConfigDir, "sources.json"), &cfg.Sources); err != nil {
			errs = append(errs, err.Error())
		}
		if err := readJSON(filepath.Join(cfg.ConfigDir, "contracts.json"), &cfg.Contracts); err != nil {
			errs = append(errs, err.Error())
		}
	}

	if len(errs) == 0 {
		errs = append(errs, validateAndResolveSources(cfg.Sources)...)
	}

	if len(errs) > 0 {
		return nil, errors.New("config: " + strings.Join(errs, "; "))
	}
	return cfg, nil
}

// ContractsForChain returns the addresses for the configured chain id, or a
// zero value if none are present. The boolean flags whether the lookup hit.
func (c *Config) ContractsForChain() (ContractAddresses, bool) {
	chainKey := strconv.FormatUint(c.ChainID, 10)
	addrs, ok := c.Contracts[chainKey]
	return addrs, ok
}

// Redacted returns a logger-safe view: secrets replaced with their length.
func (c *Config) Redacted() map[string]any {
	srcs := make([]map[string]any, 0, len(c.Sources))
	for _, s := range c.Sources {
		srcs = append(srcs, map[string]any{
			"name":         s.Name,
			"baseUrl":      s.BaseURL,
			"marketIds":    s.MarketIDs,
			"apiKeyEnv":    s.APIKeyEnv,
			"apiSecretEnv": s.APISecretEnv,
			"apiKeyLen":    len(s.APIKey),
			"apiSecretLen": len(s.APISecret),
		})
	}
	return map[string]any{
		"httpAddr":  c.HTTPAddr,
		"configDir": c.ConfigDir,
		"chainId":   c.ChainID,
		"tokens":    len(c.Tokens),
		"sources":   srcs,
		"contracts": len(c.Contracts),
	}
}

func validateAndResolveSources(sources []SourceConfig) []string {
	var errs []string
	seen := map[string]struct{}{}

	for i := range sources {
		s := &sources[i]
		if s.Name == "" {
			errs = append(errs, fmt.Sprintf("sources[%d]: name is required", i))
		} else if _, dup := seen[s.Name]; dup {
			errs = append(errs, fmt.Sprintf("sources[%d]: duplicate name %q", i, s.Name))
		} else {
			seen[s.Name] = struct{}{}
		}
		if s.BaseURL == "" {
			errs = append(errs, fmt.Sprintf("sources[%s]: baseUrl is required", s.Name))
		}
		if len(s.MarketIDs) == 0 {
			errs = append(errs, fmt.Sprintf("sources[%s]: marketIds must not be empty", s.Name))
		}
		if s.APIKeyEnv == "" {
			errs = append(errs, fmt.Sprintf("sources[%s]: apiKeyEnv is required", s.Name))
		} else {
			s.APIKey = os.Getenv(s.APIKeyEnv)
			if s.APIKey == "" {
				errs = append(errs, fmt.Sprintf("sources[%s]: env %s is empty", s.Name, s.APIKeyEnv))
			}
		}
		if s.APISecretEnv == "" {
			errs = append(errs, fmt.Sprintf("sources[%s]: apiSecretEnv is required", s.Name))
		} else {
			s.APISecret = os.Getenv(s.APISecretEnv)
			if s.APISecret == "" {
				errs = append(errs, fmt.Sprintf("sources[%s]: env %s is empty", s.Name, s.APISecretEnv))
			}
		}
	}
	return errs
}

func readJSON(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}

func getEnvDefault(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
