package schema

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type EmailAddress struct {
	Email string `json:"email" form:"email"`
}

type LoginUser struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password"`
}

type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}
