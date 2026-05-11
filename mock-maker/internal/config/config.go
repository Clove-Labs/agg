// Package config loads mock-maker configuration from environment variables.
//
// The skeleton (#5) wires up env-var resolution; later issues fill in semantic
// validation (#6 parses the curves file, #7 uses the operator key for signing,
// #8 uses the state file). Defaults and env-var names are authoritative — they
// appear verbatim in `docs/MAKER_SPEC.md` and the issue acceptance criteria.
package config

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	envHTTPAddr        = "MOCK_MAKER_HTTP_ADDR"
	envOperatorKey     = "MOCK_MAKER_OPERATOR_PRIVATE_KEY"
	envRfqSettlement   = "MOCK_MAKER_RFQ_SETTLEMENT_ADDR"
	envChainID         = "MOCK_MAKER_CHAIN_ID"
	envCurvesFile      = "MOCK_MAKER_CURVES_FILE"
	envAPIKey          = "MOCK_MAKER_API_KEY"
	envAPISecret       = "MOCK_MAKER_API_SECRET"
	envStateFile       = "MOCK_MAKER_STATE_FILE"

	defaultHTTPAddr  = ":8081"
	defaultStateFile = "./mock-maker-state.json"
)

// Config is the parsed, validated runtime configuration. All fields are
// populated by Load — there is no lazy resolution.
type Config struct {
	HTTPAddr          string
	ChainID           uint64
	RfqSettlementAddr common.Address
	OperatorKey       *ecdsa.PrivateKey
	OperatorAddress   common.Address
	CurvesFile        string
	APIKey            string
	APISecret         string
	StateFile         string
}

// Load reads every required env var, decodes the operator key, and verifies
// the curves file exists. It returns an error listing every missing/invalid
// var rather than failing on the first one — operators get one shot to fix
// their environment instead of N restart cycles.
func Load() (*Config, error) {
	var errs []string
	cfg := &Config{
		HTTPAddr:   getEnvDefault(envHTTPAddr, defaultHTTPAddr),
		CurvesFile: os.Getenv(envCurvesFile),
		APIKey:     os.Getenv(envAPIKey),
		APISecret:  os.Getenv(envAPISecret),
		StateFile:  getEnvDefault(envStateFile, defaultStateFile),
	}

	chainIDStr := os.Getenv(envChainID)
	if chainIDStr == "" {
		errs = append(errs, fmt.Sprintf("%s is required", envChainID))
	} else {
		v, err := strconv.ParseUint(chainIDStr, 10, 64)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", envChainID, err))
		} else {
			cfg.ChainID = v
		}
	}

	settlementStr := os.Getenv(envRfqSettlement)
	switch {
	case settlementStr == "":
		errs = append(errs, fmt.Sprintf("%s is required", envRfqSettlement))
	case !common.IsHexAddress(settlementStr):
		errs = append(errs, fmt.Sprintf("%s: not a valid 0x-prefixed address", envRfqSettlement))
	default:
		cfg.RfqSettlementAddr = common.HexToAddress(settlementStr)
	}

	keyStr := strings.TrimPrefix(os.Getenv(envOperatorKey), "0x")
	if keyStr == "" {
		errs = append(errs, fmt.Sprintf("%s is required", envOperatorKey))
	} else if key, err := crypto.HexToECDSA(keyStr); err != nil {
		errs = append(errs, fmt.Sprintf("%s: %v", envOperatorKey, err))
	} else {
		cfg.OperatorKey = key
		cfg.OperatorAddress = crypto.PubkeyToAddress(key.PublicKey)
	}

	if cfg.CurvesFile == "" {
		errs = append(errs, fmt.Sprintf("%s is required", envCurvesFile))
	} else if _, err := os.Stat(cfg.CurvesFile); err != nil {
		errs = append(errs, fmt.Sprintf("%s: %v", envCurvesFile, err))
	}

	if cfg.APIKey == "" {
		errs = append(errs, fmt.Sprintf("%s is required", envAPIKey))
	}
	if cfg.APISecret == "" {
		errs = append(errs, fmt.Sprintf("%s is required", envAPISecret))
	}

	if len(errs) > 0 {
		return nil, errors.New("config: " + strings.Join(errs, "; "))
	}
	return cfg, nil
}

// Redacted returns a logger-safe view: secrets replaced with their length.
// The operator key never leaves the process.
func (c *Config) Redacted() map[string]any {
	return map[string]any{
		"httpAddr":          c.HTTPAddr,
		"chainId":           c.ChainID,
		"rfqSettlementAddr": c.RfqSettlementAddr.Hex(),
		"operatorAddress":   c.OperatorAddress.Hex(),
		"curvesFile":        c.CurvesFile,
		"stateFile":         c.StateFile,
		"apiKeyLen":         len(c.APIKey),
		"apiSecretLen":      len(c.APISecret),
	}
}

func getEnvDefault(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
