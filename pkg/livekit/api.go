package livekit

import (
	"time"

	"github.com/livekit/protocol/auth"
)

type Client struct {
	APIKey    string
	APISecret string
	URL       string
}

func NewClient(apiKey, apiSecret, url string) *Client {
	return &Client{
		APIKey:    apiKey,
		APISecret: apiSecret,
		URL:       url,
	}
}

type GenerateTokenInput struct {
	AppointmentID string        `json:"appointment_id"`
	UserID        string        `json:"user_id"`
	Duration      time.Duration `json:"duration"`
}

func (c *Client) GenerateToken(input GenerateTokenInput) (string, error) {
	token := auth.NewAccessToken(c.APIKey, c.APISecret)

	token.SetIdentity(input.UserID)
	token.SetValidFor(input.Duration)
	token.SetVideoGrant(&auth.VideoGrant{
		RoomJoin: true,
		Room:     input.AppointmentID,
	})

	tokenStr, err := token.ToJWT()
	if err != nil {
		return "", err
	}

	return tokenStr, nil
}
