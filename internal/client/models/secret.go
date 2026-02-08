package models

import "time"

type LocalSecret struct {
	ID         string
	Type       string
	Title      string
	Username   string
	Password   string
	URL        string
	Content    string
	CardNumber string
	CardHolder string
	CardExpiry string
	CardCVV    string
	Filename   string
	Version    int
	UpdatedAt  time.Time
}

func NewLoginSecret(id, title, username, password, url string) *LocalSecret {
	return &LocalSecret{
		ID:        id,
		Type:      "login",
		Title:     title,
		Username:  username,
		Password:  password,
		URL:       url,
		Version:   1,
		UpdatedAt: time.Now(),
	}
}

func NewTextSecret(id, title, content string) *LocalSecret {
	return &LocalSecret{
		ID:        id,
		Type:      "text",
		Title:     title,
		Content:   content,
		Version:   1,
		UpdatedAt: time.Now(),
	}
}

func NewCardSecret(id, title, number, holder, expiry, cvv string) *LocalSecret {
	return &LocalSecret{
		ID:         id,
		Type:       "card",
		Title:      title,
		CardNumber: number,
		CardHolder: holder,
		CardExpiry: expiry,
		CardCVV:    cvv,
		Version:    1,
		UpdatedAt:  time.Now(),
	}
}

func NewBinarySecret(id, title, filename string, data []byte) *LocalSecret {
	return &LocalSecret{
		ID:        id,
		Type:      "binary",
		Title:     title,
		Filename:  filename,
		Content:   string(data),
		Version:   1,
		UpdatedAt: time.Now(),
	}
}
