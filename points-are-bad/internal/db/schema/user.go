package schema

// UserId is a projection containing only a user ID.
type UserId struct {
	Id string `json:"user_id" query:"user_id" form:"user_id" gorm:"primarykey;column:user_id"`
}

// Username maps a user ID to username.
type Username struct {
	Id       string `json:"user_id"`
	Username string `json:"username"`
}

// Password stores the persisted password hash.
type Password struct {
	HashedPassword string
}

// ComparePassword contains current and new password values for self-serve updates.
type ComparePassword struct {
	Id              string `json:"user_id"`
	CurrentPassword string `json:"old_password"`
	NewPassword     string `json:"new_password"`
}

// AdminUpdatePassword is the admin payload for resetting a user's password.
type AdminUpdatePassword struct {
	PhoneNumber string `json:"phone_number"`
	NewPassword string `json:"new_password"`
}

// AdminCreateUser is the admin payload for creating a new user.
type AdminCreateUser struct {
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
	IsAdmin     bool   `json:"is_admin"`
}

// AdminUser contains user fields returned by admin list endpoints.
type AdminUser struct {
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
	Points      int    `json:"points"`
}

// AdminUserQuery controls pagination and search for admin user lists.
type AdminUserQuery struct {
	Limit  int    `json:"limit" query:"limit" form:"limit"`
	Offset int    `json:"offset" query:"offset" form:"offset"`
	Search string `json:"search" query:"search" form:"search"`
}

// SessionUser is the user shape embedded in authenticated responses.
type SessionUser struct {
	Id       string `json:"user_id" gorm:"primarykey;column:user_id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

// User is the full persisted user model.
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

// NewUser is the signup request payload.
type NewUser struct {
	PhoneNumber string `json:"phone_number"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

// VerifyUser is the account verification payload.
type VerifyUser struct {
	Token    string `json:"verification_token"`
	Username string `json:"username"`
	Password string `json:"password"`
}
