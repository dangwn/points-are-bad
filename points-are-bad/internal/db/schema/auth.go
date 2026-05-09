package schema

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type PhoneNumber struct {
	PhoneNumber string `json:"phone_number" form:"phone_number"`
}

type LoginUser struct {
	Username string `json:"username" form:"username"`
	Password string `json:"password"`
}

type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}
