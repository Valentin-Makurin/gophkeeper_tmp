package auth

import (
	"encoding/json"
	"os"
	"time"
)

type TokenInfo struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

func SaveToken(tokenFile string, token, userID string, expiresAt time.Time) error {
	info := TokenInfo{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}

	data, err := json.Marshal(info)
	if err != nil {
		return err
	}

	return os.WriteFile(tokenFile, data, 0600)
}

func LoadToken(tokenFile string) (*TokenInfo, error) {
	data, err := os.ReadFile(tokenFile)
	if err != nil {
		return nil, err
	}

	var info TokenInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}

	if time.Now().After(info.ExpiresAt) {
		os.Remove(tokenFile)
		return nil, os.ErrNotExist
	}

	return &info, nil
}

func DeleteToken(tokenFile string) error {
	return os.Remove(tokenFile)
}
