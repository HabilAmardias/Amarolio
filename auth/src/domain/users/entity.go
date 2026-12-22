package users

import (
	"time"
)

type (
	User struct {
		ID        string     `json:"id"`
		Email     string     `json:"email"`
		Password  string     `json:"password"`
		Verified  bool       `json:"verified"`
		CreatedAt time.Time  `json:"created_at"`
		UpdatedAt time.Time  `json:"updated_at"`
		DeletedAt *time.Time `json:"deleted_at"`
	}
	SendEmailParams struct {
		Receiver  string
		Subject   string
		EmailBody string
	}
	EmailAddress struct {
		Email string `json:"Email"`
		Name  string `json:"Name"`
	}
	EmailMessage struct {
		From     EmailAddress   `json:"From"`
		To       []EmailAddress `json:"To"`
		Subject  string         `json:"Subject"`
		TextPart string         `json:"TextPart"`
		HTMLPart string         `json:"HTMLPart"`
	}
	SendEmailRequest struct {
		Messages []EmailMessage `json:"Messages"`
	}
)
