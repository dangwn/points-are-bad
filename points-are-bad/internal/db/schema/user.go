package schema

type UserId struct {
	Id string `json:"user_id" query:"user_id" form:"user_id" gorm:"primarykey;column:user_id"`
}

type Username struct {
	Id       string `json:"user_id"`
	Username string `json:"username"`
}

type Password struct {
	HashedPassword string
}

type ComparePassword struct {
	Id              string `json:"user_id"`
	CurrentPassword string `json:"old_password"`
	NewPassword     string `json:"new_password"`
}

type AdminUpdatePassword struct {
	PhoneNumber string `json:"phone_number"`
	NewPassword string `json:"new_password"`
}

type AdminCreateUser struct {
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
	IsAdmin     bool   `json:"is_admin"`
}

type AdminUser struct {
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
	Points      int    `json:"points"`
}

type AdminUserQuery struct {
	Limit  int    `json:"limit" query:"limit" form:"limit"`
	Offset int    `json:"offset" query:"offset" form:"offset"`
	Search string `json:"search" query:"search" form:"search"`
}

type SessionUser struct {
	Id       string `json:"user_id" gorm:"primarykey;column:user_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

type User struct {
	Id             string `json:"user_id" gorm:"primarykey;column:user_id"`
	Username       string `json:"username"`
	PhoneNumber    string `json:"phone_number"`
	HashedPassword string `json:"hashed_password"`
	IsAdmin        bool   `json:"is_admin"`

	Points        int  `json:"points"`
	CorrectScores int  `json:"correct_scores"`
	LargestError  int  `json:"largest_error"`
	Position      *int `json:"position"`
}

type NewUser struct {
	PhoneNumber string `json:"phone_number"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

type VerifyUser struct {
	Token    string `json:"verification_token"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type WhatsAppStatus struct {
	Authenticated bool `json:"authenticated"`
}

type WhatsAppPairCodeRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type WhatsAppPairCode struct {
	PairCode         string `json:"pair_code"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
}

type WhatsAppResetResponse struct {
	Status string `json:"status"`
}

type InternalWhatsAppVerify struct {
	PhoneNumber       string `json:"phone_number"`
	VerificationToken string `json:"verification_token"`
}
