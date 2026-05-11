// Package sourcehttp is the HTTP implementation of the Source interface.
// Authenticates against the CLOVE-style X-API-Key + X-Signature scheme:
//
//	X-Signature = hex(hmac_sha256(sha256(plaintextSecret), payload))
//	payload     = timestamp_ms + METHOD + path + body
//
// The same scheme the mock-maker verifies (see mock-maker/internal/auth).
package sourcehttp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"
)

// signRequest mutates h with the three CLOVE auth headers for `method`/`path`
// over `body`. `now` is injected so tests freeze the timestamp.
func signRequest(h http.Header, apiKey string, secretHash []byte, method, path string, body []byte, now func() time.Time) {
	ts := strconv.FormatInt(now().UnixMilli(), 10)
	payload := ts + method + path + string(body)
	mac := hmac.New(sha256.New, secretHash)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))

	h.Set("X-API-Key", apiKey)
	h.Set("X-Timestamp", ts)
	h.Set("X-Signature", sig)
}

// sha256Bytes returns sha256 of the input as a 32-byte slice. Used to derive
// the HMAC key from the plaintext secret.
func sha256Bytes(in string) []byte {
	h := sha256.Sum256([]byte(in))
	return h[:]
}
