package db

import (
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// VerifyUserCredentials checks email/password and returns the user if valid.
func (d *Driver) VerifyUserCredentials(email, password string) (*s.User, error) {
	user, err := d.getUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if !verifyPasswordHash(user.HashedPassword, password) {
		return nil, errors.New("incorrect password")
	}

	return user, nil
}

// EmailExists returns true if the email is already registered.
func (d *Driver) EmailExists(email string) bool {
	result := d.db.Where("email = ?", email).Limit(1).Find(&s.User{})
	return result.Error != nil || result.RowsAffected > 0
}
