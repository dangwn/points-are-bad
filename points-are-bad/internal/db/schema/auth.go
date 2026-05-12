package schema

// AuthTokens contains access and refresh tokens for a session.
type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// PhoneNumber wraps a phone number request payload.
type PhoneNumber struct {
	PhoneNumber string `json:"phone_number" form:"phone_number"`
}

// LoginUser is the request payload for username/password login.
type LoginUser struct {
	Username string `json:"username" form:"username"`
	Password string `json:"password"`
}

// Token represents a bearer token response.
type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}
