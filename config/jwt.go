package config

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

type JWTConfig struct {
	Key string `toml:"key"`
}

// GetAgentKey derives a one-way agent signing subkey from Key so the web JWT
// signing key is never exposed to remote agents.
func (j JWTConfig) GetAgentKey() string {
	mac := hmac.New(sha256.New, []byte(j.Key))
	mac.Write([]byte("goploy:agent-key"))
	return hex.EncodeToString(mac.Sum(nil))
}
