package livekit

import (
	"fmt"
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

type UserData struct {
	UserID    string `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type GenerateTokenInput struct {
	AppointmentID string        `json:"appointment_id"`
	User          *UserData     `json:"user"`
	Duration      time.Duration `json:"duration"`
}

func (c *Client) GenerateToken(input GenerateTokenInput) (string, error) {
	token := auth.NewAccessToken(c.APIKey, c.APISecret)

	token.SetIdentity(input.User.UserID)
	token.SetName(input.User.FirstName + " " + input.User.LastName) // 👈 display name

	token.SetMetadata(fmt.Sprintf(`{"first_name": "%s", "last_name": "%s"}`, input.User.FirstName, input.User.LastName))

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
