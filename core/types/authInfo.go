package types

import (
	"fmt"
	"strings"
)

type AuthInfo struct {
	POWInitiatorToken string `toml:"proof-of-work-initiator-token"`
	POWCompleteToken string `toml:"proof-of-work-complete-token"`
}

func (c *AuthInfo) SetKey(key string, value string) error {
	switch strings.ToLower(key) {
	case "proof-of-work-initiator-token":
		c.POWInitiatorToken = value
	case "proof-of-work-complete-token":
		c.POWCompleteToken = value
	default:
		return fmt.Errorf("invalid key: %s", key)
	}
	return nil
}

func InitialAuthInfo() AuthInfo {
	return AuthInfo{
		POWInitiatorToken: "",
		POWCompleteToken: "",
	}
}
